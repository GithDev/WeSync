package discovery

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"syscall"

	"golang.org/x/net/ipv4"
)

type Listener struct {
	selfSID  string // our own SID — used to filter self-announcements
}

func NewListener(selfSID string) *Listener {
	return &Listener{selfSID: selfSID}
}

func (l *Listener) Run(ctx context.Context, peers chan<- Peer) error {
	lc := net.ListenConfig{Control: reuseAddrControl}
	conn, err := lc.ListenPacket(ctx, "udp4", fmt.Sprintf("0.0.0.0:%d", MulticastPort))
	if err != nil {
		return fmt.Errorf("discovery listen: %w", err)
	}

	pc := ipv4.NewPacketConn(conn)
	group := net.ParseIP(MulticastAddr).To4()

	if !joinMulticast(conn, pc, group) {
		conn.Close()
		return fmt.Errorf("discovery: could not join multicast group on any interface")
	}
	pc.SetMulticastLoopback(true)

	// Close the socket when the context is cancelled OR when this function
	// returns (e.g. on a read error). The done channel stops the watcher from
	// outliving Run — important because Service.Run restarts the listener on
	// transient errors, and a leaked watcher per restart would accumulate.
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
		case <-done:
		}
		conn.Close()
	}()

	buf := make([]byte, 2048)
	for {
		n, _, src, err := pc.ReadFrom(buf)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}

		var pkt Packet
		if err := json.Unmarshal(buf[:n], &pkt); err != nil {
			continue
		}
		if pkt.Version != protocolVersion || pkt.App != appID || pkt.Type != PacketTypeAnnounce {
			continue
		}
		if pkt.SID == "" || pkt.SID == l.selfSID {
			continue // skip packets without SID or our own
		}

		srcIP := ""
		if udpAddr, ok := src.(*net.UDPAddr); ok {
			srcIP = udpAddr.IP.String()
		}

		select {
		case peers <- Peer{SID: pkt.SID, Addr: srcIP, Port: pkt.Port}:
		case <-ctx.Done():
			return nil
		}
	}
}

func joinMulticast(conn net.PacketConn, pc *ipv4.PacketConn, group net.IP) bool {
	joined := 0
	ifaces, err := net.Interfaces()
	if err != nil {
		log.Printf("discovery: interface list unavailable: %v", err)
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagUp == 0 {
			continue
		}
		if err := pc.JoinGroup(&iface, &net.UDPAddr{IP: group}); err != nil {
			log.Printf("discovery: JoinGroup(%s) failed: %v", iface.Name, err)
			continue
		}
		joined++
	}
	if joined > 0 {
		log.Printf("discovery: joined multicast group on %d interface(s)", joined)
	}

	if local, err := outboundIPv4(group); err != nil {
		if joined == 0 {
			log.Printf("discovery: no outbound IPv4 address: %v", err)
		}
	} else if err := joinOnAddr(conn, group, local); err != nil {
		if joined == 0 {
			log.Printf("discovery: join via %s failed: %v", local, err)
		}
	} else {
		log.Printf("discovery: joined multicast group via %s", local)
		joined++
	}
	if joined > 0 {
		return true
	}

	if err := pc.JoinGroup(nil, &net.UDPAddr{IP: group}); err != nil {
		log.Printf("discovery: JoinGroup(default) failed: %v", err)
		return false
	}
	log.Printf("discovery: joined multicast group on the default interface")
	return true
}

func outboundIPv4(group net.IP) (net.IP, error) {
	c, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: group, Port: MulticastPort})
	if err != nil {
		return nil, err
	}
	defer c.Close()
	ip := c.LocalAddr().(*net.UDPAddr).IP.To4()
	if ip == nil || ip.IsUnspecified() || ip.IsLoopback() {
		return nil, fmt.Errorf("unusable local address %v", c.LocalAddr())
	}
	return ip, nil
}

func joinOnAddr(conn net.PacketConn, group, local net.IP) error {
	sc, ok := conn.(syscall.Conn)
	if !ok {
		return fmt.Errorf("socket does not expose a raw connection")
	}
	raw, err := sc.SyscallConn()
	if err != nil {
		return err
	}
	mreq := &syscall.IPMreq{}
	copy(mreq.Multiaddr[:], group)
	copy(mreq.Interface[:], local)
	return joinGroupByAddr(raw, mreq)
}

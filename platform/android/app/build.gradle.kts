import com.android.build.api.artifact.SingleArtifact

plugins {
    id("com.android.application")
}

// --- Versioning: derived from git so releases need no manual edits -----------
// versionName comes from the latest tag (v1.2.3 -> "1.2.3"); versionCode is the
// commit count (monotonic, so each release increments). Fallbacks keep local /
// untagged / no-git builds working. CI must checkout with full history
// (fetch-depth: 0) for the commit count to be correct.
fun git(vararg args: String): String? = try {
    val proc = ProcessBuilder(listOf("git") + args)
        .directory(rootDir)
        .redirectErrorStream(true)
        .start()
    val out = proc.inputStream.bufferedReader().readText().trim()
    if (proc.waitFor() == 0 && out.isNotEmpty()) out else null
} catch (e: Exception) {
    null
}

val gitVersionName: String =
    git("describe", "--tags", "--abbrev=0")?.removePrefix("v") ?: "0.0.0"
val gitVersionCode: Int =
    System.getenv("WESYNC_VERSION_CODE")?.toIntOrNull()
        ?: git("rev-list", "--count", "HEAD")?.toIntOrNull() ?: 1

android {
    namespace = "com.wesync.app"
    compileSdk = 36

    defaultConfig {
        applicationId = "com.wesync.app"
        minSdk = 24
        targetSdk = 36
        versionCode = gitVersionCode
        versionName = gitVersionName
        // arm64-v8a only. (x86_64 was tried for emulator testing but Go's
        // amd64 runtime hits Android's seccomp lstat block on API 26+, so an
        // x86_64 build can't run on a modern emulator anyway — and shipping it
        // would crash on x86_64 devices. Real devices are arm64.)
        ndk {
            abiFilters += listOf("arm64-v8a")
        }
    }

    // Release signing reads the keystore from environment variables (wired to
    // GitHub Secrets in CI, or `podman run -e ...` locally). When KEYSTORE_PATH
    // is absent — local debug builds, or CI without secrets — we fall back to
    // the debug key so the build still works; a real release just requires the
    // env vars to be set.
    val releaseStorePath: String? = System.getenv("KEYSTORE_PATH")
    signingConfigs {
        if (releaseStorePath != null) {
            create("release") {
                storeFile = file(releaseStorePath)
                storePassword = System.getenv("KEYSTORE_PASSWORD")
                keyAlias = System.getenv("KEY_ALIAS")
                keyPassword = System.getenv("KEY_PASSWORD")
            }
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            signingConfig = if (releaseStorePath != null) {
                signingConfigs.getByName("release")
            } else {
                signingConfigs.getByName("debug")
            }
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    testOptions {
        // Robolectric needs the merged manifest + resources to stand up a fake
        // Android runtime for the WorkManager scheduling tests (SyncSchedulerTest).
        unitTests.isIncludeAndroidResources = true
    }

    packaging {
        // We exec libsyncthing.so from Go via exec.Command, which needs the
        // file to physically exist on disk in the app's nativeLibraryDir.
        // With useLegacyPackaging = false (the AGP default), Android keeps
        // .so files inside the APK and only memory-maps them for
        // System.loadLibrary — there is no path to point exec() at. Forcing
        // legacy packaging extracts them at install time as real files.
        jniLibs.useLegacyPackaging = true
    }
}

androidComponents {
    onVariants { variant ->
        val variantName = variant.name
        val capitalized = variantName.replaceFirstChar { it.uppercase() }
        val apkDir = variant.artifacts.get(SingleArtifact.APK)
        val apkLoader = variant.artifacts.getBuiltArtifactsLoader()
        val distDir = rootProject.layout.projectDirectory.dir("../../dist/android").asFile

        val publish = tasks.register("publish${capitalized}Apk") {
            inputs.files(apkDir)
            doLast {
                val apk = apkLoader.load(apkDir.get())?.elements?.singleOrNull()?.outputFile
                    ?.let(::File)
                    ?: throw GradleException("No single APK found in ${apkDir.get()}")
                distDir.mkdirs()
                val dest = distDir.resolve("wesync-$variantName.apk")
                apk.copyTo(dest, overwrite = true)
                println("Published APK → ${dest.absolutePath}")
            }
        }
        tasks.matching { it.name == "assemble$capitalized" }.configureEach {
            finalizedBy(publish)
        }
    }
}

dependencies {
    implementation(files("libs/wesync.aar"))
    implementation("androidx.appcompat:appcompat:1.8.0")
    implementation("androidx.work:work-runtime-ktx:2.12.0")

    testImplementation("junit:junit:4.13.2")
    testImplementation("org.json:json:20231013")
    testImplementation("org.robolectric:robolectric:4.18.1")
    testImplementation("androidx.test:core:1.7.0")
    testImplementation("androidx.work:work-testing:2.12.0")
}

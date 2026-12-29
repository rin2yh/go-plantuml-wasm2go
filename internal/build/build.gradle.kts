buildscript {
	repositories { mavenCentral() }
	dependencies { classpath("org.teavm:teavm-gradle-plugin:0.17.1") }
}
plugins { java }
apply(plugin = "org.teavm")
repositories { mavenCentral() }
dependencies {
	compileOnly("org.apache.ant:ant:1.10.18")
	"teavm"("org.teavm:teavm-jso-apis:0.17.1")
	"teavmCompileOnly"("org.teavm:teavm-core:0.17.1")
}
configure<org.teavm.gradle.api.TeaVMExtension> {
	c {
		mainClass.set("net.sourceforge.plantuml.RenderSvg")
		obfuscated.set(false)
		shortFileNames.set(false)
		optimization.set(org.teavm.gradle.api.OptimizationLevel.BALANCED)
		minHeapSize.set(64)
		maxHeapSize.set(64)
	}
}
configurations.compileClasspath { exclude(group = "org.teavm", module = "teavm-classlib") }
tasks.withType<JavaCompile>().configureEach { options.encoding = "UTF-8" }
tasks.compileJava { options.release.set(11) }

val upstream = file("../plantuml").absolutePath
sourceSets { main { java { setSrcDirs(listOf("build/mit")) }; resources { setSrcDirs(listOf("$upstream/src/main/resources")) } }
	named("teavm") { java { setSrcDirs(listOf("$upstream/src/teavm/java")) }; resources { setSrcDirs(listOf("$upstream/src/teavm/resources")) } } }
val mit = tasks.register("mitSources") {
	doLast {
		delete("build/mit")
		ant.withGroovyBuilder {
			"taskdef"("name" to "sjpp", "classname" to "sjpp.SjppAntTask", "classpath" to "$upstream/sjpp.jar")
			"sjpp"("src" to "$upstream/src/main/java", "dest" to file("build/mit").absolutePath, "define" to "__MIT__",
				"header" to "$upstream/license-variants/plantuml-mit/mit-license.txt")
		}
	}
}

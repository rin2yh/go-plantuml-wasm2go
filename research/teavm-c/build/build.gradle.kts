// Only the settings needed to generate C, copied from PlantUML's build.gradle.kts.
// build.sh pins the version of PlantUML and adds native/.
buildscript {
	repositories { mavenCentral() }
	dependencies { classpath("org.teavm:teavm-gradle-plugin:0.17.1") }
}
plugins { java }
apply(plugin = "org.teavm")
repositories { mavenCentral() }
dependencies {
	compileOnly("org.apache.ant:ant:1.10.18")
	implementation("org.eclipse.elk:org.eclipse.elk.core:0.12.2")
	implementation("org.eclipse.elk:org.eclipse.elk.alg.layered:0.12.2")
	implementation("org.eclipse.elk:org.eclipse.elk.alg.mrtree:0.12.2")
	implementation("org.eclipse.xtext:org.eclipse.xtext.xbase.lib:2.45.0")
	"teavm"("org.teavm:teavm-jso-apis:0.17.1")
	"teavmCompileOnly"("org.teavm:teavm-core:0.17.1")
}
configure<org.teavm.gradle.api.TeaVMExtension> {
	c {
		mainClass.set("net.sourceforge.plantuml.Run")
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

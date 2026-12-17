package quarkus_test

import (
	"os"
	"testing"

	"github.com/paketo-buildpacks/quarkus/quarkus"

	"github.com/buildpacks/libcnb"
	. "github.com/onsi/gomega"
	"github.com/sclevine/spec"
)

func testBuild(t *testing.T, context spec.G, it spec.S) {
	var (
		Expect = NewWithT(t).Expect

		build quarkus.Build
		ctx   libcnb.BuildContext
	)

	it("does nothing without plan", func() {
		Expect(build.Build(ctx)).To(Equal(libcnb.BuildResult{}))
	})

	it("sets envvars for JVM build", func() {
		ctx.Plan = libcnb.BuildpackPlan{
			Entries: []libcnb.BuildpackPlanEntry{
				{
					Name: "quarkus",
				},
			},
		}

		buildResult, err := build.Build(ctx)
		Expect(err).To(BeNil())
		Expect(len(buildResult.Layers)).To(Equal(1))

		layer, err := buildResult.Layers[0].Contribute(libcnb.Layer{BuildEnvironment: map[string]string{}})
		Expect(err).To(BeNil())
		Expect(layer.Build).To(Equal(true))
		Expect(allSet(layer.BuildEnvironment,
			"BP_MAVEN_BUILT_ARTIFACT.default",
			"BP_MAVEN_BUILD_ARGUMENTS.default")).To(Equal(true))
		Expect(layer.BuildEnvironment["BP_MAVEN_BUILD_ARGUMENTS.default"]).To(And(
			ContainSubstring("-Dquarkus.package.type=fast-jar"),
			ContainSubstring("-Dquarkus.package.jar.type=fast-jar")))
	})

	it("sets envvars for native build", func() {
		ctx.Plan = libcnb.BuildpackPlan{
			Entries: []libcnb.BuildpackPlanEntry{
				{
					Name: "quarkus",
				},
			},
		}

		defer withEnvVar("BP_NATIVE_IMAGE", "1")()

		buildResult, err := build.Build(ctx)
		Expect(err).To(BeNil())
		Expect(len(buildResult.Layers)).To(Equal(1))
		layer, err := buildResult.Layers[0].Contribute(libcnb.Layer{BuildEnvironment: map[string]string{}})
		Expect(err).To(BeNil())
		Expect(layer.Build).To(Equal(true))
		Expect(allSet(layer.BuildEnvironment,
			"BP_MAVEN_BUILT_ARTIFACT.default",
			"BP_MAVEN_BUILD_ARGUMENTS.default",
			"BP_NATIVE_IMAGE_BUILD_ARGUMENTS_FILE.default",
			"BP_NATIVE_IMAGE_BUILT_ARTIFACT.default")).To(Equal(true))
		Expect(layer.BuildEnvironment["BP_MAVEN_BUILD_ARGUMENTS.default"]).To(And(
			ContainSubstring("-Dquarkus.package.type=native-sources"),
			ContainSubstring("-Dquarkus.native.enabled=true"),
			ContainSubstring("-Dquarkus.native.sources-only=true")))
		t.Log(layer)
	})

	it("passes only the Quarkus 4 properties to Quarkus 4", func() {
		ctx.Plan = libcnb.BuildpackPlan{
			Entries: []libcnb.BuildpackPlanEntry{
				{
					Name:     "quarkus",
					Metadata: map[string]interface{}{"version": "4.0.1"},
				},
			},
		}

		buildResult, err := build.Build(ctx)
		Expect(err).To(BeNil())
		layer, err := buildResult.Layers[0].Contribute(libcnb.Layer{BuildEnvironment: map[string]string{}})
		Expect(err).To(BeNil())
		Expect(layer.BuildEnvironment["BP_MAVEN_BUILD_ARGUMENTS.default"]).To(Equal(
			"package -DskipTests=true -Dmaven.javadoc.skip=true -Dquarkus.package.jar.type=fast-jar"))

		defer withEnvVar("BP_NATIVE_IMAGE", "1")()

		buildResult, err = build.Build(ctx)
		Expect(err).To(BeNil())
		layer, err = buildResult.Layers[0].Contribute(libcnb.Layer{BuildEnvironment: map[string]string{}})
		Expect(err).To(BeNil())
		Expect(layer.BuildEnvironment["BP_MAVEN_BUILD_ARGUMENTS.default"]).To(Equal(
			"package -DskipTests=true -Dmaven.javadoc.skip=true -Dquarkus.native.enabled=true -Dquarkus.native.sources-only=true"))
	})

	it("passes only quarkus.package.type before Quarkus 4", func() {
		ctx.Plan = libcnb.BuildpackPlan{
			Entries: []libcnb.BuildpackPlanEntry{
				{
					Name:     "quarkus",
					Metadata: map[string]interface{}{"version": "3.8.6"},
				},
			},
		}

		buildResult, err := build.Build(ctx)
		Expect(err).To(BeNil())
		layer, err := buildResult.Layers[0].Contribute(libcnb.Layer{BuildEnvironment: map[string]string{}})
		Expect(err).To(BeNil())
		Expect(layer.BuildEnvironment["BP_MAVEN_BUILD_ARGUMENTS.default"]).To(Equal(
			"package -DskipTests=true -Dmaven.javadoc.skip=true -Dquarkus.package.type=fast-jar"))

		defer withEnvVar("BP_NATIVE_IMAGE", "1")()

		buildResult, err = build.Build(ctx)
		Expect(err).To(BeNil())
		layer, err = buildResult.Layers[0].Contribute(libcnb.Layer{BuildEnvironment: map[string]string{}})
		Expect(err).To(BeNil())
		Expect(layer.BuildEnvironment["BP_MAVEN_BUILD_ARGUMENTS.default"]).To(Equal(
			"package -DskipTests=true -Dmaven.javadoc.skip=true -Dquarkus.package.type=native-sources"))
	})

}

func withEnvVar(key, value string) func() {
	oldNative, hadNative := os.LookupEnv(key)
	_ = os.Setenv(key, value)
	return func() {
		if hadNative {
			_ = os.Setenv(key, oldNative)
		} else {
			_ = os.Unsetenv(key)
		}
	}
}

func allSet(envs map[string]string, keys ...string) bool {
	for _, key := range keys {
		if _, ok := envs[key]; !ok {
			return false
		}
	}
	return true
}

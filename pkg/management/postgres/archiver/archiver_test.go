/*
Copyright © contributors to CloudNativePG, established as
CloudNativePG a Series of LF Projects, LLC.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

SPDX-License-Identifier: Apache-2.0
*/

package archiver

import (
	"context"

	"github.com/cloudnative-pg/machinery/pkg/stringset"

	apiv1 "github.com/cloudnative-pg/cloudnative-pg/api/v1"
	"github.com/cloudnative-pg/cloudnative-pg/internal/configuration"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("findStaleWALArchiverPlugin", func() {
	const barmanCloudPlugin = "barman-cloud.cloudnative-pg.io"

	It("returns empty when no WAL-archiver plugin is available on the Pod", func() {
		Expect(findStaleWALArchiverPlugin(nil, stringset.From(nil))).To(BeEmpty())
		Expect(findStaleWALArchiverPlugin(
			[]string{},
			stringset.From([]string{barmanCloudPlugin}),
		)).To(BeEmpty())
	})

	It("reports the available WAL archiver when the cached spec enables no plugin "+
		"(the stale-cache bug)", func() {
		Expect(findStaleWALArchiverPlugin(
			[]string{barmanCloudPlugin},
			stringset.From(nil),
		)).To(Equal(barmanCloudPlugin))
	})

	It("does not report when the available WAL archiver is already enabled in the "+
		"cached spec (old-API compatibility)", func() {
		Expect(findStaleWALArchiverPlugin(
			[]string{barmanCloudPlugin},
			stringset.From([]string{barmanCloudPlugin}),
		)).To(BeEmpty())
	})

	It("reports an available-but-not-enabled WAL archiver alongside an enabled "+
		"non-archiver plugin", func() {
		Expect(findStaleWALArchiverPlugin(
			[]string{barmanCloudPlugin},
			stringset.From([]string{"monitoring-plugin"}),
		)).To(Equal(barmanCloudPlugin))
	})
})

var _ = Describe("internalRun archiving decision", func() {
	var originalSocketDir string

	BeforeEach(func() {
		originalSocketDir = configuration.Current.PluginSocketDir
		// Point the plugin socket dir at an empty directory so that no plugin
		// sockets are discovered: both the plugin archiving attempt and the
		// stale-cache guard become inert, isolating the legacy Barman decision.
		configuration.Current.PluginSocketDir = GinkgoT().TempDir()
	})

	AfterEach(func() {
		configuration.Current.PluginSocketDir = originalSocketDir
	})

	// Hard constraint: a genuine no-backup, no-plugin cluster must keep the
	// no-op success, otherwise pg_wal fills with never-completed .ready files.
	It("returns nil for a genuine no-backup, no-plugin cluster", func() {
		cluster := &apiv1.Cluster{Spec: apiv1.ClusterSpec{}}
		Expect(internalRun(
			context.Background(),
			GinkgoT().TempDir(),
			cluster,
			"000000010000000000000001",
		)).To(Succeed())
	})
})

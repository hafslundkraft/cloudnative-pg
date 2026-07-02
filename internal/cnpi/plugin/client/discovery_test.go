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

package client

import (
	"context"

	"github.com/cloudnative-pg/cloudnative-pg/internal/configuration"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("GetAvailableWALArchiverPluginNames", func() {
	var originalSocketDir string

	BeforeEach(func() {
		originalSocketDir = configuration.Current.PluginSocketDir
	})

	AfterEach(func() {
		configuration.Current.PluginSocketDir = originalSocketDir
	})

	// Protects the hard constraint: a cluster with no plugin sockets on the Pod
	// (e.g. a genuine no-backup cluster) must not be reported as a stale-cache
	// case, so WAL archiving keeps its no-op success and pg_wal does not fill up.
	It("returns no plugins when the socket directory does not exist", func() {
		configuration.Current.PluginSocketDir = "/non/existent/plugin/socket/dir"
		names, err := GetAvailableWALArchiverPluginNames(context.Background())
		Expect(err).NotTo(HaveOccurred())
		Expect(names).To(BeEmpty())
	})

	It("returns no plugins when the socket directory is empty", func() {
		configuration.Current.PluginSocketDir = GinkgoT().TempDir()
		names, err := GetAvailableWALArchiverPluginNames(context.Background())
		Expect(err).NotTo(HaveOccurred())
		Expect(names).To(BeEmpty())
	})
})

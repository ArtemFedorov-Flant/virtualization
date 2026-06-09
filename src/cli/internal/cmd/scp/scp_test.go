/*
Copyright 2026 Flant JSC

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

     http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package scp

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"

	"github.com/deckhouse/virtualization/src/cli/internal/cmd/ssh"
)

func TestSCP(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "SCP Command Suite")
}

var _ = Describe("SCP command", func() {
	It("uses arguments after double dash as local SCP options", func() {
		cmd := NewCommand()
		cmd.SetArgs([]string{
			"myfile.bin",
			"user@ubuntu-24:myfile.bin",
			"--",
			"-O",
			"-l", "8192",
		})

		var opts ssh.SSHOptions
		cmd.RunE = func(cmd *cobra.Command, args []string) error {
			opts = ssh.DefaultSSHOptions()
			local, remote, toRemote, err := PrepareCommand(cmd, "default", &opts, args)
			Expect(local.Path).To(Equal("myfile.bin"))
			Expect(remote.Name).To(Equal("ubuntu-24"))
			Expect(remote.Namespace).To(Equal("default"))
			Expect(toRemote).To(BeTrue())
			return err
		}

		Expect(cmd.Execute()).To(Succeed())
		Expect(opts.AdditionalSSHOptions).To(Equal([]string{"-O", "-l", "8192"}))
	})
})

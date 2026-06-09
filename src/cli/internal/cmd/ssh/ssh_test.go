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

package ssh

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
)

func TestSSH(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "SSH Command Suite")
}

var _ = Describe("SSH command", func() {
	It("uses arguments after double dash as local SSH options", func() {
		cmd := NewCommand()
		cmd.SetArgs([]string{
			"ubuntu-24",
			"-p", "2222",
			"--",
			"-o", "StrictHostKeyChecking=no",
			"-R", "8080:127.0.0.1:8080",
		})

		var opts SSHOptions
		cmd.RunE = func(cmd *cobra.Command, args []string) error {
			opts = DefaultSSHOptions()
			namespace, name, err := PrepareCommand(cmd, "default", &opts, args)
			Expect(namespace).To(Equal("default"))
			Expect(name).To(Equal("ubuntu-24"))
			return err
		}

		Expect(cmd.Execute()).To(Succeed())
		Expect(opts.AdditionalSSHOptions).To(Equal([]string{"-o", "StrictHostKeyChecking=no", "-R", "8080:127.0.0.1:8080"}))
	})

	It("uses arguments after double dash as local SSH options with command flag", func() {
		cmd := NewCommand()
		cmd.SetArgs([]string{
			"ubuntu-24",
			"--command", "xclock",
			"--",
			"-o", "StrictHostKeyChecking=no",
			"-X",
			"-n",
		})

		var opts SSHOptions
		cmd.RunE = func(cmd *cobra.Command, args []string) error {
			command, err := cmd.Flags().GetString(commandToExecute)
			Expect(err).NotTo(HaveOccurred())
			Expect(command).To(Equal("xclock"))

			opts = DefaultSSHOptions()
			_, _, err = PrepareCommand(cmd, "default", &opts, args)
			return err
		}

		Expect(cmd.Execute()).To(Succeed())
		Expect(opts.AdditionalSSHOptions).To(Equal([]string{"-o", "StrictHostKeyChecking=no", "-X", "-n"}))
	})
})

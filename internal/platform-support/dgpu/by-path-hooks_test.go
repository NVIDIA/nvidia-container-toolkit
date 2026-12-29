/**
# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
**/

package dgpu

import (
	"path/filepath"
	"testing"

	testlog "github.com/sirupsen/logrus/hooks/test"
	"github.com/stretchr/testify/require"

	"github.com/NVIDIA/nvidia-container-toolkit/internal/discover"
	"github.com/NVIDIA/nvidia-container-toolkit/internal/test"
)

func TestByPathHookDiscoverer(t *testing.T) {
	moduleRoot, err := test.GetModuleRoot()
	require.NoError(t, err)
	devRoot := filepath.Join(moduleRoot, "testdata", "lookup", "rootfs-drm")

	logger, _ := testlog.NewNullLogger()
	hookCreator := discover.NewHookCreator()

	testCases := map[string]struct {
		devices       []discover.Device
		expectedHooks []discover.Hook
	}{
		"strips dev root from by-path symlinks": {
			devices: []discover.Device{
				{
					HostPath: filepath.Join(devRoot, "/dev/dri/card0"),
					Path:     "/dev/dri/card0",
				},
				{
					HostPath: filepath.Join(devRoot, "/dev/dri/renderD128"),
					Path:     "/dev/dri/renderD128",
				},
			},
			expectedHooks: []discover.Hook{
				{
					Lifecycle: "createContainer",
					Path:      "/usr/bin/nvidia-cdi-hook",
					Args: []string{
						"nvidia-cdi-hook", "create-symlinks",
						"--link", "../card0::/dev/dri/by-path/pci-0000:07:00.0-card",
						"--link", "../renderD128::/dev/dri/by-path/pci-0000:07:00.0-render",
					},
					Env: []string{"NVIDIA_CTK_DEBUG=false"},
				},
			},
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			d := &byPathHookDiscoverer{
				logger:      logger,
				devRoot:     devRoot,
				hookCreator: hookCreator,
				pciBusID:    "0000:07:00.0",
				deviceNodes: &discover.DiscoverMock{
					DevicesFunc: func() ([]discover.Device, error) {
						return tc.devices, nil
					},
				},
			}

			hooks, err := d.Hooks()
			require.NoError(t, err)
			require.EqualValues(t, tc.expectedHooks, hooks)
		})
	}
}

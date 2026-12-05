/**
# SPDX-FileCopyrightText: Copyright (c) NVIDIA CORPORATION & AFFILIATES. All rights reserved.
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

package nvcdi

import (
	"strings"
	"testing"

	"github.com/NVIDIA/go-nvlib/pkg/nvlib/device"
	"github.com/NVIDIA/go-nvml/pkg/nvml"
	mocknvml "github.com/NVIDIA/go-nvml/pkg/nvml/mock"
	testlog "github.com/sirupsen/logrus/hooks/test"
	"github.com/stretchr/testify/require"

	"github.com/NVIDIA/nvidia-container-toolkit/internal/discover"
	"github.com/NVIDIA/nvidia-container-toolkit/internal/lookup/root"
)

func TestNewCudaMemoryLimits(t *testing.T) {
	testCases := []struct {
		description  string
		device       func() *mocknvml.Device
		expectHook   bool
		expectedLogs []string
	}{
		{
			description: "discrete GPU with frame buffer memory creates hook",
			device: func() *mocknvml.Device {
				return &mocknvml.Device{
					GetUUIDFunc: func() (string, nvml.Return) {
						return "GPU-6b0d44e9-6b0c-4b5f-8f44-1d3a5a2b7f0c", nvml.SUCCESS
					},
					GetMemoryInfoFunc: func() (nvml.Memory, nvml.Return) {
						return nvml.Memory{Total: 85899345920, Free: 85899345920}, nvml.SUCCESS
					},
				}
			},
			expectHook: true,
		},
		{
			// GB10 (DGX Spark) reports NVML_ERROR_NOT_SUPPORTED for
			// nvmlDeviceGetMemoryInfo since the GPU has no dedicated frame
			// buffer memory and uses system memory instead.
			description: "integrated GPU with unsupported memory info creates no hook",
			device: func() *mocknvml.Device {
				return &mocknvml.Device{
					GetUUIDFunc: func() (string, nvml.Return) {
						return "GPU-53696ecd-581b-510b-8f71-33e7c813bc39", nvml.SUCCESS
					},
					GetMemoryInfoFunc: func() (nvml.Memory, nvml.Return) {
						return nvml.Memory{}, nvml.ERROR_NOT_SUPPORTED
					},
				}
			},
			expectHook:   false,
			expectedLogs: []string{"skipping CUDA memory limits hook for device GPU-53696ecd-581b-510b-8f71-33e7c813bc39"},
		},
		{
			description: "integrated GPU with zero frame buffer memory creates no hook",
			device: func() *mocknvml.Device {
				return &mocknvml.Device{
					GetUUIDFunc: func() (string, nvml.Return) {
						return "GPU-54d0709b-558d-5a59-9c65-0c5fc14a21a4", nvml.SUCCESS
					},
					GetMemoryInfoFunc: func() (nvml.Memory, nvml.Return) {
						return nvml.Memory{}, nvml.SUCCESS
					},
				}
			},
			expectHook:   false,
			expectedLogs: []string{"skipping CUDA memory limits hook for device GPU-54d0709b-558d-5a59-9c65-0c5fc14a21a4"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			logger, logHook := testlog.NewNullLogger()

			devicelib := device.New(&mocknvml.Interface{})
			d, err := devicelib.NewDevice(tc.device())
			require.NoError(t, err)

			l := &nvcdilib{
				logger:      logger,
				driver:      root.New(root.WithLogger(logger)),
				hookCreator: discover.NewHookCreator(),
			}

			cMemLimits, err := l.newCudaMemoryLimits(d)
			require.NoError(t, err)
			require.NotNil(t, cMemLimits)

			hooks, err := cMemLimits.Hooks()
			require.NoError(t, err)

			if tc.expectHook {
				require.Len(t, hooks, 1)
				require.Equal(t, "apply-cuda-memory-limits", hooks[0].Args[1])
				uuid, ret := d.GetUUID()
				require.Equal(t, nvml.SUCCESS, ret)
				require.Contains(t, hooks[0].Args, uuid)
				return
			}

			require.Empty(t, hooks)
			var logs []string
			for _, entry := range logHook.Entries {
				logs = append(logs, entry.Message)
			}
			require.NotEmpty(t, logs, "a warning must be logged when no hook is created")
			for _, expected := range tc.expectedLogs {
				found := false
				for _, log := range logs {
					if strings.Contains(log, expected) {
						found = true
						break
					}
				}
				require.True(t, found, "no log message contains %q, got %v", expected, logs)
			}
		})
	}
}

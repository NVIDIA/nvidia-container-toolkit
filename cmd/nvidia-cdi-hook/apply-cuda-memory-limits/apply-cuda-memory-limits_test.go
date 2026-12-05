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

package cudamemorylimits

import (
	"testing"

	"github.com/NVIDIA/go-nvml/pkg/nvml"
	mocknvml "github.com/NVIDIA/go-nvml/pkg/nvml/mock"
	testlog "github.com/sirupsen/logrus/hooks/test"
	"github.com/stretchr/testify/require"
)

func TestParseMebiBytes(t *testing.T) {
	testCases := []struct {
		description string
		value       string
		expected    uint64
		expectError bool
	}{
		{
			description: "valid value",
			value:       "1024",
			expected:    1024,
		},
		{
			description: "zero",
			value:       "0",
			expected:    0,
		},
		{
			description: "largest value convertible to bytes",
			value:       "17592186044415",
			expected:    maxMebiBytes,
		},
		{
			description: "one more than the largest convertible value",
			value:       "17592186044416",
			expectError: true,
		},
		{
			description: "max uint64",
			value:       "18446744073709551615",
			expectError: true,
		},
		{
			description: "value exceeding uint64",
			value:       "18446744073709551616",
			expectError: true,
		},
		{
			description: "non-numeric value",
			value:       "12abc",
			expectError: true,
		},
		{
			description: "empty value",
			value:       "",
			expectError: true,
		},
		{
			description: "negative value",
			value:       "-1",
			expectError: true,
		},
		{
			description: "leading whitespace",
			value:       " 1024",
			expectError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			mebiBytes, err := parseMebiBytes(tc.value)
			if tc.expectError {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.expected, mebiBytes)
			// The value must be convertible to bytes without overflowing.
			require.Equal(t, tc.expected, mebiBytes*mebiByteMultiplier/mebiByteMultiplier)
		})
	}
}

func TestRunApplyCudaMemoryLimits(t *testing.T) {
	const (
		gpuUUID      = "GPU-53696ecd-581b-510b-8f71-33e7c813bc39"
		cgroupPath   = "/sys/fs/cgroup/test.scope/container"
		requestBytes = uint64(1024 * 1024 * 1024)
		limitBytes   = uint64(2 * 1024 * 1024 * 1024)
	)

	testCases := []struct {
		description           string
		device                *mocknvml.Device
		expectError           bool
		expectSetLimitsCalled bool
		expectSkipped         bool
	}{
		{
			description: "discrete GPU sets memory limits",
			device: &mocknvml.Device{
				GetMemoryInfoFunc: func() (nvml.Memory, nvml.Return) {
					return nvml.Memory{Total: 85899345920}, nvml.SUCCESS
				},
				SetMemoryLimits_v1Func: func(namespace string, requests uint64, limits uint64) nvml.Return {
					require.Equal(t, cgroupPath, namespace)
					require.Equal(t, requestBytes, requests)
					require.Equal(t, limitBytes, limits)
					return nvml.SUCCESS
				},
			},
			expectSetLimitsCalled: true,
		},
		{
			// GB10 (DGX Spark): nvmlDeviceGetMemoryInfo is not supported
			// since the GPU uses system memory and has no dedicated frame
			// buffer.
			description: "integrated GPU with unsupported memory info is skipped",
			device: &mocknvml.Device{
				GetMemoryInfoFunc: func() (nvml.Memory, nvml.Return) {
					return nvml.Memory{}, nvml.ERROR_NOT_SUPPORTED
				},
			},
			expectSkipped: true,
		},
		{
			description: "integrated GPU with zero frame buffer memory is skipped",
			device: &mocknvml.Device{
				GetMemoryInfoFunc: func() (nvml.Memory, nvml.Return) {
					return nvml.Memory{}, nvml.SUCCESS
				},
			},
			expectSkipped: true,
		},
		{
			description: "driver that does not support setting memory limits is skipped",
			device: &mocknvml.Device{
				GetMemoryInfoFunc: func() (nvml.Memory, nvml.Return) {
					return nvml.Memory{Total: 85899345920}, nvml.SUCCESS
				},
				SetMemoryLimits_v1Func: func(namespace string, requests uint64, limits uint64) nvml.Return {
					return nvml.ERROR_NOT_SUPPORTED
				},
			},
			expectSetLimitsCalled: true,
			expectSkipped:         true,
		},
		{
			description: "other errors from setting memory limits are returned",
			device: &mocknvml.Device{
				GetMemoryInfoFunc: func() (nvml.Memory, nvml.Return) {
					return nvml.Memory{Total: 85899345920}, nvml.SUCCESS
				},
				SetMemoryLimits_v1Func: func(namespace string, requests uint64, limits uint64) nvml.Return {
					return nvml.ERROR_NO_PERMISSION
				},
			},
			expectSetLimitsCalled: true,
			expectError:           true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.description, func(t *testing.T) {
			logger, logHook := testlog.NewNullLogger()

			var setLimitsCalled bool
			device := tc.device
			if device.SetMemoryLimits_v1Func != nil {
				inner := device.SetMemoryLimits_v1Func
				device.SetMemoryLimits_v1Func = func(namespace string, requests uint64, limits uint64) nvml.Return {
					setLimitsCalled = true
					return inner(namespace, requests, limits)
				}
			}

			nvmllib := &mocknvml.Interface{
				InitFunc: func() nvml.Return {
					return nvml.SUCCESS
				},
				ShutdownFunc: func() nvml.Return {
					return nvml.SUCCESS
				},
				DeviceGetHandleByUUIDFunc: func(uuid string) (nvml.Device, nvml.Return) {
					require.Equal(t, gpuUUID, uuid)
					return device, nvml.SUCCESS
				},
			}

			m := command{
				logger:  logger,
				nvmllib: nvmllib,
			}

			err := m.runApplyCudaMemoryLimits(cgroupPath, requestBytes, limitBytes, "", []string{gpuUUID})
			if tc.expectError {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)

			require.Equal(t, tc.expectSetLimitsCalled, setLimitsCalled, "unexpected SetMemoryLimits_v1 call state")

			if tc.expectSkipped {
				var warnings []string
				for _, entry := range logHook.Entries {
					warnings = append(warnings, entry.Message)
				}
				require.NotEmpty(t, warnings, "a warning must be logged when skipping")
				return
			}
		})
	}
}

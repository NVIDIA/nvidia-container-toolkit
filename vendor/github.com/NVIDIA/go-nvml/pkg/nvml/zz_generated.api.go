/**
# Copyright 2024 NVIDIA CORPORATION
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

// Generated Code; DO NOT EDIT.

package nvml

// The variables below represent package level methods from the library type.
var (
	ComputeInstanceDestroy                            = libnvml.ComputeInstanceDestroy
	ComputeInstanceGetInfo                            = libnvml.ComputeInstanceGetInfo
	DeviceClearAccountingPids                         = libnvml.DeviceClearAccountingPids
	DeviceClearCpuAffinity                            = libnvml.DeviceClearCpuAffinity
	DeviceClearEccErrorCounts                         = libnvml.DeviceClearEccErrorCounts
	DeviceClearFieldValues                            = libnvml.DeviceClearFieldValues
	DeviceCreateGpuInstance                           = libnvml.DeviceCreateGpuInstance
	DeviceCreateGpuInstanceWithPlacement              = libnvml.DeviceCreateGpuInstanceWithPlacement
	DeviceDiscoverGpus                                = libnvml.DeviceDiscoverGpus
	DeviceFreezeNvLinkUtilizationCounter              = libnvml.DeviceFreezeNvLinkUtilizationCounter
	DeviceGetAPIRestriction                           = libnvml.DeviceGetAPIRestriction
	DeviceGetAccountingBufferSize                     = libnvml.DeviceGetAccountingBufferSize
	DeviceGetAccountingMode                           = libnvml.DeviceGetAccountingMode
	DeviceGetAccountingPids                           = libnvml.DeviceGetAccountingPids
	DeviceGetAccountingStats                          = libnvml.DeviceGetAccountingStats
	DeviceGetAccountingStats_v2                       = libnvml.DeviceGetAccountingStats_v2
	DeviceGetActiveVgpus                              = libnvml.DeviceGetActiveVgpus
	DeviceGetAdaptiveClockInfoStatus                  = libnvml.DeviceGetAdaptiveClockInfoStatus
	DeviceGetAdaptiveTgpModeInfo_v1                   = libnvml.DeviceGetAdaptiveTgpModeInfo_v1
	DeviceGetAddressingMode                           = libnvml.DeviceGetAddressingMode
	DeviceGetApplicationsClock                        = libnvml.DeviceGetApplicationsClock
	DeviceGetArchitecture                             = libnvml.DeviceGetArchitecture
	DeviceGetAttributes                               = libnvml.DeviceGetAttributes
	DeviceGetAutoBoostedClocksEnabled                 = libnvml.DeviceGetAutoBoostedClocksEnabled
	DeviceGetBAR1MemoryInfo                           = libnvml.DeviceGetBAR1MemoryInfo
	DeviceGetBBXTimeData_v1                           = libnvml.DeviceGetBBXTimeData_v1
	DeviceGetBankRemapperStatus_v1                    = libnvml.DeviceGetBankRemapperStatus_v1
	DeviceGetBoardId                                  = libnvml.DeviceGetBoardId
	DeviceGetBoardPartNumber                          = libnvml.DeviceGetBoardPartNumber
	DeviceGetBrand                                    = libnvml.DeviceGetBrand
	DeviceGetBridgeChipInfo                           = libnvml.DeviceGetBridgeChipInfo
	DeviceGetBusType                                  = libnvml.DeviceGetBusType
	DeviceGetC2cModeInfoV                             = libnvml.DeviceGetC2cModeInfoV
	DeviceGetCapabilities                             = libnvml.DeviceGetCapabilities
	DeviceGetClkMonStatus                             = libnvml.DeviceGetClkMonStatus
	DeviceGetClock                                    = libnvml.DeviceGetClock
	DeviceGetClockInfo                                = libnvml.DeviceGetClockInfo
	DeviceGetClockOffsets                             = libnvml.DeviceGetClockOffsets
	DeviceGetComputeInstanceId                        = libnvml.DeviceGetComputeInstanceId
	DeviceGetComputeMode                              = libnvml.DeviceGetComputeMode
	DeviceGetComputeRunningProcesses                  = libnvml.DeviceGetComputeRunningProcesses
	DeviceGetConfComputeGpuAttestationReport          = libnvml.DeviceGetConfComputeGpuAttestationReport
	DeviceGetConfComputeGpuCertificate                = libnvml.DeviceGetConfComputeGpuCertificate
	DeviceGetConfComputeMemSizeInfo                   = libnvml.DeviceGetConfComputeMemSizeInfo
	DeviceGetConfComputeProtectedMemoryUsage          = libnvml.DeviceGetConfComputeProtectedMemoryUsage
	DeviceGetCoolerInfo                               = libnvml.DeviceGetCoolerInfo
	DeviceGetCount                                    = libnvml.DeviceGetCount
	DeviceGetCpuAffinity                              = libnvml.DeviceGetCpuAffinity
	DeviceGetCpuAffinityWithinScope                   = libnvml.DeviceGetCpuAffinityWithinScope
	DeviceGetCreatableVgpus                           = libnvml.DeviceGetCreatableVgpus
	DeviceGetCudaComputeCapability                    = libnvml.DeviceGetCudaComputeCapability
	DeviceGetCurrPcieLinkGeneration                   = libnvml.DeviceGetCurrPcieLinkGeneration
	DeviceGetCurrPcieLinkWidth                        = libnvml.DeviceGetCurrPcieLinkWidth
	DeviceGetCurrentClockFreqs                        = libnvml.DeviceGetCurrentClockFreqs
	DeviceGetCurrentClocksEventReasons                = libnvml.DeviceGetCurrentClocksEventReasons
	DeviceGetCurrentClocksThrottleReasons             = libnvml.DeviceGetCurrentClocksThrottleReasons
	DeviceGetDecoderUtilization                       = libnvml.DeviceGetDecoderUtilization
	DeviceGetDefaultApplicationsClock                 = libnvml.DeviceGetDefaultApplicationsClock
	DeviceGetDefaultEccMode                           = libnvml.DeviceGetDefaultEccMode
	DeviceGetDetailedEccErrors                        = libnvml.DeviceGetDetailedEccErrors
	DeviceGetDeviceHandleFromMigDeviceHandle          = libnvml.DeviceGetDeviceHandleFromMigDeviceHandle
	DeviceGetDisplayActive                            = libnvml.DeviceGetDisplayActive
	DeviceGetDisplayMode                              = libnvml.DeviceGetDisplayMode
	DeviceGetDramEncryptionMode                       = libnvml.DeviceGetDramEncryptionMode
	DeviceGetDriverModel                              = libnvml.DeviceGetDriverModel
	DeviceGetDriverModel_v2                           = libnvml.DeviceGetDriverModel_v2
	DeviceGetDynamicPstatesInfo                       = libnvml.DeviceGetDynamicPstatesInfo
	DeviceGetEccMode                                  = libnvml.DeviceGetEccMode
	DeviceGetEncoderCapacity                          = libnvml.DeviceGetEncoderCapacity
	DeviceGetEncoderSessions                          = libnvml.DeviceGetEncoderSessions
	DeviceGetEncoderStats                             = libnvml.DeviceGetEncoderStats
	DeviceGetEncoderUtilization                       = libnvml.DeviceGetEncoderUtilization
	DeviceGetEnforcedPowerLimit                       = libnvml.DeviceGetEnforcedPowerLimit
	DeviceGetFBCSessions                              = libnvml.DeviceGetFBCSessions
	DeviceGetFBCStats                                 = libnvml.DeviceGetFBCStats
	DeviceGetFanControlPolicy_v2                      = libnvml.DeviceGetFanControlPolicy_v2
	DeviceGetFanSpeed                                 = libnvml.DeviceGetFanSpeed
	DeviceGetFanSpeedRPM                              = libnvml.DeviceGetFanSpeedRPM
	DeviceGetFanSpeed_v2                              = libnvml.DeviceGetFanSpeed_v2
	DeviceGetFieldValues                              = libnvml.DeviceGetFieldValues
	DeviceGetGpcClkMinMaxVfOffset                     = libnvml.DeviceGetGpcClkMinMaxVfOffset
	DeviceGetGpcClkVfOffset                           = libnvml.DeviceGetGpcClkVfOffset
	DeviceGetGpuFabricInfo                            = libnvml.DeviceGetGpuFabricInfo
	DeviceGetGpuFabricInfoV                           = libnvml.DeviceGetGpuFabricInfoV
	DeviceGetGpuFabricInfo_v4                         = libnvml.DeviceGetGpuFabricInfo_v4
	DeviceGetGpuFabricInfo_v5                         = libnvml.DeviceGetGpuFabricInfo_v5
	DeviceGetGpuInstanceById                          = libnvml.DeviceGetGpuInstanceById
	DeviceGetGpuInstanceId                            = libnvml.DeviceGetGpuInstanceId
	DeviceGetGpuInstancePossiblePlacements            = libnvml.DeviceGetGpuInstancePossiblePlacements
	DeviceGetGpuInstanceProfileInfo                   = libnvml.DeviceGetGpuInstanceProfileInfo
	DeviceGetGpuInstanceProfileInfoByIdV              = libnvml.DeviceGetGpuInstanceProfileInfoByIdV
	DeviceGetGpuInstanceProfileInfoV                  = libnvml.DeviceGetGpuInstanceProfileInfoV
	DeviceGetGpuInstanceRemainingCapacity             = libnvml.DeviceGetGpuInstanceRemainingCapacity
	DeviceGetGpuInstances                             = libnvml.DeviceGetGpuInstances
	DeviceGetGpuMaxPcieLinkGeneration                 = libnvml.DeviceGetGpuMaxPcieLinkGeneration
	DeviceGetGpuOperationMode                         = libnvml.DeviceGetGpuOperationMode
	DeviceGetGpuUptime_v1                             = libnvml.DeviceGetGpuUptime_v1
	DeviceGetGraphicsRunningProcesses                 = libnvml.DeviceGetGraphicsRunningProcesses
	DeviceGetGridLicensableFeatures                   = libnvml.DeviceGetGridLicensableFeatures
	DeviceGetGspFirmwareMode                          = libnvml.DeviceGetGspFirmwareMode
	DeviceGetGspFirmwareVersion                       = libnvml.DeviceGetGspFirmwareVersion
	DeviceGetHandleByIndex                            = libnvml.DeviceGetHandleByIndex
	DeviceGetHandleByPciBusId                         = libnvml.DeviceGetHandleByPciBusId
	DeviceGetHandleBySerial                           = libnvml.DeviceGetHandleBySerial
	DeviceGetHandleByUUID                             = libnvml.DeviceGetHandleByUUID
	DeviceGetHandleByUUIDV                            = libnvml.DeviceGetHandleByUUIDV
	DeviceGetHostVgpuMode                             = libnvml.DeviceGetHostVgpuMode
	DeviceGetHostname_v1                              = libnvml.DeviceGetHostname_v1
	DeviceGetIndex                                    = libnvml.DeviceGetIndex
	DeviceGetInforomConfigurationChecksum             = libnvml.DeviceGetInforomConfigurationChecksum
	DeviceGetInforomImageVersion                      = libnvml.DeviceGetInforomImageVersion
	DeviceGetInforomVersion                           = libnvml.DeviceGetInforomVersion
	DeviceGetIrqNum                                   = libnvml.DeviceGetIrqNum
	DeviceGetJpgUtilization                           = libnvml.DeviceGetJpgUtilization
	DeviceGetLastBBXFlushTime                         = libnvml.DeviceGetLastBBXFlushTime
	DeviceGetMPSComputeRunningProcesses               = libnvml.DeviceGetMPSComputeRunningProcesses
	DeviceGetMarginTemperature                        = libnvml.DeviceGetMarginTemperature
	DeviceGetMaxClockInfo                             = libnvml.DeviceGetMaxClockInfo
	DeviceGetMaxCustomerBoostClock                    = libnvml.DeviceGetMaxCustomerBoostClock
	DeviceGetMaxMigDeviceCount                        = libnvml.DeviceGetMaxMigDeviceCount
	DeviceGetMaxPcieLinkGeneration                    = libnvml.DeviceGetMaxPcieLinkGeneration
	DeviceGetMaxPcieLinkWidth                         = libnvml.DeviceGetMaxPcieLinkWidth
	DeviceGetMemClkMinMaxVfOffset                     = libnvml.DeviceGetMemClkMinMaxVfOffset
	DeviceGetMemClkVfOffset                           = libnvml.DeviceGetMemClkVfOffset
	DeviceGetMemoryAffinity                           = libnvml.DeviceGetMemoryAffinity
	DeviceGetMemoryBusWidth                           = libnvml.DeviceGetMemoryBusWidth
	DeviceGetMemoryErrorCounter                       = libnvml.DeviceGetMemoryErrorCounter
	DeviceGetMemoryInfo                               = libnvml.DeviceGetMemoryInfo
	DeviceGetMemoryInfo_v2                            = libnvml.DeviceGetMemoryInfo_v2
	DeviceGetMemoryLimits_v1                          = libnvml.DeviceGetMemoryLimits_v1
	DeviceGetMigDeviceHandleByIndex                   = libnvml.DeviceGetMigDeviceHandleByIndex
	DeviceGetMigMode                                  = libnvml.DeviceGetMigMode
	DeviceGetMinMaxClockOfPState                      = libnvml.DeviceGetMinMaxClockOfPState
	DeviceGetMinMaxFanSpeed                           = libnvml.DeviceGetMinMaxFanSpeed
	DeviceGetMinorNumber                              = libnvml.DeviceGetMinorNumber
	DeviceGetModuleId                                 = libnvml.DeviceGetModuleId
	DeviceGetMultiGpuBoard                            = libnvml.DeviceGetMultiGpuBoard
	DeviceGetName                                     = libnvml.DeviceGetName
	DeviceGetNumFans                                  = libnvml.DeviceGetNumFans
	DeviceGetNumGpuCores                              = libnvml.DeviceGetNumGpuCores
	DeviceGetNumaNodeId                               = libnvml.DeviceGetNumaNodeId
	DeviceGetNvLinkCapability                         = libnvml.DeviceGetNvLinkCapability
	DeviceGetNvLinkErrorCounter                       = libnvml.DeviceGetNvLinkErrorCounter
	DeviceGetNvLinkInfo                               = libnvml.DeviceGetNvLinkInfo
	DeviceGetNvLinkInfo_v3                            = libnvml.DeviceGetNvLinkInfo_v3
	DeviceGetNvLinkRemoteDeviceType                   = libnvml.DeviceGetNvLinkRemoteDeviceType
	DeviceGetNvLinkRemotePciInfo                      = libnvml.DeviceGetNvLinkRemotePciInfo
	DeviceGetNvLinkState                              = libnvml.DeviceGetNvLinkState
	DeviceGetNvLinkTelemetrySamples_v1                = libnvml.DeviceGetNvLinkTelemetrySamples_v1
	DeviceGetNvLinkUtilizationControl                 = libnvml.DeviceGetNvLinkUtilizationControl
	DeviceGetNvLinkUtilizationCounter                 = libnvml.DeviceGetNvLinkUtilizationCounter
	DeviceGetNvLinkVersion                            = libnvml.DeviceGetNvLinkVersion
	DeviceGetNvlinkBwMode                             = libnvml.DeviceGetNvlinkBwMode
	DeviceGetNvlinkNvlePrivateInfo_v1                 = libnvml.DeviceGetNvlinkNvlePrivateInfo_v1
	DeviceGetNvlinkRemapTableInfo_v1                  = libnvml.DeviceGetNvlinkRemapTableInfo_v1
	DeviceGetNvlinkSupportedBwModes                   = libnvml.DeviceGetNvlinkSupportedBwModes
	DeviceGetOfaUtilization                           = libnvml.DeviceGetOfaUtilization
	DeviceGetP2PStatus                                = libnvml.DeviceGetP2PStatus
	DeviceGetPciInfo                                  = libnvml.DeviceGetPciInfo
	DeviceGetPciInfoExt                               = libnvml.DeviceGetPciInfoExt
	DeviceGetPcieLinkMaxSpeed                         = libnvml.DeviceGetPcieLinkMaxSpeed
	DeviceGetPcieReplayCounter                        = libnvml.DeviceGetPcieReplayCounter
	DeviceGetPcieSpeed                                = libnvml.DeviceGetPcieSpeed
	DeviceGetPcieThroughput                           = libnvml.DeviceGetPcieThroughput
	DeviceGetPdi                                      = libnvml.DeviceGetPdi
	DeviceGetPerformanceModes                         = libnvml.DeviceGetPerformanceModes
	DeviceGetPerformanceState                         = libnvml.DeviceGetPerformanceState
	DeviceGetPersistenceMode                          = libnvml.DeviceGetPersistenceMode
	DeviceGetPgpuMetadataString                       = libnvml.DeviceGetPgpuMetadataString
	DeviceGetPlatformInfo                             = libnvml.DeviceGetPlatformInfo
	DeviceGetPowerManagementDefaultLimit              = libnvml.DeviceGetPowerManagementDefaultLimit
	DeviceGetPowerManagementLimit                     = libnvml.DeviceGetPowerManagementLimit
	DeviceGetPowerManagementLimitConstraints          = libnvml.DeviceGetPowerManagementLimitConstraints
	DeviceGetPowerManagementMode                      = libnvml.DeviceGetPowerManagementMode
	DeviceGetPowerMizerMode_v1                        = libnvml.DeviceGetPowerMizerMode_v1
	DeviceGetPowerSource                              = libnvml.DeviceGetPowerSource
	DeviceGetPowerState                               = libnvml.DeviceGetPowerState
	DeviceGetPowerUsage                               = libnvml.DeviceGetPowerUsage
	DeviceGetProcessUtilization                       = libnvml.DeviceGetProcessUtilization
	DeviceGetProcessesUtilizationInfo                 = libnvml.DeviceGetProcessesUtilizationInfo
	DeviceGetRemappedRows                             = libnvml.DeviceGetRemappedRows
	DeviceGetRemappedRows_v2                          = libnvml.DeviceGetRemappedRows_v2
	DeviceGetRepairStatus                             = libnvml.DeviceGetRepairStatus
	DeviceGetRetiredPages                             = libnvml.DeviceGetRetiredPages
	DeviceGetRetiredPagesPendingStatus                = libnvml.DeviceGetRetiredPagesPendingStatus
	DeviceGetRetiredPages_v2                          = libnvml.DeviceGetRetiredPages_v2
	DeviceGetRowRemapperHistogram                     = libnvml.DeviceGetRowRemapperHistogram
	DeviceGetRunningProcessDetailList                 = libnvml.DeviceGetRunningProcessDetailList
	DeviceGetSamples                                  = libnvml.DeviceGetSamples
	DeviceGetSerial                                   = libnvml.DeviceGetSerial
	DeviceGetSramEccErrorStatus                       = libnvml.DeviceGetSramEccErrorStatus
	DeviceGetSramUniqueUncorrectedEccErrorCounts      = libnvml.DeviceGetSramUniqueUncorrectedEccErrorCounts
	DeviceGetSupportedClocksEventReasons              = libnvml.DeviceGetSupportedClocksEventReasons
	DeviceGetSupportedClocksThrottleReasons           = libnvml.DeviceGetSupportedClocksThrottleReasons
	DeviceGetSupportedEventTypes                      = libnvml.DeviceGetSupportedEventTypes
	DeviceGetSupportedGraphicsClocks                  = libnvml.DeviceGetSupportedGraphicsClocks
	DeviceGetSupportedMemoryClocks                    = libnvml.DeviceGetSupportedMemoryClocks
	DeviceGetSupportedPerformanceStates               = libnvml.DeviceGetSupportedPerformanceStates
	DeviceGetSupportedVgpus                           = libnvml.DeviceGetSupportedVgpus
	DeviceGetTargetFanSpeed                           = libnvml.DeviceGetTargetFanSpeed
	DeviceGetTemperature                              = libnvml.DeviceGetTemperature
	DeviceGetTemperatureThreshold                     = libnvml.DeviceGetTemperatureThreshold
	DeviceGetTemperatureV                             = libnvml.DeviceGetTemperatureV
	DeviceGetThermalSettings                          = libnvml.DeviceGetThermalSettings
	DeviceGetTopologyCommonAncestor                   = libnvml.DeviceGetTopologyCommonAncestor
	DeviceGetTopologyNearestGpus                      = libnvml.DeviceGetTopologyNearestGpus
	DeviceGetTotalEccErrors                           = libnvml.DeviceGetTotalEccErrors
	DeviceGetTotalEnergyConsumption                   = libnvml.DeviceGetTotalEnergyConsumption
	DeviceGetUUID                                     = libnvml.DeviceGetUUID
	DeviceGetUnrepairableMemoryFlag_v1                = libnvml.DeviceGetUnrepairableMemoryFlag_v1
	DeviceGetUtilizationRates                         = libnvml.DeviceGetUtilizationRates
	DeviceGetVbiosVersion                             = libnvml.DeviceGetVbiosVersion
	DeviceGetVgpuCapabilities                         = libnvml.DeviceGetVgpuCapabilities
	DeviceGetVgpuHeterogeneousMode                    = libnvml.DeviceGetVgpuHeterogeneousMode
	DeviceGetVgpuInstancesUtilizationInfo             = libnvml.DeviceGetVgpuInstancesUtilizationInfo
	DeviceGetVgpuMetadata                             = libnvml.DeviceGetVgpuMetadata
	DeviceGetVgpuProcessUtilization                   = libnvml.DeviceGetVgpuProcessUtilization
	DeviceGetVgpuProcessesUtilizationInfo             = libnvml.DeviceGetVgpuProcessesUtilizationInfo
	DeviceGetVgpuSchedulerCapabilities                = libnvml.DeviceGetVgpuSchedulerCapabilities
	DeviceGetVgpuSchedulerLog                         = libnvml.DeviceGetVgpuSchedulerLog
	DeviceGetVgpuSchedulerLog_v2                      = libnvml.DeviceGetVgpuSchedulerLog_v2
	DeviceGetVgpuSchedulerState                       = libnvml.DeviceGetVgpuSchedulerState
	DeviceGetVgpuSchedulerState_v2                    = libnvml.DeviceGetVgpuSchedulerState_v2
	DeviceGetVgpuTypeCreatablePlacements              = libnvml.DeviceGetVgpuTypeCreatablePlacements
	DeviceGetVgpuTypeSupportedPlacements              = libnvml.DeviceGetVgpuTypeSupportedPlacements
	DeviceGetVgpuUtilization                          = libnvml.DeviceGetVgpuUtilization
	DeviceGetViolationStatus                          = libnvml.DeviceGetViolationStatus
	DeviceGetVirtualizationMode                       = libnvml.DeviceGetVirtualizationMode
	DeviceIsMigDeviceHandle                           = libnvml.DeviceIsMigDeviceHandle
	DeviceLockNvlinkRemapTable_v1                     = libnvml.DeviceLockNvlinkRemapTable_v1
	DeviceModifyDrainState                            = libnvml.DeviceModifyDrainState
	DeviceOnSameBoard                                 = libnvml.DeviceOnSameBoard
	DevicePerfMetricsGetSamples_v1                    = libnvml.DevicePerfMetricsGetSamples_v1
	DevicePowerSmoothingActivatePresetProfile         = libnvml.DevicePowerSmoothingActivatePresetProfile
	DevicePowerSmoothingSetState                      = libnvml.DevicePowerSmoothingSetState
	DevicePowerSmoothingUpdatePresetProfileParam      = libnvml.DevicePowerSmoothingUpdatePresetProfileParam
	DeviceQueryDrainState                             = libnvml.DeviceQueryDrainState
	DeviceReadPRMCounters_v1                          = libnvml.DeviceReadPRMCounters_v1
	DeviceReadWritePRM_v1                             = libnvml.DeviceReadWritePRM_v1
	DeviceRegisterEvents                              = libnvml.DeviceRegisterEvents
	DeviceRemoveGpu                                   = libnvml.DeviceRemoveGpu
	DeviceRemoveGpu_v2                                = libnvml.DeviceRemoveGpu_v2
	DeviceResetApplicationsClocks                     = libnvml.DeviceResetApplicationsClocks
	DeviceResetGpuLockedClocks                        = libnvml.DeviceResetGpuLockedClocks
	DeviceResetMemoryLockedClocks                     = libnvml.DeviceResetMemoryLockedClocks
	DeviceResetNvLinkErrorCounters                    = libnvml.DeviceResetNvLinkErrorCounters
	DeviceResetNvLinkUtilizationCounter               = libnvml.DeviceResetNvLinkUtilizationCounter
	DeviceSetAPIRestriction                           = libnvml.DeviceSetAPIRestriction
	DeviceSetAccountingMode                           = libnvml.DeviceSetAccountingMode
	DeviceSetAdaptiveTgpMode_v1                       = libnvml.DeviceSetAdaptiveTgpMode_v1
	DeviceSetApplicationsClocks                       = libnvml.DeviceSetApplicationsClocks
	DeviceSetAutoBoostedClocksEnabled                 = libnvml.DeviceSetAutoBoostedClocksEnabled
	DeviceSetClockOffsets                             = libnvml.DeviceSetClockOffsets
	DeviceSetComputeMode                              = libnvml.DeviceSetComputeMode
	DeviceSetConfComputeUnprotectedMemSize            = libnvml.DeviceSetConfComputeUnprotectedMemSize
	DeviceSetCpuAffinity                              = libnvml.DeviceSetCpuAffinity
	DeviceSetDefaultAutoBoostedClocksEnabled          = libnvml.DeviceSetDefaultAutoBoostedClocksEnabled
	DeviceSetDefaultFanSpeed_v2                       = libnvml.DeviceSetDefaultFanSpeed_v2
	DeviceSetDramEncryptionMode                       = libnvml.DeviceSetDramEncryptionMode
	DeviceSetDriverModel                              = libnvml.DeviceSetDriverModel
	DeviceSetEccMode                                  = libnvml.DeviceSetEccMode
	DeviceSetFanControlPolicy                         = libnvml.DeviceSetFanControlPolicy
	DeviceSetFanSpeed_v2                              = libnvml.DeviceSetFanSpeed_v2
	DeviceSetGpcClkVfOffset                           = libnvml.DeviceSetGpcClkVfOffset
	DeviceSetGpuLockedClocks                          = libnvml.DeviceSetGpuLockedClocks
	DeviceSetGpuOperationMode                         = libnvml.DeviceSetGpuOperationMode
	DeviceSetHostname_v1                              = libnvml.DeviceSetHostname_v1
	DeviceSetMemClkVfOffset                           = libnvml.DeviceSetMemClkVfOffset
	DeviceSetMemoryLimits_v1                          = libnvml.DeviceSetMemoryLimits_v1
	DeviceSetMemoryLockedClocks                       = libnvml.DeviceSetMemoryLockedClocks
	DeviceSetMigMode                                  = libnvml.DeviceSetMigMode
	DeviceSetNvLinkDeviceLowPowerThreshold            = libnvml.DeviceSetNvLinkDeviceLowPowerThreshold
	DeviceSetNvLinkUtilizationControl                 = libnvml.DeviceSetNvLinkUtilizationControl
	DeviceSetNvlinkBwMode                             = libnvml.DeviceSetNvlinkBwMode
	DeviceSetNvlinkBwModeAsync_v1                     = libnvml.DeviceSetNvlinkBwModeAsync_v1
	DeviceSetNvlinkNvleReady_v1                       = libnvml.DeviceSetNvlinkNvleReady_v1
	DeviceSetPersistenceMode                          = libnvml.DeviceSetPersistenceMode
	DeviceSetPowerManagementLimit                     = libnvml.DeviceSetPowerManagementLimit
	DeviceSetPowerManagementLimit_v2                  = libnvml.DeviceSetPowerManagementLimit_v2
	DeviceSetRusdSettings_v1                          = libnvml.DeviceSetRusdSettings_v1
	DeviceSetTemperatureThreshold                     = libnvml.DeviceSetTemperatureThreshold
	DeviceSetVgpuCapabilities                         = libnvml.DeviceSetVgpuCapabilities
	DeviceSetVgpuHeterogeneousMode                    = libnvml.DeviceSetVgpuHeterogeneousMode
	DeviceSetVgpuSchedulerState                       = libnvml.DeviceSetVgpuSchedulerState
	DeviceSetVgpuSchedulerState_v2                    = libnvml.DeviceSetVgpuSchedulerState_v2
	DeviceSetVirtualizationMode                       = libnvml.DeviceSetVirtualizationMode
	DeviceSetupNvlinkNvleEncryptionKey_v1             = libnvml.DeviceSetupNvlinkNvleEncryptionKey_v1
	DeviceValidateInforom                             = libnvml.DeviceValidateInforom
	DeviceVgpuForceGspUnload                          = libnvml.DeviceVgpuForceGspUnload
	DeviceWorkloadPowerProfileClearRequestedProfiles  = libnvml.DeviceWorkloadPowerProfileClearRequestedProfiles
	DeviceWorkloadPowerProfileGetCurrentProfiles      = libnvml.DeviceWorkloadPowerProfileGetCurrentProfiles
	DeviceWorkloadPowerProfileGetProfilesInfo         = libnvml.DeviceWorkloadPowerProfileGetProfilesInfo
	DeviceWorkloadPowerProfileSetRequestedProfiles    = libnvml.DeviceWorkloadPowerProfileSetRequestedProfiles
	DeviceWorkloadPowerProfileUpdateProfiles_v1       = libnvml.DeviceWorkloadPowerProfileUpdateProfiles_v1
	ErrorString                                       = libnvml.ErrorString
	EventSetCreate                                    = libnvml.EventSetCreate
	EventSetFree                                      = libnvml.EventSetFree
	EventSetGetContextCount_v1                        = libnvml.EventSetGetContextCount_v1
	EventSetGetContextData_v1                         = libnvml.EventSetGetContextData_v1
	EventSetGetContextInfo_v1                         = libnvml.EventSetGetContextInfo_v1
	EventSetGetGpuOperationalEventContextLegacyXid_v1 = libnvml.EventSetGetGpuOperationalEventContextLegacyXid_v1
	EventSetRegisterGpuOperationalEvents_v1           = libnvml.EventSetRegisterGpuOperationalEvents_v1
	EventSetWait                                      = libnvml.EventSetWait
	EventSetWait_v3                                   = libnvml.EventSetWait_v3
	Extensions                                        = libnvml.Extensions
	GetExcludedDeviceCount                            = libnvml.GetExcludedDeviceCount
	GetExcludedDeviceInfoByIndex                      = libnvml.GetExcludedDeviceInfoByIndex
	GetVgpuCompatibility                              = libnvml.GetVgpuCompatibility
	GetVgpuDriverCapabilities                         = libnvml.GetVgpuDriverCapabilities
	GetVgpuVersion                                    = libnvml.GetVgpuVersion
	GpmMetricsGet                                     = libnvml.GpmMetricsGet
	GpmMetricsGetV                                    = libnvml.GpmMetricsGetV
	GpmMigSampleGet                                   = libnvml.GpmMigSampleGet
	GpmQueryDeviceSupport                             = libnvml.GpmQueryDeviceSupport
	GpmQueryDeviceSupportV                            = libnvml.GpmQueryDeviceSupportV
	GpmQueryIfStreamingEnabled                        = libnvml.GpmQueryIfStreamingEnabled
	GpmSampleAlloc                                    = libnvml.GpmSampleAlloc
	GpmSampleFree                                     = libnvml.GpmSampleFree
	GpmSampleGet                                      = libnvml.GpmSampleGet
	GpmSetStreamingEnabled                            = libnvml.GpmSetStreamingEnabled
	GpuInstanceCreateComputeInstance                  = libnvml.GpuInstanceCreateComputeInstance
	GpuInstanceCreateComputeInstanceWithPlacement     = libnvml.GpuInstanceCreateComputeInstanceWithPlacement
	GpuInstanceDestroy                                = libnvml.GpuInstanceDestroy
	GpuInstanceGetActiveVgpus                         = libnvml.GpuInstanceGetActiveVgpus
	GpuInstanceGetComputeInstanceById                 = libnvml.GpuInstanceGetComputeInstanceById
	GpuInstanceGetComputeInstancePossiblePlacements   = libnvml.GpuInstanceGetComputeInstancePossiblePlacements
	GpuInstanceGetComputeInstanceProfileInfo          = libnvml.GpuInstanceGetComputeInstanceProfileInfo
	GpuInstanceGetComputeInstanceProfileInfoV         = libnvml.GpuInstanceGetComputeInstanceProfileInfoV
	GpuInstanceGetComputeInstanceRemainingCapacity    = libnvml.GpuInstanceGetComputeInstanceRemainingCapacity
	GpuInstanceGetComputeInstances                    = libnvml.GpuInstanceGetComputeInstances
	GpuInstanceGetCreatableVgpus                      = libnvml.GpuInstanceGetCreatableVgpus
	GpuInstanceGetInfo                                = libnvml.GpuInstanceGetInfo
	GpuInstanceGetVgpuHeterogeneousMode               = libnvml.GpuInstanceGetVgpuHeterogeneousMode
	GpuInstanceGetVgpuSchedulerLog                    = libnvml.GpuInstanceGetVgpuSchedulerLog
	GpuInstanceGetVgpuSchedulerLog_v2                 = libnvml.GpuInstanceGetVgpuSchedulerLog_v2
	GpuInstanceGetVgpuSchedulerState                  = libnvml.GpuInstanceGetVgpuSchedulerState
	GpuInstanceGetVgpuSchedulerState_v2               = libnvml.GpuInstanceGetVgpuSchedulerState_v2
	GpuInstanceGetVgpuTypeCreatablePlacements         = libnvml.GpuInstanceGetVgpuTypeCreatablePlacements
	GpuInstanceSetVgpuHeterogeneousMode               = libnvml.GpuInstanceSetVgpuHeterogeneousMode
	GpuInstanceSetVgpuSchedulerState                  = libnvml.GpuInstanceSetVgpuSchedulerState
	GpuInstanceSetVgpuSchedulerState_v2               = libnvml.GpuInstanceSetVgpuSchedulerState_v2
	Init                                              = libnvml.Init
	InitWithFlags                                     = libnvml.InitWithFlags
	SetVgpuVersion                                    = libnvml.SetVgpuVersion
	Shutdown                                          = libnvml.Shutdown
	SystemEventSetCreate                              = libnvml.SystemEventSetCreate
	SystemEventSetFree                                = libnvml.SystemEventSetFree
	SystemEventSetWait                                = libnvml.SystemEventSetWait
	SystemGetCPER_v1                                  = libnvml.SystemGetCPER_v1
	SystemGetConfComputeCapabilities                  = libnvml.SystemGetConfComputeCapabilities
	SystemGetConfComputeGpusReadyState                = libnvml.SystemGetConfComputeGpusReadyState
	SystemGetConfComputeKeyRotationThresholdInfo      = libnvml.SystemGetConfComputeKeyRotationThresholdInfo
	SystemGetConfComputeSettings                      = libnvml.SystemGetConfComputeSettings
	SystemGetConfComputeSettings_v2                   = libnvml.SystemGetConfComputeSettings_v2
	SystemGetConfComputeState                         = libnvml.SystemGetConfComputeState
	SystemGetCudaDriverVersion                        = libnvml.SystemGetCudaDriverVersion
	SystemGetCudaDriverVersion_v2                     = libnvml.SystemGetCudaDriverVersion_v2
	SystemGetDriverBranch                             = libnvml.SystemGetDriverBranch
	SystemGetDriverVersion                            = libnvml.SystemGetDriverVersion
	SystemGetHicVersion                               = libnvml.SystemGetHicVersion
	SystemGetNVMLVersion                              = libnvml.SystemGetNVMLVersion
	SystemGetNvlinkBwMode                             = libnvml.SystemGetNvlinkBwMode
	SystemGetProcessName                              = libnvml.SystemGetProcessName
	SystemGetTopologyGpuSet                           = libnvml.SystemGetTopologyGpuSet
	SystemRegisterEvents                              = libnvml.SystemRegisterEvents
	SystemSetConfComputeGpusReadyState                = libnvml.SystemSetConfComputeGpusReadyState
	SystemSetConfComputeKeyRotationThresholdInfo      = libnvml.SystemSetConfComputeKeyRotationThresholdInfo
	SystemSetNvlinkBwMode                             = libnvml.SystemSetNvlinkBwMode
	UnitGetCount                                      = libnvml.UnitGetCount
	UnitGetDevices                                    = libnvml.UnitGetDevices
	UnitGetFanSpeedInfo                               = libnvml.UnitGetFanSpeedInfo
	UnitGetHandleByIndex                              = libnvml.UnitGetHandleByIndex
	UnitGetLedState                                   = libnvml.UnitGetLedState
	UnitGetPsuInfo                                    = libnvml.UnitGetPsuInfo
	UnitGetTemperature                                = libnvml.UnitGetTemperature
	UnitGetUnitInfo                                   = libnvml.UnitGetUnitInfo
	UnitSetLedState                                   = libnvml.UnitSetLedState
	VgpuInstanceClearAccountingPids                   = libnvml.VgpuInstanceClearAccountingPids
	VgpuInstanceGetAccountingMode                     = libnvml.VgpuInstanceGetAccountingMode
	VgpuInstanceGetAccountingPids                     = libnvml.VgpuInstanceGetAccountingPids
	VgpuInstanceGetAccountingStats                    = libnvml.VgpuInstanceGetAccountingStats
	VgpuInstanceGetEccMode                            = libnvml.VgpuInstanceGetEccMode
	VgpuInstanceGetEncoderCapacity                    = libnvml.VgpuInstanceGetEncoderCapacity
	VgpuInstanceGetEncoderSessions                    = libnvml.VgpuInstanceGetEncoderSessions
	VgpuInstanceGetEncoderStats                       = libnvml.VgpuInstanceGetEncoderStats
	VgpuInstanceGetFBCSessions                        = libnvml.VgpuInstanceGetFBCSessions
	VgpuInstanceGetFBCStats                           = libnvml.VgpuInstanceGetFBCStats
	VgpuInstanceGetFbUsage                            = libnvml.VgpuInstanceGetFbUsage
	VgpuInstanceGetFrameRateLimit                     = libnvml.VgpuInstanceGetFrameRateLimit
	VgpuInstanceGetGpuInstanceId                      = libnvml.VgpuInstanceGetGpuInstanceId
	VgpuInstanceGetGpuPciId                           = libnvml.VgpuInstanceGetGpuPciId
	VgpuInstanceGetLicenseInfo                        = libnvml.VgpuInstanceGetLicenseInfo
	VgpuInstanceGetLicenseStatus                      = libnvml.VgpuInstanceGetLicenseStatus
	VgpuInstanceGetMdevUUID                           = libnvml.VgpuInstanceGetMdevUUID
	VgpuInstanceGetMetadata                           = libnvml.VgpuInstanceGetMetadata
	VgpuInstanceGetRuntimeStateSize                   = libnvml.VgpuInstanceGetRuntimeStateSize
	VgpuInstanceGetType                               = libnvml.VgpuInstanceGetType
	VgpuInstanceGetUUID                               = libnvml.VgpuInstanceGetUUID
	VgpuInstanceGetVmDriverVersion                    = libnvml.VgpuInstanceGetVmDriverVersion
	VgpuInstanceGetVmID                               = libnvml.VgpuInstanceGetVmID
	VgpuInstanceSetEncoderCapacity                    = libnvml.VgpuInstanceSetEncoderCapacity
	VgpuTypeGetBAR1Info                               = libnvml.VgpuTypeGetBAR1Info
	VgpuTypeGetCapabilities                           = libnvml.VgpuTypeGetCapabilities
	VgpuTypeGetClass                                  = libnvml.VgpuTypeGetClass
	VgpuTypeGetDeviceID                               = libnvml.VgpuTypeGetDeviceID
	VgpuTypeGetFrameRateLimit                         = libnvml.VgpuTypeGetFrameRateLimit
	VgpuTypeGetFramebufferSize                        = libnvml.VgpuTypeGetFramebufferSize
	VgpuTypeGetGpuInstanceProfileId                   = libnvml.VgpuTypeGetGpuInstanceProfileId
	VgpuTypeGetID                                     = libnvml.VgpuTypeGetID
	VgpuTypeGetLicense                                = libnvml.VgpuTypeGetLicense
	VgpuTypeGetMaxInstances                           = libnvml.VgpuTypeGetMaxInstances
	VgpuTypeGetMaxInstancesPerGpuInstance             = libnvml.VgpuTypeGetMaxInstancesPerGpuInstance
	VgpuTypeGetMaxInstancesPerVm                      = libnvml.VgpuTypeGetMaxInstancesPerVm
	VgpuTypeGetName                                   = libnvml.VgpuTypeGetName
	VgpuTypeGetNumDisplayHeads                        = libnvml.VgpuTypeGetNumDisplayHeads
	VgpuTypeGetResolution                             = libnvml.VgpuTypeGetResolution
)

// Interface represents the interface for the library type.
//
//go:generate moq -out mock/interface.go -pkg mock . Interface:Interface
type Interface interface {
	ComputeInstanceDestroy(ComputeInstance) Return
	ComputeInstanceGetInfo(ComputeInstance) (ComputeInstanceInfo, Return)
	DeviceClearAccountingPids(Device) Return
	DeviceClearCpuAffinity(Device) Return
	DeviceClearEccErrorCounts(Device, EccCounterType) Return
	DeviceClearFieldValues(Device, []FieldValue) Return
	DeviceCreateGpuInstance(Device, *GpuInstanceProfileInfo) (GpuInstance, Return)
	DeviceCreateGpuInstanceWithPlacement(Device, *GpuInstanceProfileInfo, *GpuInstancePlacement) (GpuInstance, Return)
	DeviceDiscoverGpus() (PciInfo, Return)
	DeviceFreezeNvLinkUtilizationCounter(Device, int, int, EnableState) Return
	DeviceGetAPIRestriction(Device, RestrictedAPI) (EnableState, Return)
	DeviceGetAccountingBufferSize(Device) (int, Return)
	DeviceGetAccountingMode(Device) (EnableState, Return)
	DeviceGetAccountingPids(Device) ([]int, Return)
	DeviceGetAccountingStats(Device, uint32) (AccountingStats, Return)
	DeviceGetAccountingStats_v2(Device, uint32) (AccountingStats_v2, Return)
	DeviceGetActiveVgpus(Device) ([]VgpuInstance, Return)
	DeviceGetAdaptiveClockInfoStatus(Device) (uint32, Return)
	DeviceGetAdaptiveTgpModeInfo_v1(Device) (AdaptiveTgpModeInfo_v1, Return)
	DeviceGetAddressingMode(Device) (DeviceAddressingMode, Return)
	DeviceGetApplicationsClock(Device, ClockType) (uint32, Return)
	DeviceGetArchitecture(Device) (DeviceArchitecture, Return)
	DeviceGetAttributes(Device) (DeviceAttributes, Return)
	DeviceGetAutoBoostedClocksEnabled(Device) (EnableState, EnableState, Return)
	DeviceGetBAR1MemoryInfo(Device) (BAR1Memory, Return)
	DeviceGetBBXTimeData_v1(Device) (BBXTimeData_v1, Return)
	DeviceGetBankRemapperStatus_v1(Device) (EccBankRemapperStatus_v1, Return)
	DeviceGetBoardId(Device) (uint32, Return)
	DeviceGetBoardPartNumber(Device) (string, Return)
	DeviceGetBrand(Device) (BrandType, Return)
	DeviceGetBridgeChipInfo(Device) (BridgeChipHierarchy, Return)
	DeviceGetBusType(Device) (BusType, Return)
	DeviceGetC2cModeInfoV(Device) C2cModeInfoHandler
	DeviceGetCapabilities(Device) (DeviceCapabilities, Return)
	DeviceGetClkMonStatus(Device) (ClkMonStatus, Return)
	DeviceGetClock(Device, ClockType, ClockId) (uint32, Return)
	DeviceGetClockInfo(Device, ClockType) (uint32, Return)
	DeviceGetClockOffsets(Device) (ClockOffset, Return)
	DeviceGetComputeInstanceId(Device) (int, Return)
	DeviceGetComputeMode(Device) (ComputeMode, Return)
	DeviceGetComputeRunningProcesses(Device) ([]ProcessInfo, Return)
	DeviceGetConfComputeGpuAttestationReport(Device, *ConfComputeGpuAttestationReport) Return
	DeviceGetConfComputeGpuCertificate(Device) (ConfComputeGpuCertificate, Return)
	DeviceGetConfComputeMemSizeInfo(Device) (ConfComputeMemSizeInfo, Return)
	DeviceGetConfComputeProtectedMemoryUsage(Device) (Memory, Return)
	DeviceGetCoolerInfo(Device) (CoolerInfo, Return)
	DeviceGetCount() (int, Return)
	DeviceGetCpuAffinity(Device, int) ([]uint, Return)
	DeviceGetCpuAffinityWithinScope(Device, int, AffinityScope) ([]uint, Return)
	DeviceGetCreatableVgpus(Device) ([]VgpuTypeId, Return)
	DeviceGetCudaComputeCapability(Device) (int, int, Return)
	DeviceGetCurrPcieLinkGeneration(Device) (int, Return)
	DeviceGetCurrPcieLinkWidth(Device) (int, Return)
	DeviceGetCurrentClockFreqs(Device) (DeviceCurrentClockFreqs, Return)
	DeviceGetCurrentClocksEventReasons(Device) (uint64, Return)
	DeviceGetCurrentClocksThrottleReasons(Device) (uint64, Return)
	DeviceGetDecoderUtilization(Device) (uint32, uint32, Return)
	DeviceGetDefaultApplicationsClock(Device, ClockType) (uint32, Return)
	DeviceGetDefaultEccMode(Device) (EnableState, Return)
	DeviceGetDetailedEccErrors(Device, MemoryErrorType, EccCounterType) (EccErrorCounts, Return)
	DeviceGetDeviceHandleFromMigDeviceHandle(Device) (Device, Return)
	DeviceGetDisplayActive(Device) (EnableState, Return)
	DeviceGetDisplayMode(Device) (EnableState, Return)
	DeviceGetDramEncryptionMode(Device) (DramEncryptionInfo, DramEncryptionInfo, Return)
	DeviceGetDriverModel(Device) (DriverModel, DriverModel, Return)
	DeviceGetDriverModel_v2(Device) (DriverModel, DriverModel, Return)
	DeviceGetDynamicPstatesInfo(Device) (GpuDynamicPstatesInfo, Return)
	DeviceGetEccMode(Device) (EnableState, EnableState, Return)
	DeviceGetEncoderCapacity(Device, EncoderType) (int, Return)
	DeviceGetEncoderSessions(Device) ([]EncoderSessionInfo, Return)
	DeviceGetEncoderStats(Device) (int, uint32, uint32, Return)
	DeviceGetEncoderUtilization(Device) (uint32, uint32, Return)
	DeviceGetEnforcedPowerLimit(Device) (uint32, Return)
	DeviceGetFBCSessions(Device) ([]FBCSessionInfo, Return)
	DeviceGetFBCStats(Device) (FBCStats, Return)
	DeviceGetFanControlPolicy_v2(Device, int) (FanControlPolicy, Return)
	DeviceGetFanSpeed(Device) (uint32, Return)
	DeviceGetFanSpeedRPM(Device) (FanSpeedInfo, Return)
	DeviceGetFanSpeed_v2(Device, int) (uint32, Return)
	DeviceGetFieldValues(Device, []FieldValue) Return
	DeviceGetGpcClkMinMaxVfOffset(Device) (int, int, Return)
	DeviceGetGpcClkVfOffset(Device) (int, Return)
	DeviceGetGpuFabricInfo(Device) (GpuFabricInfo, Return)
	DeviceGetGpuFabricInfoV(Device) GpuFabricInfoHandler
	DeviceGetGpuFabricInfo_v4(Device) (GpuFabricInfo_v4, Return)
	DeviceGetGpuFabricInfo_v5(Device) (GpuFabricInfo_v5, Return)
	DeviceGetGpuInstanceById(Device, int) (GpuInstance, Return)
	DeviceGetGpuInstanceId(Device) (int, Return)
	DeviceGetGpuInstancePossiblePlacements(Device, *GpuInstanceProfileInfo) ([]GpuInstancePlacement, Return)
	DeviceGetGpuInstanceProfileInfo(Device, int) (GpuInstanceProfileInfo, Return)
	DeviceGetGpuInstanceProfileInfoByIdV(Device, int) GpuInstanceProfileInfoByIdHandler
	DeviceGetGpuInstanceProfileInfoV(Device, int) GpuInstanceProfileInfoHandler
	DeviceGetGpuInstanceRemainingCapacity(Device, *GpuInstanceProfileInfo) (int, Return)
	DeviceGetGpuInstances(Device, *GpuInstanceProfileInfo) ([]GpuInstance, Return)
	DeviceGetGpuMaxPcieLinkGeneration(Device) (int, Return)
	DeviceGetGpuOperationMode(Device) (GpuOperationMode, GpuOperationMode, Return)
	DeviceGetGpuUptime_v1(Device) (GpuUptime_v1, Return)
	DeviceGetGraphicsRunningProcesses(Device) ([]ProcessInfo, Return)
	DeviceGetGridLicensableFeatures(Device) (GridLicensableFeatures, Return)
	DeviceGetGspFirmwareMode(Device) (bool, bool, Return)
	DeviceGetGspFirmwareVersion(Device) (string, Return)
	DeviceGetHandleByIndex(int) (Device, Return)
	DeviceGetHandleByPciBusId(string) (Device, Return)
	DeviceGetHandleBySerial(string) (Device, Return)
	DeviceGetHandleByUUID(string) (Device, Return)
	DeviceGetHandleByUUIDV(*UUID) (Device, Return)
	DeviceGetHostVgpuMode(Device) (HostVgpuMode, Return)
	DeviceGetHostname_v1(Device) (string, Return)
	DeviceGetIndex(Device) (int, Return)
	DeviceGetInforomConfigurationChecksum(Device) (uint32, Return)
	DeviceGetInforomImageVersion(Device) (string, Return)
	DeviceGetInforomVersion(Device, InforomObject) (string, Return)
	DeviceGetIrqNum(Device) (int, Return)
	DeviceGetJpgUtilization(Device) (uint32, uint32, Return)
	DeviceGetLastBBXFlushTime(Device) (uint64, uint, Return)
	DeviceGetMPSComputeRunningProcesses(Device) ([]ProcessInfo, Return)
	DeviceGetMarginTemperature(Device) (MarginTemperature, Return)
	DeviceGetMaxClockInfo(Device, ClockType) (uint32, Return)
	DeviceGetMaxCustomerBoostClock(Device, ClockType) (uint32, Return)
	DeviceGetMaxMigDeviceCount(Device) (int, Return)
	DeviceGetMaxPcieLinkGeneration(Device) (int, Return)
	DeviceGetMaxPcieLinkWidth(Device) (int, Return)
	DeviceGetMemClkMinMaxVfOffset(Device) (int, int, Return)
	DeviceGetMemClkVfOffset(Device) (int, Return)
	DeviceGetMemoryAffinity(Device, int, AffinityScope) ([]uint, Return)
	DeviceGetMemoryBusWidth(Device) (uint32, Return)
	DeviceGetMemoryErrorCounter(Device, MemoryErrorType, EccCounterType, MemoryLocation) (uint64, Return)
	DeviceGetMemoryInfo(Device) (Memory, Return)
	DeviceGetMemoryInfo_v2(Device) (Memory_v2, Return)
	DeviceGetMemoryLimits_v1(Device, string) (MemoryLimits_v1, Return)
	DeviceGetMigDeviceHandleByIndex(Device, int) (Device, Return)
	DeviceGetMigMode(Device) (int, int, Return)
	DeviceGetMinMaxClockOfPState(Device, ClockType, Pstates) (uint32, uint32, Return)
	DeviceGetMinMaxFanSpeed(Device) (int, int, Return)
	DeviceGetMinorNumber(Device) (int, Return)
	DeviceGetModuleId(Device) (int, Return)
	DeviceGetMultiGpuBoard(Device) (int, Return)
	DeviceGetName(Device) (string, Return)
	DeviceGetNumFans(Device) (int, Return)
	DeviceGetNumGpuCores(Device) (int, Return)
	DeviceGetNumaNodeId(Device) (int, Return)
	DeviceGetNvLinkCapability(Device, int, NvLinkCapability) (uint32, Return)
	DeviceGetNvLinkErrorCounter(Device, int, NvLinkErrorCounter) (uint64, Return)
	DeviceGetNvLinkInfo(Device) NvLinkInfoHandler
	DeviceGetNvLinkInfo_v3(Device) (NvLinkInfo_v3, Return)
	DeviceGetNvLinkRemoteDeviceType(Device, int) (IntNvLinkDeviceType, Return)
	DeviceGetNvLinkRemotePciInfo(Device, int) (PciInfo, Return)
	DeviceGetNvLinkState(Device, int) (EnableState, Return)
	DeviceGetNvLinkTelemetrySamples_v1(Device, NvlinkTelemetrySamples_v1) (NvlinkTelemetrySamples_v1, Return)
	DeviceGetNvLinkUtilizationControl(Device, int, int) (NvLinkUtilizationControl, Return)
	DeviceGetNvLinkUtilizationCounter(Device, int, int) (uint64, uint64, Return)
	DeviceGetNvLinkVersion(Device, int) (uint32, Return)
	DeviceGetNvlinkBwMode(Device) (NvlinkGetBwMode, Return)
	DeviceGetNvlinkNvlePrivateInfo_v1(Device) (NvlinkNvlePrivateInfo_v1, Return)
	DeviceGetNvlinkRemapTableInfo_v1(Device) (NvlinkGetRemapTableInfo_v1, Return)
	DeviceGetNvlinkSupportedBwModes(Device) (NvlinkSupportedBwModes, Return)
	DeviceGetOfaUtilization(Device) (uint32, uint32, Return)
	DeviceGetP2PStatus(Device, Device, GpuP2PCapsIndex) (GpuP2PStatus, Return)
	DeviceGetPciInfo(Device) (PciInfo, Return)
	DeviceGetPciInfoExt(Device) (PciInfoExt, Return)
	DeviceGetPcieLinkMaxSpeed(Device) (uint32, Return)
	DeviceGetPcieReplayCounter(Device) (int, Return)
	DeviceGetPcieSpeed(Device) (int, Return)
	DeviceGetPcieThroughput(Device, PcieUtilCounter) (uint32, Return)
	DeviceGetPdi(Device) (Pdi, Return)
	DeviceGetPerformanceModes(Device) (DevicePerfModes, Return)
	DeviceGetPerformanceState(Device) (Pstates, Return)
	DeviceGetPersistenceMode(Device) (EnableState, Return)
	DeviceGetPgpuMetadataString(Device) (string, Return)
	DeviceGetPlatformInfo(Device) (PlatformInfo, Return)
	DeviceGetPowerManagementDefaultLimit(Device) (uint32, Return)
	DeviceGetPowerManagementLimit(Device) (uint32, Return)
	DeviceGetPowerManagementLimitConstraints(Device) (uint32, uint32, Return)
	DeviceGetPowerManagementMode(Device) (EnableState, Return)
	DeviceGetPowerMizerMode_v1(Device) (DevicePowerMizerModes_v1, Return)
	DeviceGetPowerSource(Device) (PowerSource, Return)
	DeviceGetPowerState(Device) (Pstates, Return)
	DeviceGetPowerUsage(Device) (uint32, Return)
	DeviceGetProcessUtilization(Device, uint64) ([]ProcessUtilizationSample, Return)
	DeviceGetProcessesUtilizationInfo(Device) (ProcessesUtilizationInfo, Return)
	DeviceGetRemappedRows(Device) (int, int, bool, bool, Return)
	DeviceGetRemappedRows_v2(Device) (RemappedRowsInfo_v2, Return)
	DeviceGetRepairStatus(Device) (RepairStatus, Return)
	DeviceGetRetiredPages(Device, PageRetirementCause) ([]uint64, Return)
	DeviceGetRetiredPagesPendingStatus(Device) (EnableState, Return)
	DeviceGetRetiredPages_v2(Device, PageRetirementCause) ([]uint64, []uint64, Return)
	DeviceGetRowRemapperHistogram(Device) (RowRemapperHistogramValues, Return)
	DeviceGetRunningProcessDetailList(Device) (ProcessDetailList, Return)
	DeviceGetSamples(Device, SamplingType, uint64) (ValueType, []Sample, Return)
	DeviceGetSerial(Device) (string, Return)
	DeviceGetSramEccErrorStatus(Device) (EccSramErrorStatus, Return)
	DeviceGetSramUniqueUncorrectedEccErrorCounts(Device, *EccSramUniqueUncorrectedErrorCounts) Return
	DeviceGetSupportedClocksEventReasons(Device) (uint64, Return)
	DeviceGetSupportedClocksThrottleReasons(Device) (uint64, Return)
	DeviceGetSupportedEventTypes(Device) (uint64, Return)
	DeviceGetSupportedGraphicsClocks(Device, int) ([]uint32, Return)
	DeviceGetSupportedMemoryClocks(Device) ([]uint32, Return)
	DeviceGetSupportedPerformanceStates(Device) ([]Pstates, Return)
	DeviceGetSupportedVgpus(Device) ([]VgpuTypeId, Return)
	DeviceGetTargetFanSpeed(Device, int) (int, Return)
	DeviceGetTemperature(Device, TemperatureSensors) (uint32, Return)
	DeviceGetTemperatureThreshold(Device, TemperatureThresholds) (uint32, Return)
	DeviceGetTemperatureV(Device) TemperatureHandler
	DeviceGetThermalSettings(Device, uint32) (GpuThermalSettings, Return)
	DeviceGetTopologyCommonAncestor(Device, Device) (GpuTopologyLevel, Return)
	DeviceGetTopologyNearestGpus(Device, GpuTopologyLevel) ([]Device, Return)
	DeviceGetTotalEccErrors(Device, MemoryErrorType, EccCounterType) (uint64, Return)
	DeviceGetTotalEnergyConsumption(Device) (uint64, Return)
	DeviceGetUUID(Device) (string, Return)
	DeviceGetUnrepairableMemoryFlag_v1(Device) (UnrepairableMemoryStatus_v1, Return)
	DeviceGetUtilizationRates(Device) (Utilization, Return)
	DeviceGetVbiosVersion(Device) (string, Return)
	DeviceGetVgpuCapabilities(Device, DeviceVgpuCapability) (bool, Return)
	DeviceGetVgpuHeterogeneousMode(Device) (VgpuHeterogeneousMode, Return)
	DeviceGetVgpuInstancesUtilizationInfo(Device) (VgpuInstancesUtilizationInfo, Return)
	DeviceGetVgpuMetadata(Device) (VgpuPgpuMetadata, Return)
	DeviceGetVgpuProcessUtilization(Device, uint64) ([]VgpuProcessUtilizationSample, Return)
	DeviceGetVgpuProcessesUtilizationInfo(Device) (VgpuProcessesUtilizationInfo, Return)
	DeviceGetVgpuSchedulerCapabilities(Device) (VgpuSchedulerCapabilities, Return)
	DeviceGetVgpuSchedulerLog(Device) (VgpuSchedulerLog, Return)
	DeviceGetVgpuSchedulerLog_v2(Device, VgpuSchedulerLogInfo_v2) (VgpuSchedulerLogInfo_v2, Return)
	DeviceGetVgpuSchedulerState(Device) (VgpuSchedulerGetState, Return)
	DeviceGetVgpuSchedulerState_v2(Device, VgpuSchedulerStateInfo_v2) (VgpuSchedulerStateInfo_v2, Return)
	DeviceGetVgpuTypeCreatablePlacements(Device, VgpuTypeId) (VgpuPlacementList, Return)
	DeviceGetVgpuTypeSupportedPlacements(Device, VgpuTypeId) (VgpuPlacementList, Return)
	DeviceGetVgpuUtilization(Device, uint64) (ValueType, []VgpuInstanceUtilizationSample, Return)
	DeviceGetViolationStatus(Device, PerfPolicyType) (ViolationTime, Return)
	DeviceGetVirtualizationMode(Device) (GpuVirtualizationMode, Return)
	DeviceIsMigDeviceHandle(Device) (bool, Return)
	DeviceLockNvlinkRemapTable_v1(Device, *NvlinkLockRemapTable_v1) Return
	DeviceModifyDrainState(*PciInfo, EnableState) Return
	DeviceOnSameBoard(Device, Device) (int, Return)
	DevicePerfMetricsGetSamples_v1(Device) (PerfMetricsSamples_v1, Return)
	DevicePowerSmoothingActivatePresetProfile(Device, *PowerSmoothingProfile) Return
	DevicePowerSmoothingSetState(Device, *PowerSmoothingState) Return
	DevicePowerSmoothingUpdatePresetProfileParam(Device, *PowerSmoothingProfile) Return
	DeviceQueryDrainState(*PciInfo) (EnableState, Return)
	DeviceReadPRMCounters_v1(Device, []PRMCounterId, int) ([]PRMCounter_v1, Return)
	DeviceReadWritePRM_v1(Device, *PRMTLV_v1) Return
	DeviceRegisterEvents(Device, uint64, EventSet) Return
	DeviceRemoveGpu(*PciInfo) Return
	DeviceRemoveGpu_v2(*PciInfo, DetachGpuState, PcieLinkState) Return
	DeviceResetApplicationsClocks(Device) Return
	DeviceResetGpuLockedClocks(Device) Return
	DeviceResetMemoryLockedClocks(Device) Return
	DeviceResetNvLinkErrorCounters(Device, int) Return
	DeviceResetNvLinkUtilizationCounter(Device, int, int) Return
	DeviceSetAPIRestriction(Device, RestrictedAPI, EnableState) Return
	DeviceSetAccountingMode(Device, EnableState) Return
	DeviceSetAdaptiveTgpMode_v1(Device, EnableState) Return
	DeviceSetApplicationsClocks(Device, uint32, uint32) Return
	DeviceSetAutoBoostedClocksEnabled(Device, EnableState) Return
	DeviceSetClockOffsets(Device, ClockOffset) Return
	DeviceSetComputeMode(Device, ComputeMode) Return
	DeviceSetConfComputeUnprotectedMemSize(Device, uint64) Return
	DeviceSetCpuAffinity(Device) Return
	DeviceSetDefaultAutoBoostedClocksEnabled(Device, EnableState, uint32) Return
	DeviceSetDefaultFanSpeed_v2(Device, int) Return
	DeviceSetDramEncryptionMode(Device, *DramEncryptionInfo) Return
	DeviceSetDriverModel(Device, DriverModel, uint32) Return
	DeviceSetEccMode(Device, EnableState) Return
	DeviceSetFanControlPolicy(Device, int, FanControlPolicy) Return
	DeviceSetFanSpeed_v2(Device, int, int) Return
	DeviceSetGpcClkVfOffset(Device, int) Return
	DeviceSetGpuLockedClocks(Device, uint32, uint32) Return
	DeviceSetGpuOperationMode(Device, GpuOperationMode) Return
	DeviceSetHostname_v1(Device, string) Return
	DeviceSetMemClkVfOffset(Device, int) Return
	DeviceSetMemoryLimits_v1(Device, string, uint64, uint64) Return
	DeviceSetMemoryLockedClocks(Device, uint32, uint32) Return
	DeviceSetMigMode(Device, int) (Return, Return)
	DeviceSetNvLinkDeviceLowPowerThreshold(Device, *NvLinkPowerThres) Return
	DeviceSetNvLinkUtilizationControl(Device, int, int, *NvLinkUtilizationControl, bool) Return
	DeviceSetNvlinkBwMode(Device, *NvlinkSetBwMode) Return
	DeviceSetNvlinkBwModeAsync_v1(Device, *NvlinkSetBwModeAsync_v1) Return
	DeviceSetNvlinkNvleReady_v1(Device, *NvlinkSetNvleReady_v1) Return
	DeviceSetPersistenceMode(Device, EnableState) Return
	DeviceSetPowerManagementLimit(Device, uint32) Return
	DeviceSetPowerManagementLimit_v2(Device, *PowerValue_v2) Return
	DeviceSetRusdSettings_v1(Device, RusdSettings_v1) Return
	DeviceSetTemperatureThreshold(Device, TemperatureThresholds, int) Return
	DeviceSetVgpuCapabilities(Device, DeviceVgpuCapability, EnableState) Return
	DeviceSetVgpuHeterogeneousMode(Device, VgpuHeterogeneousMode) Return
	DeviceSetVgpuSchedulerState(Device, *VgpuSchedulerSetState) Return
	DeviceSetVgpuSchedulerState_v2(Device, *VgpuSchedulerState_v2) Return
	DeviceSetVirtualizationMode(Device, GpuVirtualizationMode) Return
	DeviceSetupNvlinkNvleEncryptionKey_v1(Device, *NvlinkSetupNvleEncryptionKey_v1) Return
	DeviceValidateInforom(Device) Return
	DeviceVgpuForceGspUnload(Device) Return
	DeviceWorkloadPowerProfileClearRequestedProfiles(Device, *WorkloadPowerProfileRequestedProfiles) Return
	DeviceWorkloadPowerProfileGetCurrentProfiles(Device) (WorkloadPowerProfileCurrentProfiles, Return)
	DeviceWorkloadPowerProfileGetProfilesInfo(Device) (WorkloadPowerProfileProfilesInfo, Return)
	DeviceWorkloadPowerProfileSetRequestedProfiles(Device, *WorkloadPowerProfileRequestedProfiles) Return
	DeviceWorkloadPowerProfileUpdateProfiles_v1(Device, PowerProfileOperation, []PowerProfileType) Return
	ErrorString(Return) string
	EventSetCreate() (EventSet, Return)
	EventSetFree(EventSet) Return
	EventSetGetContextCount_v1(EventSet) (GetContextCount_v1, Return)
	EventSetGetContextData_v1(EventSet, GetContextData_v1) (GetContextData_v1, Return)
	EventSetGetContextInfo_v1(EventSet, uint32) (GetContextInfo_v1, Return)
	EventSetGetGpuOperationalEventContextLegacyXid_v1(EventSet, uint32) (uint32, Return)
	EventSetRegisterGpuOperationalEvents_v1(EventSet, *GpuOperationalEventConfig_v1) Return
	EventSetWait(EventSet, uint32) (EventData, Return)
	EventSetWait_v3(EventSet, uint32) (EventSetWaitData_v3, Return)
	Extensions() ExtendedInterface
	GetExcludedDeviceCount() (int, Return)
	GetExcludedDeviceInfoByIndex(int) (ExcludedDeviceInfo, Return)
	GetVgpuCompatibility(*VgpuMetadata, *VgpuPgpuMetadata) (VgpuPgpuCompatibility, Return)
	GetVgpuDriverCapabilities(VgpuDriverCapability) (bool, Return)
	GetVgpuVersion() (VgpuVersion, VgpuVersion, Return)
	GpmMetricsGet(*GpmMetricsGetType) Return
	GpmMetricsGetV(*GpmMetricsGetType) GpmMetricsGetVType
	GpmMigSampleGet(Device, int, GpmSample) Return
	GpmQueryDeviceSupport(Device) (GpmSupport, Return)
	GpmQueryDeviceSupportV(Device) GpmSupportV
	GpmQueryIfStreamingEnabled(Device) (uint32, Return)
	GpmSampleAlloc() (GpmSample, Return)
	GpmSampleFree(GpmSample) Return
	GpmSampleGet(Device, GpmSample) Return
	GpmSetStreamingEnabled(Device, uint32) Return
	GpuInstanceCreateComputeInstance(GpuInstance, *ComputeInstanceProfileInfo) (ComputeInstance, Return)
	GpuInstanceCreateComputeInstanceWithPlacement(GpuInstance, *ComputeInstanceProfileInfo, *ComputeInstancePlacement) (ComputeInstance, Return)
	GpuInstanceDestroy(GpuInstance) Return
	GpuInstanceGetActiveVgpus(GpuInstance) (ActiveVgpuInstanceInfo, Return)
	GpuInstanceGetComputeInstanceById(GpuInstance, int) (ComputeInstance, Return)
	GpuInstanceGetComputeInstancePossiblePlacements(GpuInstance, *ComputeInstanceProfileInfo) ([]ComputeInstancePlacement, Return)
	GpuInstanceGetComputeInstanceProfileInfo(GpuInstance, int, int) (ComputeInstanceProfileInfo, Return)
	GpuInstanceGetComputeInstanceProfileInfoV(GpuInstance, int, int) ComputeInstanceProfileInfoHandler
	GpuInstanceGetComputeInstanceRemainingCapacity(GpuInstance, *ComputeInstanceProfileInfo) (int, Return)
	GpuInstanceGetComputeInstances(GpuInstance, *ComputeInstanceProfileInfo) ([]ComputeInstance, Return)
	GpuInstanceGetCreatableVgpus(GpuInstance) (VgpuTypeIdInfo, Return)
	GpuInstanceGetInfo(GpuInstance) (GpuInstanceInfo, Return)
	GpuInstanceGetVgpuHeterogeneousMode(GpuInstance) (VgpuHeterogeneousMode, Return)
	GpuInstanceGetVgpuSchedulerLog(GpuInstance) (VgpuSchedulerLogInfo, Return)
	GpuInstanceGetVgpuSchedulerLog_v2(GpuInstance, VgpuSchedulerLogInfo_v2) (VgpuSchedulerLogInfo_v2, Return)
	GpuInstanceGetVgpuSchedulerState(GpuInstance) (VgpuSchedulerStateInfo, Return)
	GpuInstanceGetVgpuSchedulerState_v2(GpuInstance, VgpuSchedulerStateInfo_v2) (VgpuSchedulerStateInfo_v2, Return)
	GpuInstanceGetVgpuTypeCreatablePlacements(GpuInstance) (VgpuCreatablePlacementInfo, Return)
	GpuInstanceSetVgpuHeterogeneousMode(GpuInstance, *VgpuHeterogeneousMode) Return
	GpuInstanceSetVgpuSchedulerState(GpuInstance, *VgpuSchedulerState) Return
	GpuInstanceSetVgpuSchedulerState_v2(GpuInstance, *VgpuSchedulerState_v2) Return
	Init() Return
	InitWithFlags(uint32) Return
	SetVgpuVersion(*VgpuVersion) Return
	Shutdown() Return
	SystemEventSetCreate(*SystemEventSetCreateRequest) Return
	SystemEventSetFree(*SystemEventSetFreeRequest) Return
	SystemEventSetWait(*SystemEventSetWaitRequest) Return
	SystemGetCPER_v1(*GetCPER_v1) Return
	SystemGetConfComputeCapabilities() (ConfComputeSystemCaps, Return)
	SystemGetConfComputeGpusReadyState() (uint32, Return)
	SystemGetConfComputeKeyRotationThresholdInfo() (ConfComputeGetKeyRotationThresholdInfo, Return)
	SystemGetConfComputeSettings() (SystemConfComputeSettings, Return)
	SystemGetConfComputeSettings_v2() (SystemConfComputeSettings_v2, Return)
	SystemGetConfComputeState() (ConfComputeSystemState, Return)
	SystemGetCudaDriverVersion() (int, Return)
	SystemGetCudaDriverVersion_v2() (int, Return)
	SystemGetDriverBranch() (SystemDriverBranchInfo, Return)
	SystemGetDriverVersion() (string, Return)
	SystemGetHicVersion() ([]HwbcEntry, Return)
	SystemGetNVMLVersion() (string, Return)
	SystemGetNvlinkBwMode() (uint32, Return)
	SystemGetProcessName(int) (string, Return)
	SystemGetTopologyGpuSet(int) ([]Device, Return)
	SystemRegisterEvents(*SystemRegisterEventRequest) Return
	SystemSetConfComputeGpusReadyState(uint32) Return
	SystemSetConfComputeKeyRotationThresholdInfo(ConfComputeSetKeyRotationThresholdInfo) Return
	SystemSetNvlinkBwMode(uint32) Return
	UnitGetCount() (int, Return)
	UnitGetDevices(Unit) ([]Device, Return)
	UnitGetFanSpeedInfo(Unit) (UnitFanSpeeds, Return)
	UnitGetHandleByIndex(int) (Unit, Return)
	UnitGetLedState(Unit) (LedState, Return)
	UnitGetPsuInfo(Unit) (PSUInfo, Return)
	UnitGetTemperature(Unit, int) (uint32, Return)
	UnitGetUnitInfo(Unit) (UnitInfo, Return)
	UnitSetLedState(Unit, LedColor) Return
	VgpuInstanceClearAccountingPids(VgpuInstance) Return
	VgpuInstanceGetAccountingMode(VgpuInstance) (EnableState, Return)
	VgpuInstanceGetAccountingPids(VgpuInstance) ([]int, Return)
	VgpuInstanceGetAccountingStats(VgpuInstance, int) (AccountingStats, Return)
	VgpuInstanceGetEccMode(VgpuInstance) (EnableState, Return)
	VgpuInstanceGetEncoderCapacity(VgpuInstance) (int, Return)
	VgpuInstanceGetEncoderSessions(VgpuInstance) (int, EncoderSessionInfo, Return)
	VgpuInstanceGetEncoderStats(VgpuInstance) (int, uint32, uint32, Return)
	VgpuInstanceGetFBCSessions(VgpuInstance) (int, FBCSessionInfo, Return)
	VgpuInstanceGetFBCStats(VgpuInstance) (FBCStats, Return)
	VgpuInstanceGetFbUsage(VgpuInstance) (uint64, Return)
	VgpuInstanceGetFrameRateLimit(VgpuInstance) (uint32, Return)
	VgpuInstanceGetGpuInstanceId(VgpuInstance) (int, Return)
	VgpuInstanceGetGpuPciId(VgpuInstance) (string, Return)
	VgpuInstanceGetLicenseInfo(VgpuInstance) (VgpuLicenseInfo, Return)
	VgpuInstanceGetLicenseStatus(VgpuInstance) (int, Return)
	VgpuInstanceGetMdevUUID(VgpuInstance) (string, Return)
	VgpuInstanceGetMetadata(VgpuInstance) (VgpuMetadata, Return)
	VgpuInstanceGetRuntimeStateSize(VgpuInstance) (VgpuRuntimeState, Return)
	VgpuInstanceGetType(VgpuInstance) (VgpuTypeId, Return)
	VgpuInstanceGetUUID(VgpuInstance) (string, Return)
	VgpuInstanceGetVmDriverVersion(VgpuInstance) (string, Return)
	VgpuInstanceGetVmID(VgpuInstance) (string, VgpuVmIdType, Return)
	VgpuInstanceSetEncoderCapacity(VgpuInstance, int) Return
	VgpuTypeGetBAR1Info(VgpuTypeId) (VgpuTypeBar1Info, Return)
	VgpuTypeGetCapabilities(VgpuTypeId, VgpuCapability) (bool, Return)
	VgpuTypeGetClass(VgpuTypeId) (string, Return)
	VgpuTypeGetDeviceID(VgpuTypeId) (uint64, uint64, Return)
	VgpuTypeGetFrameRateLimit(VgpuTypeId) (uint32, Return)
	VgpuTypeGetFramebufferSize(VgpuTypeId) (uint64, Return)
	VgpuTypeGetGpuInstanceProfileId(VgpuTypeId) (uint32, Return)
	VgpuTypeGetID(VgpuTypeId) uint32
	VgpuTypeGetLicense(VgpuTypeId) (string, Return)
	VgpuTypeGetMaxInstances(Device, VgpuTypeId) (int, Return)
	VgpuTypeGetMaxInstancesPerGpuInstance(*VgpuTypeMaxInstance) Return
	VgpuTypeGetMaxInstancesPerVm(VgpuTypeId) (int, Return)
	VgpuTypeGetName(VgpuTypeId) (string, Return)
	VgpuTypeGetNumDisplayHeads(VgpuTypeId) (int, Return)
	VgpuTypeGetResolution(VgpuTypeId, int) (uint32, uint32, Return)
}

// Device represents the interface for the nvmlDevice type.
//
//go:generate moq -out mock/device.go -pkg mock . Device:Device
type Device interface {
	ClearAccountingPids() Return
	ClearCpuAffinity() Return
	ClearEccErrorCounts(EccCounterType) Return
	ClearFieldValues([]FieldValue) Return
	CreateGpuInstance(*GpuInstanceProfileInfo) (GpuInstance, Return)
	CreateGpuInstanceWithPlacement(*GpuInstanceProfileInfo, *GpuInstancePlacement) (GpuInstance, Return)
	FreezeNvLinkUtilizationCounter(int, int, EnableState) Return
	GetAPIRestriction(RestrictedAPI) (EnableState, Return)
	GetAccountingBufferSize() (int, Return)
	GetAccountingMode() (EnableState, Return)
	GetAccountingPids() ([]int, Return)
	GetAccountingStats(uint32) (AccountingStats, Return)
	GetAccountingStats_v2(uint32) (AccountingStats_v2, Return)
	GetActiveVgpus() ([]VgpuInstance, Return)
	GetAdaptiveClockInfoStatus() (uint32, Return)
	GetAdaptiveTgpModeInfo_v1() (AdaptiveTgpModeInfo_v1, Return)
	GetAddressingMode() (DeviceAddressingMode, Return)
	GetApplicationsClock(ClockType) (uint32, Return)
	GetArchitecture() (DeviceArchitecture, Return)
	GetAttributes() (DeviceAttributes, Return)
	GetAutoBoostedClocksEnabled() (EnableState, EnableState, Return)
	GetBAR1MemoryInfo() (BAR1Memory, Return)
	GetBBXTimeData_v1() (BBXTimeData_v1, Return)
	GetBankRemapperStatus_v1() (EccBankRemapperStatus_v1, Return)
	GetBoardId() (uint32, Return)
	GetBoardPartNumber() (string, Return)
	GetBrand() (BrandType, Return)
	GetBridgeChipInfo() (BridgeChipHierarchy, Return)
	GetBusType() (BusType, Return)
	GetC2cModeInfoV() C2cModeInfoHandler
	GetCapabilities() (DeviceCapabilities, Return)
	GetClkMonStatus() (ClkMonStatus, Return)
	GetClock(ClockType, ClockId) (uint32, Return)
	GetClockInfo(ClockType) (uint32, Return)
	GetClockOffsets() (ClockOffset, Return)
	GetComputeInstanceId() (int, Return)
	GetComputeMode() (ComputeMode, Return)
	GetComputeRunningProcesses() ([]ProcessInfo, Return)
	GetConfComputeGpuAttestationReport(*ConfComputeGpuAttestationReport) Return
	GetConfComputeGpuCertificate() (ConfComputeGpuCertificate, Return)
	GetConfComputeMemSizeInfo() (ConfComputeMemSizeInfo, Return)
	GetConfComputeProtectedMemoryUsage() (Memory, Return)
	GetCoolerInfo() (CoolerInfo, Return)
	GetCpuAffinity(int) ([]uint, Return)
	GetCpuAffinityWithinScope(int, AffinityScope) ([]uint, Return)
	GetCreatableVgpus() ([]VgpuTypeId, Return)
	GetCudaComputeCapability() (int, int, Return)
	GetCurrPcieLinkGeneration() (int, Return)
	GetCurrPcieLinkWidth() (int, Return)
	GetCurrentClockFreqs() (DeviceCurrentClockFreqs, Return)
	GetCurrentClocksEventReasons() (uint64, Return)
	GetCurrentClocksThrottleReasons() (uint64, Return)
	GetDecoderUtilization() (uint32, uint32, Return)
	GetDefaultApplicationsClock(ClockType) (uint32, Return)
	GetDefaultEccMode() (EnableState, Return)
	GetDetailedEccErrors(MemoryErrorType, EccCounterType) (EccErrorCounts, Return)
	GetDeviceHandleFromMigDeviceHandle() (Device, Return)
	GetDisplayActive() (EnableState, Return)
	GetDisplayMode() (EnableState, Return)
	GetDramEncryptionMode() (DramEncryptionInfo, DramEncryptionInfo, Return)
	GetDriverModel() (DriverModel, DriverModel, Return)
	GetDriverModel_v2() (DriverModel, DriverModel, Return)
	GetDynamicPstatesInfo() (GpuDynamicPstatesInfo, Return)
	GetEccMode() (EnableState, EnableState, Return)
	GetEncoderCapacity(EncoderType) (int, Return)
	GetEncoderSessions() ([]EncoderSessionInfo, Return)
	GetEncoderStats() (int, uint32, uint32, Return)
	GetEncoderUtilization() (uint32, uint32, Return)
	GetEnforcedPowerLimit() (uint32, Return)
	GetFBCSessions() ([]FBCSessionInfo, Return)
	GetFBCStats() (FBCStats, Return)
	GetFanControlPolicy_v2(int) (FanControlPolicy, Return)
	GetFanSpeed() (uint32, Return)
	GetFanSpeedRPM() (FanSpeedInfo, Return)
	GetFanSpeed_v2(int) (uint32, Return)
	GetFieldValues([]FieldValue) Return
	GetGpcClkMinMaxVfOffset() (int, int, Return)
	GetGpcClkVfOffset() (int, Return)
	GetGpuFabricInfo() (GpuFabricInfo, Return)
	GetGpuFabricInfoV() GpuFabricInfoHandler
	GetGpuFabricInfo_v4() (GpuFabricInfo_v4, Return)
	GetGpuFabricInfo_v5() (GpuFabricInfo_v5, Return)
	GetGpuInstanceById(int) (GpuInstance, Return)
	GetGpuInstanceId() (int, Return)
	GetGpuInstancePossiblePlacements(*GpuInstanceProfileInfo) ([]GpuInstancePlacement, Return)
	GetGpuInstanceProfileInfo(int) (GpuInstanceProfileInfo, Return)
	GetGpuInstanceProfileInfoByIdV(int) GpuInstanceProfileInfoByIdHandler
	GetGpuInstanceProfileInfoV(int) GpuInstanceProfileInfoHandler
	GetGpuInstanceRemainingCapacity(*GpuInstanceProfileInfo) (int, Return)
	GetGpuInstances(*GpuInstanceProfileInfo) ([]GpuInstance, Return)
	GetGpuMaxPcieLinkGeneration() (int, Return)
	GetGpuOperationMode() (GpuOperationMode, GpuOperationMode, Return)
	GetGpuUptime_v1() (GpuUptime_v1, Return)
	GetGraphicsRunningProcesses() ([]ProcessInfo, Return)
	GetGridLicensableFeatures() (GridLicensableFeatures, Return)
	GetGspFirmwareMode() (bool, bool, Return)
	GetGspFirmwareVersion() (string, Return)
	GetHostVgpuMode() (HostVgpuMode, Return)
	GetHostname_v1() (string, Return)
	GetIndex() (int, Return)
	GetInforomConfigurationChecksum() (uint32, Return)
	GetInforomImageVersion() (string, Return)
	GetInforomVersion(InforomObject) (string, Return)
	GetIrqNum() (int, Return)
	GetJpgUtilization() (uint32, uint32, Return)
	GetLastBBXFlushTime() (uint64, uint, Return)
	GetMPSComputeRunningProcesses() ([]ProcessInfo, Return)
	GetMarginTemperature() (MarginTemperature, Return)
	GetMaxClockInfo(ClockType) (uint32, Return)
	GetMaxCustomerBoostClock(ClockType) (uint32, Return)
	GetMaxMigDeviceCount() (int, Return)
	GetMaxPcieLinkGeneration() (int, Return)
	GetMaxPcieLinkWidth() (int, Return)
	GetMemClkMinMaxVfOffset() (int, int, Return)
	GetMemClkVfOffset() (int, Return)
	GetMemoryAffinity(int, AffinityScope) ([]uint, Return)
	GetMemoryBusWidth() (uint32, Return)
	GetMemoryErrorCounter(MemoryErrorType, EccCounterType, MemoryLocation) (uint64, Return)
	GetMemoryInfo() (Memory, Return)
	GetMemoryInfo_v2() (Memory_v2, Return)
	GetMemoryLimits_v1(string) (MemoryLimits_v1, Return)
	GetMigDeviceHandleByIndex(int) (Device, Return)
	GetMigMode() (int, int, Return)
	GetMinMaxClockOfPState(ClockType, Pstates) (uint32, uint32, Return)
	GetMinMaxFanSpeed() (int, int, Return)
	GetMinorNumber() (int, Return)
	GetModuleId() (int, Return)
	GetMultiGpuBoard() (int, Return)
	GetName() (string, Return)
	GetNumFans() (int, Return)
	GetNumGpuCores() (int, Return)
	GetNumaNodeId() (int, Return)
	GetNvLinkCapability(int, NvLinkCapability) (uint32, Return)
	GetNvLinkErrorCounter(int, NvLinkErrorCounter) (uint64, Return)
	GetNvLinkInfo() NvLinkInfoHandler
	GetNvLinkInfo_v3() (NvLinkInfo_v3, Return)
	GetNvLinkRemoteDeviceType(int) (IntNvLinkDeviceType, Return)
	GetNvLinkRemotePciInfo(int) (PciInfo, Return)
	GetNvLinkState(int) (EnableState, Return)
	GetNvLinkTelemetrySamples_v1(NvlinkTelemetrySamples_v1) (NvlinkTelemetrySamples_v1, Return)
	GetNvLinkUtilizationControl(int, int) (NvLinkUtilizationControl, Return)
	GetNvLinkUtilizationCounter(int, int) (uint64, uint64, Return)
	GetNvLinkVersion(int) (uint32, Return)
	GetNvlinkBwMode() (NvlinkGetBwMode, Return)
	GetNvlinkNvlePrivateInfo_v1() (NvlinkNvlePrivateInfo_v1, Return)
	GetNvlinkRemapTableInfo_v1() (NvlinkGetRemapTableInfo_v1, Return)
	GetNvlinkSupportedBwModes() (NvlinkSupportedBwModes, Return)
	GetOfaUtilization() (uint32, uint32, Return)
	GetP2PStatus(Device, GpuP2PCapsIndex) (GpuP2PStatus, Return)
	GetPciInfo() (PciInfo, Return)
	GetPciInfoExt() (PciInfoExt, Return)
	GetPcieLinkMaxSpeed() (uint32, Return)
	GetPcieReplayCounter() (int, Return)
	GetPcieSpeed() (int, Return)
	GetPcieThroughput(PcieUtilCounter) (uint32, Return)
	GetPdi() (Pdi, Return)
	GetPerformanceModes() (DevicePerfModes, Return)
	GetPerformanceState() (Pstates, Return)
	GetPersistenceMode() (EnableState, Return)
	GetPgpuMetadataString() (string, Return)
	GetPlatformInfo() (PlatformInfo, Return)
	GetPowerManagementDefaultLimit() (uint32, Return)
	GetPowerManagementLimit() (uint32, Return)
	GetPowerManagementLimitConstraints() (uint32, uint32, Return)
	GetPowerManagementMode() (EnableState, Return)
	GetPowerMizerMode_v1() (DevicePowerMizerModes_v1, Return)
	GetPowerSource() (PowerSource, Return)
	GetPowerState() (Pstates, Return)
	GetPowerUsage() (uint32, Return)
	GetProcessUtilization(uint64) ([]ProcessUtilizationSample, Return)
	GetProcessesUtilizationInfo() (ProcessesUtilizationInfo, Return)
	GetRemappedRows() (int, int, bool, bool, Return)
	GetRemappedRows_v2() (RemappedRowsInfo_v2, Return)
	GetRepairStatus() (RepairStatus, Return)
	GetRetiredPages(PageRetirementCause) ([]uint64, Return)
	GetRetiredPagesPendingStatus() (EnableState, Return)
	GetRetiredPages_v2(PageRetirementCause) ([]uint64, []uint64, Return)
	GetRowRemapperHistogram() (RowRemapperHistogramValues, Return)
	GetRunningProcessDetailList() (ProcessDetailList, Return)
	GetSamples(SamplingType, uint64) (ValueType, []Sample, Return)
	GetSerial() (string, Return)
	GetSramEccErrorStatus() (EccSramErrorStatus, Return)
	GetSramUniqueUncorrectedEccErrorCounts(*EccSramUniqueUncorrectedErrorCounts) Return
	GetSupportedClocksEventReasons() (uint64, Return)
	GetSupportedClocksThrottleReasons() (uint64, Return)
	GetSupportedEventTypes() (uint64, Return)
	GetSupportedGraphicsClocks(int) ([]uint32, Return)
	GetSupportedMemoryClocks() ([]uint32, Return)
	GetSupportedPerformanceStates() ([]Pstates, Return)
	GetSupportedVgpus() ([]VgpuTypeId, Return)
	GetTargetFanSpeed(int) (int, Return)
	GetTemperature(TemperatureSensors) (uint32, Return)
	GetTemperatureThreshold(TemperatureThresholds) (uint32, Return)
	GetTemperatureV() TemperatureHandler
	GetThermalSettings(uint32) (GpuThermalSettings, Return)
	GetTopologyCommonAncestor(Device) (GpuTopologyLevel, Return)
	GetTopologyNearestGpus(GpuTopologyLevel) ([]Device, Return)
	GetTotalEccErrors(MemoryErrorType, EccCounterType) (uint64, Return)
	GetTotalEnergyConsumption() (uint64, Return)
	GetUUID() (string, Return)
	GetUnrepairableMemoryFlag_v1() (UnrepairableMemoryStatus_v1, Return)
	GetUtilizationRates() (Utilization, Return)
	GetVbiosVersion() (string, Return)
	GetVgpuCapabilities(DeviceVgpuCapability) (bool, Return)
	GetVgpuHeterogeneousMode() (VgpuHeterogeneousMode, Return)
	GetVgpuInstancesUtilizationInfo() (VgpuInstancesUtilizationInfo, Return)
	GetVgpuMetadata() (VgpuPgpuMetadata, Return)
	GetVgpuProcessUtilization(uint64) ([]VgpuProcessUtilizationSample, Return)
	GetVgpuProcessesUtilizationInfo() (VgpuProcessesUtilizationInfo, Return)
	GetVgpuSchedulerCapabilities() (VgpuSchedulerCapabilities, Return)
	GetVgpuSchedulerLog() (VgpuSchedulerLog, Return)
	GetVgpuSchedulerLog_v2(VgpuSchedulerLogInfo_v2) (VgpuSchedulerLogInfo_v2, Return)
	GetVgpuSchedulerState() (VgpuSchedulerGetState, Return)
	GetVgpuSchedulerState_v2(VgpuSchedulerStateInfo_v2) (VgpuSchedulerStateInfo_v2, Return)
	GetVgpuTypeCreatablePlacements(VgpuTypeId) (VgpuPlacementList, Return)
	GetVgpuTypeSupportedPlacements(VgpuTypeId) (VgpuPlacementList, Return)
	GetVgpuUtilization(uint64) (ValueType, []VgpuInstanceUtilizationSample, Return)
	GetViolationStatus(PerfPolicyType) (ViolationTime, Return)
	GetVirtualizationMode() (GpuVirtualizationMode, Return)
	GpmMigSampleGet(int, GpmSample) Return
	GpmQueryDeviceSupport() (GpmSupport, Return)
	GpmQueryDeviceSupportV() GpmSupportV
	GpmQueryIfStreamingEnabled() (uint32, Return)
	GpmSampleGet(GpmSample) Return
	GpmSetStreamingEnabled(uint32) Return
	IsMigDeviceHandle() (bool, Return)
	LockNvlinkRemapTable_v1(*NvlinkLockRemapTable_v1) Return
	OnSameBoard(Device) (int, Return)
	PerfMetricsGetSamples_v1() (PerfMetricsSamples_v1, Return)
	PowerSmoothingActivatePresetProfile(*PowerSmoothingProfile) Return
	PowerSmoothingSetState(*PowerSmoothingState) Return
	PowerSmoothingUpdatePresetProfileParam(*PowerSmoothingProfile) Return
	ReadPRMCounters_v1([]PRMCounterId, int) ([]PRMCounter_v1, Return)
	ReadWritePRM_v1(*PRMTLV_v1) Return
	RegisterEvents(uint64, EventSet) Return
	ResetApplicationsClocks() Return
	ResetGpuLockedClocks() Return
	ResetMemoryLockedClocks() Return
	ResetNvLinkErrorCounters(int) Return
	ResetNvLinkUtilizationCounter(int, int) Return
	SetAPIRestriction(RestrictedAPI, EnableState) Return
	SetAccountingMode(EnableState) Return
	SetAdaptiveTgpMode_v1(EnableState) Return
	SetApplicationsClocks(uint32, uint32) Return
	SetAutoBoostedClocksEnabled(EnableState) Return
	SetClockOffsets(ClockOffset) Return
	SetComputeMode(ComputeMode) Return
	SetConfComputeUnprotectedMemSize(uint64) Return
	SetCpuAffinity() Return
	SetDefaultAutoBoostedClocksEnabled(EnableState, uint32) Return
	SetDefaultFanSpeed_v2(int) Return
	SetDramEncryptionMode(*DramEncryptionInfo) Return
	SetDriverModel(DriverModel, uint32) Return
	SetEccMode(EnableState) Return
	SetFanControlPolicy(int, FanControlPolicy) Return
	SetFanSpeed_v2(int, int) Return
	SetGpcClkVfOffset(int) Return
	SetGpuLockedClocks(uint32, uint32) Return
	SetGpuOperationMode(GpuOperationMode) Return
	SetHostname_v1(string) Return
	SetMemClkVfOffset(int) Return
	SetMemoryLimits_v1(string, uint64, uint64) Return
	SetMemoryLockedClocks(uint32, uint32) Return
	SetMigMode(int) (Return, Return)
	SetNvLinkDeviceLowPowerThreshold(*NvLinkPowerThres) Return
	SetNvLinkUtilizationControl(int, int, *NvLinkUtilizationControl, bool) Return
	SetNvlinkBwMode(*NvlinkSetBwMode) Return
	SetNvlinkBwModeAsync_v1(*NvlinkSetBwModeAsync_v1) Return
	SetNvlinkNvleReady_v1(*NvlinkSetNvleReady_v1) Return
	SetPersistenceMode(EnableState) Return
	SetPowerManagementLimit(uint32) Return
	SetPowerManagementLimit_v2(*PowerValue_v2) Return
	SetRusdSettings_v1(RusdSettings_v1) Return
	SetTemperatureThreshold(TemperatureThresholds, int) Return
	SetVgpuCapabilities(DeviceVgpuCapability, EnableState) Return
	SetVgpuHeterogeneousMode(VgpuHeterogeneousMode) Return
	SetVgpuSchedulerState(*VgpuSchedulerSetState) Return
	SetVgpuSchedulerState_v2(*VgpuSchedulerState_v2) Return
	SetVirtualizationMode(GpuVirtualizationMode) Return
	SetupNvlinkNvleEncryptionKey_v1(*NvlinkSetupNvleEncryptionKey_v1) Return
	ValidateInforom() Return
	VgpuForceGspUnload() Return
	VgpuTypeGetMaxInstances(VgpuTypeId) (int, Return)
	WorkloadPowerProfileClearRequestedProfiles(*WorkloadPowerProfileRequestedProfiles) Return
	WorkloadPowerProfileGetCurrentProfiles() (WorkloadPowerProfileCurrentProfiles, Return)
	WorkloadPowerProfileGetProfilesInfo() (WorkloadPowerProfileProfilesInfo, Return)
	WorkloadPowerProfileSetRequestedProfiles(*WorkloadPowerProfileRequestedProfiles) Return
	WorkloadPowerProfileUpdateProfiles_v1(PowerProfileOperation, []PowerProfileType) Return
}

// GpuInstance represents the interface for the nvmlGpuInstance type.
//
//go:generate moq -out mock/gpuinstance.go -pkg mock . GpuInstance:GpuInstance
type GpuInstance interface {
	CreateComputeInstance(*ComputeInstanceProfileInfo) (ComputeInstance, Return)
	CreateComputeInstanceWithPlacement(*ComputeInstanceProfileInfo, *ComputeInstancePlacement) (ComputeInstance, Return)
	Destroy() Return
	GetActiveVgpus() (ActiveVgpuInstanceInfo, Return)
	GetComputeInstanceById(int) (ComputeInstance, Return)
	GetComputeInstancePossiblePlacements(*ComputeInstanceProfileInfo) ([]ComputeInstancePlacement, Return)
	GetComputeInstanceProfileInfo(int, int) (ComputeInstanceProfileInfo, Return)
	GetComputeInstanceProfileInfoV(int, int) ComputeInstanceProfileInfoHandler
	GetComputeInstanceRemainingCapacity(*ComputeInstanceProfileInfo) (int, Return)
	GetComputeInstances(*ComputeInstanceProfileInfo) ([]ComputeInstance, Return)
	GetCreatableVgpus() (VgpuTypeIdInfo, Return)
	GetInfo() (GpuInstanceInfo, Return)
	GetVgpuHeterogeneousMode() (VgpuHeterogeneousMode, Return)
	GetVgpuSchedulerLog() (VgpuSchedulerLogInfo, Return)
	GetVgpuSchedulerLog_v2(VgpuSchedulerLogInfo_v2) (VgpuSchedulerLogInfo_v2, Return)
	GetVgpuSchedulerState() (VgpuSchedulerStateInfo, Return)
	GetVgpuSchedulerState_v2(VgpuSchedulerStateInfo_v2) (VgpuSchedulerStateInfo_v2, Return)
	GetVgpuTypeCreatablePlacements() (VgpuCreatablePlacementInfo, Return)
	SetVgpuHeterogeneousMode(*VgpuHeterogeneousMode) Return
	SetVgpuSchedulerState(*VgpuSchedulerState) Return
	SetVgpuSchedulerState_v2(*VgpuSchedulerState_v2) Return
}

// ComputeInstance represents the interface for the nvmlComputeInstance type.
//
//go:generate moq -out mock/computeinstance.go -pkg mock . ComputeInstance:ComputeInstance
type ComputeInstance interface {
	Destroy() Return
	GetInfo() (ComputeInstanceInfo, Return)
}

// EventSet represents the interface for the nvmlEventSet type.
//
//go:generate moq -out mock/eventset.go -pkg mock . EventSet:EventSet
type EventSet interface {
	Free() Return
	GetContextCount_v1() (GetContextCount_v1, Return)
	GetContextData_v1(GetContextData_v1) (GetContextData_v1, Return)
	GetContextInfo_v1(uint32) (GetContextInfo_v1, Return)
	GetGpuOperationalEventContextLegacyXid_v1(uint32) (uint32, Return)
	RegisterGpuOperationalEvents_v1(*GpuOperationalEventConfig_v1) Return
	Wait(uint32) (EventData, Return)
	Wait_v3(uint32) (EventSetWaitData_v3, Return)
}

// GpmSample represents the interface for the nvmlGpmSample type.
//
//go:generate moq -out mock/gpmsample.go -pkg mock . GpmSample:GpmSample
type GpmSample interface {
	Free() Return
	Get(Device) Return
	MigGet(Device, int) Return
}

// Unit represents the interface for the nvmlUnit type.
//
//go:generate moq -out mock/unit.go -pkg mock . Unit:Unit
type Unit interface {
	GetDevices() ([]Device, Return)
	GetFanSpeedInfo() (UnitFanSpeeds, Return)
	GetLedState() (LedState, Return)
	GetPsuInfo() (PSUInfo, Return)
	GetTemperature(int) (uint32, Return)
	GetUnitInfo() (UnitInfo, Return)
	SetLedState(LedColor) Return
}

// VgpuInstance represents the interface for the nvmlVgpuInstance type.
//
//go:generate moq -out mock/vgpuinstance.go -pkg mock . VgpuInstance:VgpuInstance
type VgpuInstance interface {
	ClearAccountingPids() Return
	GetAccountingMode() (EnableState, Return)
	GetAccountingPids() ([]int, Return)
	GetAccountingStats(int) (AccountingStats, Return)
	GetEccMode() (EnableState, Return)
	GetEncoderCapacity() (int, Return)
	GetEncoderSessions() (int, EncoderSessionInfo, Return)
	GetEncoderStats() (int, uint32, uint32, Return)
	GetFBCSessions() (int, FBCSessionInfo, Return)
	GetFBCStats() (FBCStats, Return)
	GetFbUsage() (uint64, Return)
	GetFrameRateLimit() (uint32, Return)
	GetGpuInstanceId() (int, Return)
	GetGpuPciId() (string, Return)
	GetLicenseInfo() (VgpuLicenseInfo, Return)
	GetLicenseStatus() (int, Return)
	GetMdevUUID() (string, Return)
	GetMetadata() (VgpuMetadata, Return)
	GetRuntimeStateSize() (VgpuRuntimeState, Return)
	GetType() (VgpuTypeId, Return)
	GetUUID() (string, Return)
	GetVmDriverVersion() (string, Return)
	GetVmID() (string, VgpuVmIdType, Return)
	SetEncoderCapacity(int) Return
}

// VgpuTypeId represents the interface for the nvmlVgpuTypeId type.
//
//go:generate moq -out mock/vgputypeid.go -pkg mock . VgpuTypeId:VgpuTypeId
type VgpuTypeId interface {
	GetBAR1Info() (VgpuTypeBar1Info, Return)
	GetCapabilities(VgpuCapability) (bool, Return)
	GetClass() (string, Return)
	GetCreatablePlacements(Device) (VgpuPlacementList, Return)
	GetDeviceID() (uint64, uint64, Return)
	GetFrameRateLimit() (uint32, Return)
	GetFramebufferSize() (uint64, Return)
	GetGpuInstanceProfileId() (uint32, Return)
	GetID() uint32
	GetLicense() (string, Return)
	GetMaxInstances(Device) (int, Return)
	GetMaxInstancesPerVm() (int, Return)
	GetName() (string, Return)
	GetNumDisplayHeads() (int, Return)
	GetResolution(int) (uint32, uint32, Return)
	GetSupportedPlacements(Device) (VgpuPlacementList, Return)
}

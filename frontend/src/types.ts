export interface GpuTelemetry {
  isAvailable: boolean;
  name: string;
  coreUtilization: number;
  memoryUtilization: number;
  vramTotalMb: number;
  vramUsedMb: number;
  temperatureC: number;
  fanSpeedPercent: number;
  powerWatts: number;
}

export interface TelemetrySnapshot {
  cpuPercent: number;
  cpuCores: number;
  cpuModel: string;
  ramPercent: number;
  ramUsedGb: number;
  ramTotalGb: number;
  netInKb: number;
  netOutKb: number;
  diskReadMb: number;
  diskWriteMb: number;
  gpu: GpuTelemetry;
}

export interface ProcessItem {
  pid: number;
  name: string;
  description: string;
  memoryMb: number;
  cpuPercent: number;
  category: 'safe' | 'background' | 'protected';
  categoryLabel: string;
}

export interface DriveItem {
  letter: string;
  name: string;
  totalGb: number;
  freeGb: number;
  usedGb: number;
  percentUsed: number;
}

export interface StorageCategoryItem {
  id: string;
  name: string;
  description: string;
  sizeMb: number;
  cleanable: boolean;
  iconType: string;
}

export interface StorageScanResult {
  totalCleanableMb: number;
  categories: StorageCategoryItem[];
}

export interface GameDuplicateItem {
  id: string;
  gameName: string;
  category: string;
  path: string;
  sizeMb: number;
  description: string;
}

export interface GameHunterScanResult {
  totalDuplicateMb: number;
  items: GameDuplicateItem[];
  disabledReason?: string;
}

export interface AudioLatencyStatus {
  error?: string;
  isOptimized: boolean;
  bufferLatencyMs: number | null;
  mmcssPriority: string;
  exclusiveMode: boolean | null;
  systemResponsive: number | null;
}

export interface FpsTweakStatus {
  error?: string;
  ultimatePowerPlanActive: boolean | null;
  gameDvrDisabled: boolean | null;
  cpuCoreParkingDisabled: boolean | null;
  highPriorityQueueActive: boolean | null;
  gpuSchedulingUnlocked: boolean | null;
}

export interface SilentModeStatus {
  error?: string;
  isSilentModeActive: boolean;
  estimatedFanDb: string | null;
  cpuTempReductionC: number | null;
  profileName: string;
}

export interface GameBoostResult {
  restorePending: boolean;
  error?: string;
  active: boolean;
  freedRamMb: number;
  timerActive: boolean;
  powerPlan: string;
}

export interface AutoBoostStatus {
  error?: string;
  autoBoostEnabled: boolean;
  activeGameName: string;
  activeGamePid: number;
  isBoosting: boolean;
}

export interface UpdateInfo {
  hasUpdate: boolean;
  currentVersion: string;
  latestVersion: string;
  releaseName: string;
  releaseNotes: string;
  downloadUrl: string;
  publishedAt: string;
}

export interface BenchmarkSummary {
  isRunning: boolean;
  durationSeconds: number;
  avgCpuPercent: number;
  maxCpuPercent: number;
  avgRamPercent: number;
  maxRamPercent: number;
  maxGpuTemp: number;
  avgGpuLoad: number;
  stabilityScore: number | null;
  verdict: string;
  samplesCount: number;
}

export interface MonitorInfo {
  index: number;
  name: string;
  isPrimary: boolean;
  width: number;
  height: number;
}

export interface MultiMonitorSettings {
  dimSecondaryMonitors: boolean;
  autoDimOnGameLaunch: boolean;
}

export interface StartupItem {
  name: string;
  command: string;
  location: string;
  enabled: boolean;
  impact: 'High' | 'Medium' | 'Low';
  description: string;
}

export interface AlertItem {
  id: string;
  type: string;
  severity: string;
  title: string;
  description: string;
  actionLabel: string;
  targetPid?: number;
  timestamp: string;
}

export type ThemeAccent = 'lime' | 'cyan' | 'blurple' | 'amber' | 'rose' | 'emerald';

declare global {
  interface Window {
    go?: {
      main?: {
        App?: {
          GetTelemetry?: () => Promise<TelemetrySnapshot>;
          GetProcesses?: () => Promise<ProcessItem[]>;
          GetDrives?: () => Promise<DriveItem[]>;
          ScanCleanableStorage?: () => Promise<StorageScanResult>;
          CleanStorageCategory?: (categoryID: string) => Promise<number>;
          ScanGameDuplicates?: () => Promise<GameHunterScanResult>;
          PurgeGameDuplicates?: (itemID: string) => Promise<number>;
          GetAudioLatencyStatus?: () => Promise<AudioLatencyStatus>;
          OptimizeAudioLatency?: () => Promise<AudioLatencyStatus>;
          ApplyUltimateFpsBoost?: () => Promise<FpsTweakStatus>;
          GetFpsOptimizationStatus?: () => Promise<FpsTweakStatus>;
          ToggleScreenShareSilentMode?: (enable: boolean) => Promise<SilentModeStatus>;
          GetSilentModeStatus?: () => Promise<SilentModeStatus>;
          KillProcess?: (pid: number) => Promise<boolean>;
          CleanTempFiles?: () => Promise<number>;
          FlushDNS?: () => Promise<boolean>;
          SetPowerPlan?: (plan: string) => Promise<boolean>;
          GetActivePowerPlan?: () => Promise<string>;
          ToggleHighPrecisionTimer?: (enable: boolean) => Promise<boolean>;
          IsTimerActive?: () => Promise<boolean>;
          OptimizeInputLatency?: () => Promise<boolean>;
          ToggleGameBoost?: (enable: boolean) => Promise<GameBoostResult>;
          GetGameBoostStatus?: () => Promise<GameBoostResult>;
          IsGameBoostActive?: () => Promise<boolean>;
          PurgeStandbyRAM?: () => Promise<number>;
          GetAutoBoostStatus?: () => Promise<AutoBoostStatus>;
          SetAutoBoostEnabled?: (enable: boolean) => Promise<boolean>;
          StartBenchmark?: () => Promise<BenchmarkSummary>;
          StopBenchmark?: () => Promise<BenchmarkSummary>;
          GetBenchmarkStatus?: () => Promise<BenchmarkSummary>;
          GetMonitors?: () => Promise<MonitorInfo[]>;
          GetMultiMonitorSettings?: () => Promise<MultiMonitorSettings>;
          SetMultiMonitorSettings?: (settings: MultiMonitorSettings) => Promise<MultiMonitorSettings>;
          GetStartupItems?: () => Promise<StartupItem[]>;
          ToggleStartupItem?: (name: string, location: string, enable: boolean) => Promise<boolean>;
          GetAutoStartEnabled?: () => Promise<boolean>;
          SetAutoStartEnabled?: (enable: boolean) => Promise<boolean>;
          GetActiveAlerts?: () => Promise<AlertItem[]>;
          DismissAlert?: (id: string) => Promise<void>;
          ResolveAlert?: (id: string, alertType: string, targetPid: number) => Promise<boolean>;
          CheckForUpdates?: () => Promise<UpdateInfo>;
          OpenUrlInBrowser?: (url: string) => Promise<boolean>;
          SetAlwaysOnTop?: (onTop: boolean) => Promise<void>;
          SetHudMode?: (isHud: boolean) => Promise<void>;
          SetMiniMode?: (isMini: boolean) => Promise<void>;
          HideWindow?: () => Promise<void>;
          ShowWindow?: () => Promise<void>;
        };
      };
    };
    runtime?: {
      EventsOn?: (eventName: string, callback: (...args: any[]) => void) => void;
      EventsOff?: (eventName: string, callback: (...args: any[]) => void) => void;
      WindowMinimise?: () => void;
      WindowToggleMaximise?: () => void;
      WindowSetSize?: (width: number, height: number) => void;
      WindowSetAlwaysOnTop?: (onTop: boolean) => void;
      WindowHide?: () => void;
      Quit?: () => void;
    };
  }
}

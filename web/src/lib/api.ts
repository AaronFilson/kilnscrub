import type {
  ControlConfig,
  ControlStatus,
  ControlStatusResponse,
  DesignInput,
  InformativeCaseSpec,
  ScrubberDesign,
  StudioEvaluation,
  StudioPreset,
  StudioProject,
} from "@/types/kilnscrub";

export function kToF(k: number): number {
  return (k - 273.15) * (9 / 5) + 32;
}

export function mToIn(m: number): number {
  return m / 0.0254;
}

export function mToFt(m: number): number {
  return m / 0.3048;
}

export function fmt(v: number | undefined | null, digits = 1): string {
  if (typeof v !== "number" || !Number.isFinite(v)) return "—";
  return v.toFixed(digits);
}

export function fmtUSD(v: number | undefined | null): string {
  if (typeof v !== "number" || !Number.isFinite(v)) return "—";
  return `$${v.toLocaleString("en-US", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;
}

export const CONE_OPTIONS = [
  { cone: "Cone 06", tempF: 1830 },
  { cone: "Cone 6", tempF: 2232 },
  { cone: "Cone 8", tempF: 2305 },
  { cone: "Cone 10", tempF: 2381 },
  { cone: "Cone 11", tempF: 2400 },
] as const;

export function inferConeFromTemp(tempF: number): string {
  let best: string = "Cone 11";
  let bestDiff = Infinity;
  for (const c of CONE_OPTIONS) {
    const d = Math.abs(tempF - c.tempF);
    if (d < bestDiff) {
      bestDiff = d;
      best = c.cone;
    }
  }
  return best;
}

export { reconcileProject } from "./reconcile.mjs";

async function parseErrorMessage(res: Response): Promise<string> {
  try {
    const data = (await res.json()) as { error?: string };
    if (data && data.error) return data.error;
  } catch {
    // ignore non-JSON body
  }
  return `HTTP ${res.status} ${res.statusText}`;
}

export async function fetchPresetsBundle(): Promise<{
  presets: StudioPreset[];
  informativeCases: InformativeCaseSpec[];
}> {
  const res = await fetch("/api/studio/presets", { cache: "no-store" });
  if (!res.ok) throw new Error(await parseErrorMessage(res));
  const data = (await res.json()) as {
    presets?: StudioPreset[];
    informative_cases?: InformativeCaseSpec[];
  };
  return {
    presets: data.presets || [],
    informativeCases: data.informative_cases || [],
  };
}

export async function fetchPresets(): Promise<StudioPreset[]> {
  const bundle = await fetchPresetsBundle();
  return bundle.presets;
}

export async function fetchDefaults(): Promise<DesignInput> {
  const res = await fetch("/api/defaults", { cache: "no-store" });
  if (!res.ok) throw new Error(await parseErrorMessage(res));
  return (await res.json()) as DesignInput;
}

export async function evaluateStudioProject(
  project: StudioProject,
  signal?: AbortSignal
): Promise<StudioEvaluation> {
  const res = await fetch("/api/studio/evaluate", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(project),
    signal,
  });
  if (!res.ok) throw new Error(await parseErrorMessage(res));
  return (await res.json()) as StudioEvaluation;
}

export async function sizeScrubber(
  input: DesignInput,
  signal?: AbortSignal
): Promise<ScrubberDesign> {
  const res = await fetch("/api/size", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
    signal,
  });
  if (!res.ok) throw new Error(await parseErrorMessage(res));
  return (await res.json()) as ScrubberDesign;
}

export async function downloadExportArtifact(
  format: "stl" | "dxf" | "bom_csv" | "bom_md",
  input: DesignInput
): Promise<string> {
  const res = await fetch(`/api/export?format=${encodeURIComponent(format)}`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  });
  if (!res.ok) throw new Error(await parseErrorMessage(res));
  const blob = await res.blob();
  const fallbackNames: Record<typeof format, string> = {
    stl: "scrubber.stl",
    dxf: "scrubber.dxf",
    bom_csv: "bom.csv",
    bom_md: "bom.md",
  };
  const filename =
    parseFilenameFromDisposition(res.headers.get("Content-Disposition")) ||
    fallbackNames[format];
  triggerBlobDownload(blob, filename);
  return filename;
}

export async function downloadBuildPacket(
  project: StudioProject
): Promise<string> {
  const res = await fetch("/api/studio/packet", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(project),
  });
  if (!res.ok) throw new Error(await parseErrorMessage(res));
  const blob = await res.blob();
  const filename =
    parseFilenameFromDisposition(res.headers.get("Content-Disposition")) ||
    `kilnscrub-${project.preset_id || "studio"}-packet.zip`;
  triggerBlobDownload(blob, filename);
  return filename;
}

export async function fetchControlStatus(): Promise<ControlStatusResponse> {
  const res = await fetch("/api/control/status", { cache: "no-store" });
  if (!res.ok) return { enabled: false };
  return (await res.json()) as ControlStatusResponse;
}

export async function postControlReset(): Promise<ControlStatus> {
  const res = await fetch("/api/control/reset", { method: "POST" });
  if (!res.ok) throw new Error(await parseErrorMessage(res));
  return (await res.json()) as ControlStatus;
}

export async function postControlSetpoint(payload: {
  target_draft_in_wc?: number;
  quench_setpoint_f?: number;
}): Promise<ControlConfig> {
  const res = await fetch("/api/control/setpoint", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  if (!res.ok) throw new Error(await parseErrorMessage(res));
  return (await res.json()) as ControlConfig;
}

export async function postControlStokeHold(enabled: boolean): Promise<ControlStatus> {
  const res = await fetch("/api/control/stoke-hold", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ enabled }),
  });
  if (!res.ok) throw new Error(await parseErrorMessage(res));
  return (await res.json()) as ControlStatus;
}

export async function postControlFault(
  action: string,
  value?: number
): Promise<ControlStatus> {
  const res = await fetch("/api/control/fault", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ action, value }),
  });
  if (!res.ok) throw new Error(await parseErrorMessage(res));
  return (await res.json()) as ControlStatus;
}

function parseFilenameFromDisposition(cd: string | null): string | null {
  if (!cd) return null;
  const match = /filename="?([^";]+)"?/i.exec(cd);
  return match ? match[1] : null;
}

export function triggerBlobDownload(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

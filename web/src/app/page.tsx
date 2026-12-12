"use client";

import React, { useCallback, useEffect, useRef, useState } from "react";
import type {
  InformativeCaseSpec,
  StudioEvaluation,
  StudioPreset,
  StudioProject,
} from "@/types/kilnscrub";
import {
  downloadBuildPacket,
  downloadExportArtifact,
  evaluateStudioProject,
  fetchPresetsBundle,
  reconcileProject,
  triggerBlobDownload,
} from "@/lib/api";
import { Topbar, type ActiveTab } from "@/components/Topbar";
import { StudioSidebar } from "@/components/StudioSidebar";
import { DesignTab } from "@/components/DesignTab";
import { GuideTab } from "@/components/GuideTab";
import { ControlTab } from "@/components/ControlTab";
import { ShopPlansTab } from "@/components/ShopPlansTab";

export default function KilnScrubDashboard() {
  const [activeTab, setActiveTab] = useState<ActiveTab>("design");
  const [units, setUnits] = useState<"in" | "mm">("in");
  const [presets, setPresets] = useState<StudioPreset[]>([]);
  const [informativeCases, setInformativeCases] = useState<InformativeCaseSpec[]>([]);
  const [project, setProject] = useState<StudioProject | null>(null);
  const [evaluation, setEvaluation] = useState<StudioEvaluation | null>(null);
  const [evalError, setEvalError] = useState<string>("");
  const [busy, setBusy] = useState(false);
  const [toast, setToast] = useState<string>("");
  const [controlDot, setControlDot] = useState<"off" | "ok" | "warn" | "tripped">("off");

  const abortRef = useRef<AbortController | null>(null);
  const toastTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const showToast = useCallback((msg: string) => {
    setToast(msg);
    if (toastTimerRef.current) clearTimeout(toastTimerRef.current);
    toastTimerRef.current = setTimeout(() => setToast(""), 3200);
  }, []);

  // Load curated presets and initialize with reference wood_salt_24 preset
  useEffect(() => {
    let cancelled = false;
    fetchPresetsBundle()
      .then(({ presets: list, informativeCases: cases }) => {
        if (cancelled || list.length === 0) return;
        setPresets(list);
        setInformativeCases(cases);
        const ref = list.find((p) => p.id === "wood_salt_24") || list[0];
        setProject(reconcileProject(ref.project));
      })
      .catch((err) => {
        if (!cancelled) {
          setEvalError(
            `Failed to connect to kilnscrub backend API: ${
              err instanceof Error ? err.message : String(err)
            }`
          );
        }
      });
    return () => {
      cancelled = true;
    };
  }, []);

  // Debounced StudioEvaluation request whenever project changes
  useEffect(() => {
    if (!project) return;
    const timer = setTimeout(() => {
      abortRef.current?.abort();
      const ac = new AbortController();
      abortRef.current = ac;
      evaluateStudioProject(project, ac.signal)
        .then((res) => {
          setEvaluation(res);
          setEvalError("");
        })
        .catch((err) => {
          if (err instanceof DOMException && err.name === "AbortError") return;
          setEvalError(err instanceof Error ? err.message : String(err));
        });
    }, 90);
    return () => clearTimeout(timer);
  }, [project]);

  const handleSelectPreset = (preset: StudioPreset) => {
    setProject(reconcileProject(preset.project));
    showToast(`Loaded preset: ${preset.name}`);
  };

  const handleSaveJSON = () => {
    if (!project) return;
    const blob = new Blob([JSON.stringify(project, null, 2) + "\n"], {
      type: "application/json",
    });
    triggerBlobDownload(blob, `${project.preset_id || "studio"}-project.json`);
    showToast("Saved project.json");
  };

  const handleLoadJSON = async (file: File) => {
    try {
      const text = await file.text();
      const parsed = JSON.parse(text) as StudioProject;
      if (!parsed || typeof parsed !== "object" || !parsed.input) {
        throw new Error("Invalid project.json structure");
      }
      setProject(reconcileProject(parsed));
      showToast(`Loaded ${file.name}`);
    } catch (err) {
      showToast(
        `Could not load project JSON: ${err instanceof Error ? err.message : String(err)}`
      );
    }
  };

  const handleExport = async (format: "stl" | "dxf" | "bom_csv" | "bom_md") => {
    if (!project) return;
    setBusy(true);
    try {
      if (format === "bom_csv" && evaluation?.cots?.bom?.items?.length) {
        const bom = evaluation.cots.bom;
        const csvEsc = (val: unknown) => {
          const s = String(val ?? "");
          return /[",\r\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s;
        };
        const rows: string[] = [
          "Category,Name,Material,Quantity,Unit,Spec,UnitCostUSD,TotalCostUSD,WeightKg",
          ...bom.items.map((it) =>
            [
              csvEsc(it.category),
              csvEsc(it.name),
              csvEsc(it.material),
              it.quantity,
              csvEsc(it.unit),
              csvEsc(it.spec),
              it.unit_cost_usd.toFixed(2),
              it.total_cost_usd.toFixed(2),
              it.weight_kg.toFixed(2),
            ].join(",")
          ),
          [
            "TOTAL",
            csvEsc(bom.title || "Tailored COTS BOM"),
            "",
            "",
            "",
            "",
            "",
            bom.total_cost_usd.toFixed(2),
            bom.total_weight_kg.toFixed(2),
          ].join(","),
        ];
        const fname = `${project.preset_id || "studio"}-bom.csv`;
        triggerBlobDownload(new Blob([rows.join("\r\n") + "\r\n"], { type: "text/csv;charset=utf-8" }), fname);
        showToast(`Downloaded ${fname}`);
        return;
      }
      const fname = await downloadExportArtifact(
        format,
        evaluation?.design.input || project.input
      );
      showToast(`Downloaded ${fname}`);
    } catch (err) {
      showToast(`Export failed: ${err instanceof Error ? err.message : String(err)}`);
    } finally {
      setBusy(false);
    }
  };

  const handleDownloadPacket = async () => {
    if (!project) return;
    setBusy(true);
    try {
      const fname = await downloadBuildPacket(project);
      showToast(`Downloaded tailored Build Packet: ${fname}`);
    } catch (err) {
      showToast(`Packet failed: ${err instanceof Error ? err.message : String(err)}`);
    } finally {
      setBusy(false);
    }
  };

  const applyBudgetCombo = () => {
    if (!project) return;
    setProject(
      reconcileProject({
        ...project,
        informative_case: "",
        build_path: "cots_no_weld",
        zero_electricity: false,
        stage_alignment: "inline_id_blower",
        packed_bed_layout: "parallel_manifold",
        parallel_pipe_size_in: 4,
        venturi_layout: "single_throat",
        packing_media_option: "diy_ceramic_rings",
        blower_drive_option: "industrial_radial_vfd",
        compact_footprint: true,
        shared_baffled_sump: true,
        control_tier: "electromechanical_only",
      })
    );
    showToast("Applied Budget Studio Combo (4\" Uniseal + DIY Rings + Radial VFD + U-Turn)");
  };

  const applyDeluxe = () => {
    if (!project) return;
    setProject(
      reconcileProject({
        ...project,
        informative_case: "",
        build_path: "custom_fab_deluxe",
        zero_electricity: false,
        stage_alignment: "inline_id_blower",
        packed_bed_layout: "single_column",
        venturi_layout: "single_throat",
        packing_media_option: "pp_pall_rings",
        blower_drive_option: "industrial_radial_vfd",
        compact_footprint: false,
        shared_baffled_sump: true,
        control_tier: "rpi_modbus",
        include_silencer: true,
      })
    );
    showToast("Applied Custom Fab Deluxe (TIG / FRP / ANSI 150 / Skid / -22 dBA)");
  };

  const applyOffGrid = () => {
    if (!project) return;
    setProject(
      reconcileProject({
        ...project,
        informative_case: "",
        build_path: "local_ceramic_masonry",
        zero_electricity: true,
        local_region: "nairobi",
        local_alkali: "soda_ash",
        local_draft_mode: "natural_chimney",
        local_boiler_source: "dedicated_hearth",
        local_pump_mode: "manual_treadle",
        packing_media_option: "diy_ceramic_rings",
        control_tier: "electromechanical_only",
        include_silencer: false,
        include_plume_diluter: false,
        available_voltage: 0,
        input: {
          ...project.input,
          ambient_pressure_pa: 101325,
          ambient_temp_k: 293.15,
        },
      })
    );
    showToast("Applied Off-Grid Local Ceramic Mode (0 W · Nairobi)");
  };

  const applyOffGridSteam = () => {
    if (!project) return;
    setProject(
      reconcileProject({
        ...project,
        informative_case: "",
        build_path: "local_ceramic_masonry",
        zero_electricity: true,
        local_region: "nairobi",
        local_alkali: "soda_ash",
        local_draft_mode: "steam_ejector_hp",
        local_boiler_source: "dedicated_hearth",
        local_pump_mode: "manual_treadle",
        packing_media_option: "diy_ceramic_rings",
        control_tier: "electromechanical_only",
        include_silencer: false,
        include_plume_diluter: false,
        available_voltage: 0,
        input: {
          ...project.input,
          ambient_pressure_pa: 101325,
          ambient_temp_k: 293.15,
        },
      })
    );
    showToast("Applied Off-Grid 60 psig Certified Steam-Jet Mode (0 W)");
  };

  return (
    <div className="app-shell">
      <Topbar
        activeTab={activeTab}
        onSelectTab={setActiveTab}
        units={units}
        onToggleUnits={() => setUnits((u) => (u === "in" ? "mm" : "in"))}
        controlDotState={controlDot}
        busy={busy}
        isLocalCeramic={project?.build_path === "local_ceramic_masonry"}
        onExport={handleExport}
        onDownloadPacket={handleDownloadPacket}
        onSaveJSON={handleSaveJSON}
        onLoadJSON={handleLoadJSON}
      />

      {evalError && (
        <div
          style={{
            margin: "10px 16px 0",
            padding: "9px 12px",
            borderRadius: 8,
            background: "rgba(239, 68, 68, 0.16)",
            border: "1px solid rgba(239, 68, 68, 0.55)",
            color: "#fca5a5",
            fontSize: 12.5,
          }}
        >
          Validation / API Notice: {evalError}
        </div>
      )}

      {activeTab === "design" && (
        <main className="workspace-design">
          {project && (
            <StudioSidebar
              presets={presets}
              informativeCases={informativeCases}
              project={project}
              onChange={setProject}
              onSelectPreset={handleSelectPreset}
              onApplyBudgetCombo={applyBudgetCombo}
              onApplyDeluxe={applyDeluxe}
              onApplyOffGrid={applyOffGrid}
              onApplyOffGridSteam={applyOffGridSteam}
            />
          )}
          {evaluation ? (
            <DesignTab
              evaluation={evaluation}
              units={units}
              active={activeTab === "design"}
            />
          ) : (
            <div className="main-stage">
              <div className="card">Loading kilnscrub studio solver...</div>
            </div>
          )}
        </main>
      )}

      {activeTab === "guide" && evaluation && (
        <GuideTab
          evaluation={evaluation}
          busy={busy}
          onDownloadPacket={handleDownloadPacket}
          onSaveJSON={handleSaveJSON}
        />
      )}

      <ControlTab
        active={activeTab === "control"}
        isLocalCeramic={project?.build_path === "local_ceramic_masonry"}
        zeroElectricity={!!project?.zero_electricity}
        onStatusDotChange={setControlDot}
        onToast={showToast}
      />

      {activeTab === "plans" && evaluation && (
        <ShopPlansTab evaluation={evaluation} units={units} />
      )}

      {toast && (
        <div className="toast" role="status" aria-live="polite">
          {toast}
        </div>
      )}
    </div>
  );
}

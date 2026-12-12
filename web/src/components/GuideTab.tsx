"use client";

import React, { useEffect, useState } from "react";
import type { StudioEvaluation } from "@/types/kilnscrub";
import { fmt, fmtUSD } from "@/lib/api";

interface GuideTabProps {
  evaluation: StudioEvaluation;
  busy: boolean;
  onDownloadPacket: () => void;
  onSaveJSON: () => void;
}

function renderInlineMarkdown(text: string): React.ReactNode {
  if (!text) return text;
  const parts = text.split(/(`[^`]+`|\*\*[^*]+\*\*)/g);
  if (parts.length === 1) return text;
  return parts.map((part, i) => {
    if (part.length >= 2 && part.startsWith("`") && part.endsWith("`")) {
      return (
        <code key={i} style={{ fontSize: "0.92em" }}>
          {part.slice(1, -1)}
        </code>
      );
    }
    if (part.length >= 4 && part.startsWith("**") && part.endsWith("**")) {
      return <strong key={i}>{part.slice(2, -2)}</strong>;
    }
    return <React.Fragment key={i}>{part}</React.Fragment>;
  });
}

function splitTableRow(rawLine: string): string[] {
  let s = rawLine.trim();
  if (s.startsWith("|")) s = s.slice(1);
  if (s.endsWith("|") && !s.endsWith("\\|")) s = s.slice(0, -1);
  const cells: string[] = [];
  let cur = "";
  for (let i = 0; i < s.length; i++) {
    if (s[i] === "\\" && i + 1 < s.length && s[i + 1] === "|") {
      cur += "|";
      i++;
    } else if (s[i] === "|") {
      cells.push(cur.trim());
      cur = "";
    } else {
      cur += s[i];
    }
  }
  cells.push(cur.trim());
  return cells;
}

function isTableSeparator(cells: string[]): boolean {
  return cells.length > 0 && cells.every((c) => /^:?-{2,}:?$/.test(c.trim()));
}

function parseColAlign(sepCell: string): "left" | "center" | "right" {
  const c = sepCell.trim();
  if (c.startsWith(":") && c.endsWith(":")) return "center";
  if (c.endsWith(":")) return "right";
  return "left";
}

function isPipeTableLine(line: string): boolean {
  const t = line.trim();
  return t.startsWith("|") && t.indexOf("|", 1) > 0;
}

function InteractiveMarkdown({
  markdown,
  storageKey,
}: {
  markdown: string;
  storageKey: string;
}) {
  const [checkedMap, setCheckedMap] = useState<Record<string, boolean>>({});

  useEffect(() => {
    try {
      const raw = localStorage.getItem(storageKey);
      if (raw) setCheckedMap(JSON.parse(raw) as Record<string, boolean>);
    } catch {
      // ignore storage errors
    }
  }, [storageKey]);

  const toggle = (key: string) => {
    setCheckedMap((prev) => {
      const next = { ...prev, [key]: !prev[key] };
      try {
        localStorage.setItem(storageKey, JSON.stringify(next));
      } catch {
        // ignore storage errors
      }
      return next;
    });
  };

  const lines = (markdown || "").split("\n");
  const elements: React.ReactNode[] = [];
  let idx = 0;

  while (idx < lines.length) {
    const line = lines[idx].trimEnd();

    // Parse consecutive GFM pipe-table rows into a responsive HTML data-table
    if (isPipeTableLine(line)) {
      const startIdx = idx;
      const tableLines: string[] = [];
      while (idx < lines.length && isPipeTableLine(lines[idx])) {
        tableLines.push(lines[idx].trimEnd());
        idx++;
      }
      if (tableLines.length >= 2) {
        const parsedRows = tableLines.map(splitTableRow);
        const headerCells = parsedRows[0];
        const hasSep = isTableSeparator(parsedRows[1]);
        const aligns = hasSep
          ? parsedRows[1].map(parseColAlign)
          : headerCells.map(() => "left" as const);
        const bodyRows = parsedRows
          .slice(hasSep ? 2 : 1)
          .filter((r) => !isTableSeparator(r));

        elements.push(
          <div key={`tbl-${startIdx}`} className="table-wrap" style={{ margin: "8px 0" }}>
            <table className="data-table">
              <thead>
                <tr>
                  {headerCells.map((cell, cIdx) => {
                    const align = aligns[cIdx] || "left";
                    return (
                      <th
                        key={cIdx}
                        className={align === "right" ? "num" : undefined}
                        style={align === "center" ? { textAlign: "center" } : undefined}
                      >
                        {renderInlineMarkdown(cell)}
                      </th>
                    );
                  })}
                </tr>
              </thead>
              <tbody>
                {bodyRows.map((row, rIdx) => (
                  <tr key={rIdx}>
                    {headerCells.map((_, cIdx) => {
                      const align = aligns[cIdx] || "left";
                      return (
                        <td
                          key={cIdx}
                          className={align === "right" ? "num" : undefined}
                          style={align === "center" ? { textAlign: "center" } : undefined}
                        >
                          {renderInlineMarkdown(row[cIdx] ?? "")}
                        </td>
                      );
                    })}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        );
        continue;
      }
      // Single pipe line fallback: step back and render normally
      idx = startIdx;
    }

    if (!line.trim()) {
      elements.push(<div key={idx} style={{ height: 6 }} />);
      idx++;
      continue;
    }
    if (/^\s*---+\s*$/.test(line)) {
      elements.push(
        <hr
          key={idx}
          style={{ border: 0, borderTop: "1px solid rgba(148, 163, 184, 0.2)", margin: "10px 0" }}
        />
      );
      idx++;
      continue;
    }
    if (line.startsWith("#### ")) {
      elements.push(<h4 key={idx} style={{ margin: "8px 0 4px" }}>{renderInlineMarkdown(line.slice(5))}</h4>);
      idx++;
      continue;
    }
    if (line.startsWith("### ")) {
      elements.push(<h3 key={idx}>{renderInlineMarkdown(line.slice(4))}</h3>);
      idx++;
      continue;
    }
    if (line.startsWith("## ")) {
      elements.push(<h2 key={idx}>{renderInlineMarkdown(line.slice(3))}</h2>);
      idx++;
      continue;
    }
    if (line.startsWith("# ")) {
      elements.push(<h1 key={idx}>{renderInlineMarkdown(line.slice(2))}</h1>);
      idx++;
      continue;
    }
    if (line.startsWith("> ")) {
      elements.push(
        <div
          key={idx}
          style={{
            borderLeft: "3px solid var(--accent-blower)",
            paddingLeft: 10,
            color: "#bae6fd",
            fontSize: 12.5,
            margin: "4px 0",
          }}
        >
          {renderInlineMarkdown(line.slice(2))}
        </div>
      );
      idx++;
      continue;
    }
    const checkMatch = /^\s*-\s*\[( |x|X)\]\s*(.*)$/.exec(line);
    if (checkMatch) {
      const itemKey = `${idx}:${checkMatch[2].slice(0, 40)}`;
      const isChecked = !!checkedMap[itemKey];
      elements.push(
        <label
          key={idx}
          className={`md-check-item ${isChecked ? "checked" : ""}`}
        >
          <input
            type="checkbox"
            checked={isChecked}
            onChange={() => toggle(itemKey)}
          />
          <span>{renderInlineMarkdown(checkMatch[2])}</span>
        </label>
      );
      idx++;
      continue;
    }
    if (/^\s*-\s+/.test(line)) {
      elements.push(
        <div key={idx} style={{ paddingLeft: 14, margin: "3px 0" }}>
          • {renderInlineMarkdown(line.replace(/^\s*-\s+/, ""))}
        </div>
      );
      idx++;
      continue;
    }
    elements.push(
      <p key={idx} style={{ margin: "4px 0" }}>
        {renderInlineMarkdown(line)}
      </p>
    );
    idx++;
  }

  return <div className="md-doc">{elements}</div>;
}

type GuideSection = "readiness" | "bom" | "build" | "ops";

export function GuideTab({
  evaluation,
  busy,
  onDownloadPacket,
  onSaveJSON,
}: GuideTabProps) {
  const [section, setSection] = useState<GuideSection>("readiness");
  const {
    project,
    cots,
    urban,
    architecture_options: arch,
    recirculation: recirc,
    frugal,
    chimney_spray_case_study: chimneyCase,
  } = evaluation;
  const isLocal = project.build_path === "local_ceramic_masonry";

  return (
    <div className="page-container">
      {/* Clean Hero Header */}
      <div className="card">
        <div className="card-header" style={{ marginBottom: 0 }}>
          <div>
            <h2 style={{ margin: 0, fontSize: 17 }}>{project.studio_name}</h2>
            <div style={{ fontSize: 12.5, color: "var(--text-muted)", marginTop: 4 }}>
              Estimated Hardware: <strong>{fmtUSD(cots.estimated_total_usd)}</strong> ·{" "}
              {cots.bom.items.length} parts ·{" "}
              <span className={`pill ${urban.overall_status}`}>
                Readiness: {urban.overall_status.replace("_", " ").toUpperCase()}
              </span>
            </div>
          </div>
          <div style={{ display: "flex", gap: 8, flexWrap: "wrap" }} className="no-print">
            <button type="button" className="btn btn-sm" onClick={onSaveJSON}>
              Save project.json
            </button>
            <button type="button" className="btn btn-sm" onClick={() => window.print()}>
              Print
            </button>
            <button
              type="button"
              className="btn btn-sm btn-primary"
              disabled={busy}
              onClick={onDownloadPacket}
            >
              Download Complete Build Packet (.zip)
            </button>
          </div>
        </div>
      </div>

      {/* Focused Chapter Sub-Tabs */}
      <div className="card">
        <div className="subtab-bar no-print" role="tablist" aria-label="Guide Chapters">
          <button
            type="button"
            role="tab"
            aria-selected={section === "readiness"}
            className={`subtab-btn ${section === "readiness" ? "active" : ""}`}
            onClick={() => setSection("readiness")}
          >
            1. Site Readiness
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={section === "bom"}
            className={`subtab-btn ${section === "bom" ? "active" : ""}`}
            onClick={() => setSection("bom")}
          >
            2. COTS Parts &amp; Shopping List
            <span className="pill ok" style={{ padding: "1px 7px" }}>
              {fmtUSD(cots.bom.total_cost_usd)}
            </span>
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={section === "build"}
            className={`subtab-btn ${section === "build" ? "active" : ""}`}
            onClick={() => setSection("build")}
          >
            3. Step-by-Step Build Guide
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={section === "ops"}
            className={`subtab-btn ${section === "ops" ? "active" : ""}`}
            onClick={() => setSection("ops")}
          >
            4. Firing-Day How-To Checklist
          </button>
        </div>

        {/* Chapter 1: Urban Site Readiness + Sump Recirculation */}
        {section === "readiness" && (
          <div style={{ display: "flex", flexDirection: "column", gap: 14 }}>
            {chimneyCase?.enabled && (
              <div className="site-check-item" style={{ borderColor: "rgba(245, 158, 11, 0.5)" }}>
                <div className="control-row">
                  <strong style={{ color: "#fde68a" }}>{chimneyCase.title}</strong>
                  <span className="pill warn">{chimneyCase.classification_badge}</span>
                </div>
                <p style={{ fontSize: 12.5, color: "#e2e8f0", margin: "4px 0" }}>
                  {chimneyCase.engineered_comparison_summary}
                </p>
                <ul style={{ margin: 0, paddingLeft: 18, fontSize: 12, color: "var(--text-muted)" }}>
                  {chimneyCase.key_findings.map((kf, idx) => (
                    <li key={idx} style={{ marginBottom: 3 }}>
                      {kf}
                    </li>
                  ))}
                </ul>
              </div>
            )}
            <div className="grid-3">
              <div className="site-check-item">
                <div className="control-row">
                  <strong>Electrical Service</strong>
                  <span className={`pill ${urban.electrical.status}`}>{urban.electrical.status}</span>
                </div>
                <div style={{ fontWeight: 700, fontSize: 13 }}>
                  {urban.electrical.circuit_label} ({fmt(urban.electrical.required_amps, 1)} A)
                </div>
                <div style={{ fontSize: 12, color: "var(--text-muted)" }}>{urban.electrical.summary}</div>
              </div>

              <div className="site-check-item">
                <div className="control-row">
                  <strong>Water Supply &amp; Backflow</strong>
                  <span className={`pill ${urban.water.status}`}>{urban.water.status}</span>
                </div>
                <div style={{ fontWeight: 700, fontSize: 13 }}>
                  {fmt(urban.water.required_gpm, 2)} GPM peak (~{fmt(urban.water.total_firing_gallons, 0)} gal)
                </div>
                <div style={{ fontSize: 12, color: "var(--text-muted)" }}>{urban.water.summary}</div>
              </div>

              <div className="site-check-item">
                <div className="control-row">
                  <strong>Neighbor Acoustics</strong>
                  <span className={`pill ${urban.noise.status}`}>{urban.noise.status}</span>
                </div>
                <div style={{ fontWeight: 700, fontSize: 13 }}>
                  {fmt(urban.noise.property_line_dba, 1)} dBA @ {urban.noise.property_line_ft} ft
                </div>
                <div style={{ fontSize: 12, color: "var(--text-muted)" }}>{urban.noise.summary}</div>
              </div>

              <div className="site-check-item">
                <div className="control-row">
                  <strong>Winter Steam Plume</strong>
                  <span className={`pill ${urban.plume.status}`}>{urban.plume.status}</span>
                </div>
                <div style={{ fontWeight: 700, fontSize: 13 }}>
                  ~{fmt(urban.plume.bare_plume_length_ft, 0)} ft bare
                  {project.zero_electricity
                    ? " (passive chimney)"
                    : project.include_plume_diluter
                      ? (urban.plume.diluted_plume_height_ft ?? 0) > 0
                        ? ` → ~${fmt(urban.plume.diluted_plume_length_ft, 0)} ft × ${fmt(urban.plume.diluted_plume_height_ft, 0)} ft H diluted`
                        : ` → ~${fmt(urban.plume.diluted_plume_length_ft, 0)} ft diluted`
                      : ""}
                </div>
                <div style={{ fontSize: 12, color: "var(--text-muted)" }}>{urban.plume.summary}</div>
              </div>

              <div className="site-check-item">
                <div className="control-row">
                  <strong>Alkali &amp; Neutralized Drain</strong>
                  <span className={`pill ${urban.drain.status}`}>{urban.drain.status}</span>
                </div>
                <div style={{ fontWeight: 700, fontSize: 13 }}>{urban.drain.bulk_packaging_label}</div>
                <div style={{ fontSize: 12, color: "var(--text-muted)" }}>{urban.drain.summary}</div>
              </div>

              <div className="site-check-item">
                <div className="control-row">
                  <strong>Corrosion &amp; Maintenance</strong>
                  <span className={`pill ${urban.corrosion.status}`}>{urban.corrosion.status}</span>
                </div>
                <div style={{ fontWeight: 700, fontSize: 13 }}>{urban.corrosion.tier_label}</div>
                <div style={{ fontSize: 12, color: "var(--text-muted)" }}>
                  {urban.corrosion.material_summary}
                </div>
              </div>
            </div>

            <div className="grid-2">
              <div className="site-check-item">
                <div className="control-row" style={{ marginBottom: 4 }}>
                  <strong>Architecture &amp; Trade-Offs</strong>
                  {isLocal && frugal?.research_validation_badge ? (
                    <span className="pill ok">{frugal.research_validation_badge}</span>
                  ) : arch.blower_drive.validation_badge ? (
                    <span
                      className={`pill ${
                        arch.blower_drive.validation_badge.toUpperCase().includes("EXPERIMENTAL")
                          ? "warn"
                          : "info"
                      }`}
                    >
                      {arch.blower_drive.validation_badge}
                    </span>
                  ) : null}
                </div>
                {isLocal && frugal ? (
                  <div style={{ fontSize: 12.5, color: "#cbd5e1" }}>
                    <p style={{ marginTop: 0 }}>{frugal.summary}</p>
                    <p style={{ marginBottom: 4 }}>
                      <strong>Draft:</strong> {frugal.draft_mechanism}
                    </p>
                    <p style={{ marginBottom: 0 }}>
                      <strong>Local Alkali:</strong> {frugal.alkali_name} ({frugal.alkali_formula}) —{" "}
                      {fmt(frugal.alkali_kg_per_firing, 2)} kg/firing
                    </p>
                    {frugal.research_findings_note && (
                      <p style={{ marginBottom: 0, marginTop: 6, color: "#fde68a", fontSize: 12 }}>
                        {frugal.research_findings_note}
                      </p>
                    )}
                    {frugal.regional_machinery_note && (
                      <p style={{ marginBottom: 0, marginTop: 6, color: "var(--text-muted)" }}>
                        {frugal.regional_machinery_note}
                      </p>
                    )}
                  </div>
                ) : (
                  <div style={{ fontSize: 12.5, color: "#cbd5e1" }}>
                    <p style={{ marginTop: 0 }}>
                      <strong>Blower Drive ({arch.blower_drive.label}):</strong>{" "}
                      {arch.blower_drive.summary}
                    </p>
                    {arch.eductor.enabled && arch.eductor.validation_badge && (
                      <p style={{ margin: "4px 0", fontSize: 12, color: "#bae6fd" }}>
                        <strong>Eductor Validation:</strong> {arch.eductor.validation_badge}
                      </p>
                    )}
                    {arch.parallel_bed.enabled && arch.parallel_bed.validation_badge && (
                      <p style={{ margin: "4px 0", fontSize: 12, color: "#fde68a" }}>
                        <strong>CPVC Bundle Rating:</strong> {arch.parallel_bed.validation_badge}
                      </p>
                    )}
                    <p>
                      <strong>Packing Media ({arch.packing_media.label}):</strong>{" "}
                      {arch.packing_media.summary}
                    </p>
                    <p style={{ marginBottom: 0 }}>
                      <strong>Footprint:</strong> {fmt(arch.footprint_length_ft, 1)} ft ×{" "}
                      {fmt(arch.footprint_width_ft, 1)} ft ({fmt(arch.footprint_savings_pct, 0)}% length saved)
                    </p>
                  </div>
                )}
              </div>

              <div className="site-check-item">
                <strong style={{ marginBottom: 4 }}>Water Reuse &amp; Sump Dump Schedule</strong>
                <p style={{ fontSize: 12.5, color: "#cbd5e1", marginTop: 0 }}>{recirc.summary}</p>
                <div style={{ display: "flex", gap: 6, flexWrap: "wrap", marginBottom: 6 }}>
                  <span className="pill ok">{fmt(recirc.water_saved_pct, 1)}% Water Saved</span>
                  <span className="pill info">Dump every {recirc.firings_before_full_dump} firing(s)</span>
                  <span className="pill warn">SG ≥ {recirc.dump_specific_gravity.toFixed(3)}</span>
                  {(recirc.mid_firing_drum_refills ?? 0) > 0 ? (
                    <span className="pill warn">
                      {recirc.mid_firing_drum_refills}× Mid-Fire 200 L Refill
                      {recirc.mid_firing_drum_refills === 1 ? "" : "s"} (~every{" "}
                      {fmt(recirc.drum_refill_interval_hours, 1)} hr)
                    </span>
                  ) : recirc.fits_single_200l_drum ? (
                    <span className="pill ok">Fits Single 200 L Drum (0 Mid-Fire Refills)</span>
                  ) : null}
                </div>
                {recirc.drum_refill_alert && (
                  <div
                    style={{
                      fontSize: 12,
                      color: (recirc.mid_firing_drum_refills ?? 0) > 0 ? "#fde68a" : "#bae6fd",
                      marginBottom: 6,
                      padding: "6px 8px",
                      borderRadius: 6,
                      background: "rgba(15, 23, 42, 0.55)",
                      border: "1px solid rgba(245, 158, 11, 0.35)",
                    }}
                  >
                    {recirc.drum_refill_alert}
                  </div>
                )}
                <ul style={{ margin: 0, paddingLeft: 18, fontSize: 12, color: "var(--text-muted)" }}>
                  {recirc.schedule_steps.map((s, i) => (
                    <li key={i} style={{ marginBottom: 3 }}>
                      {s}
                    </li>
                  ))}
                </ul>
              </div>
            </div>
          </div>
        )}

        {/* Chapter 2: COTS Parts & Shopping List */}
        {section === "bom" && (
          <div>
            <div className="card-header">
              <h3 className="card-title">COTS Parts &amp; Shopping List</h3>
              <span className="pill ok">
                Total: {fmtUSD(cots.bom.total_cost_usd)} · {fmt(cots.bom.total_weight_kg, 1)} kg
              </span>
            </div>
            <div className="table-wrap">
              <table className="data-table">
                <thead>
                  <tr>
                    <th>Category</th>
                    <th>Item</th>
                    <th>Material</th>
                    <th className="num">Qty</th>
                    <th className="num">Unit USD</th>
                    <th className="num">Total USD</th>
                    <th className="num">Wt (kg)</th>
                  </tr>
                </thead>
                <tbody>
                  {cots.bom.items.map((it, idx) => (
                    <tr key={idx}>
                      <td>{it.category}</td>
                      <td>
                        <div style={{ fontWeight: 600 }}>{it.name}</div>
                        <div style={{ fontSize: 11, color: "var(--text-muted)" }}>{it.spec}</div>
                      </td>
                      <td>{it.material}</td>
                      <td className="num">
                        {it.quantity} {it.unit}
                      </td>
                      <td className="num">{fmtUSD(it.unit_cost_usd)}</td>
                      <td className="num">{fmtUSD(it.total_cost_usd)}</td>
                      <td className="num">{fmt(it.weight_kg, 1)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        )}

        {/* Chapter 3: Step-by-Step Build Guide */}
        {section === "build" && (
          <InteractiveMarkdown
            markdown={evaluation.build_guide_md}
            storageKey={`kilnscrub:guide:${project.preset_id}:${project.build_path}`}
          />
        )}

        {/* Chapter 4: Firing-Day How-To Checklist */}
        {section === "ops" && (
          <div>
            <div className="card-header">
              <span style={{ fontSize: 12.5, color: "var(--text-muted)" }}>
                Check off items as you fire — progress is saved locally in your browser.
              </span>
            </div>
            <InteractiveMarkdown
              markdown={evaluation.operations_checklist_md}
              storageKey={`kilnscrub:ops:${project.preset_id}:${project.build_path}`}
            />
          </div>
        )}
      </div>
    </div>
  );
}

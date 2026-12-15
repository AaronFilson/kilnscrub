"use client";

import React from "react";
import type { ScrubberDesign, StudioEvaluation } from "@/types/kilnscrub";
import { fmt } from "@/lib/api";

interface EngineeringChartsProps {
  design: ScrubberDesign;
  evaluation?: StudioEvaluation;
  units?: "in" | "mm";
}

export function EngineeringCharts({ design, evaluation, units = "in" }: EngineeringChartsProps) {
  const isLocal = evaluation?.project.build_path === "local_ceramic_masonry";
  const frugal = evaluation?.frugal;
  const arch = evaluation?.architecture_options;
  const bd = design.blower.breakdown;
  const PA_PER_INWC = 249.08891;
  const M3H_PER_CFM = 1.6990108;
  const dpBars = isLocal && frugal
    ? [
        { label: "Draft", val: Math.abs(design.input.target_kiln_draft_in_wc || 0.05), color: "#38bdf8" },
        ...(frugal.afterburner_enabled ? [{ label: "Stage0", val: 0.015, color: "#f97316" }] : []),
        { label: "Quench", val: frugal.has_overhead_tank ? 0.03 : 0.65, color: "#fb923c" },
        { label: "Bed", val: frugal.bed_dp_inwc, color: "#10b981" },
        ...(frugal.sump_pool_dp_inwc && !frugal.has_overhead_tank
          ? [{ label: "Sieve", val: Math.max(0, frugal.sump_pool_dp_inwc - 0.65), color: "#eab308" }]
          : []),
        { label: "Demist", val: 0.02, color: "#14b8a6" },
      ]
    : arch?.eductor.enabled
      ? [
          { label: "Suction", val: bd.duct_in_wc + bd.quench_in_wc + bd.kiln_draft_in_wc, color: "#38bdf8" },
          { label: "Pos. Press", val: arch.eductor.positive_pressure_inwc, color: "#10b981" },
          { label: "Dry Fan", val: arch.eductor.dry_fan_static_inwc, color: "#f97316" },
        ]
      : [
          { label: "Duct", val: bd.duct_in_wc, color: "#94a3b8" },
          { label: "Quench", val: bd.quench_in_wc, color: "#f97316" },
          { label: "Venturi", val: bd.venturi_in_wc, color: "#eab308" },
          { label: "Bed", val: bd.packed_bed_in_wc, color: "#10b981" },
          { label: "Demist", val: bd.demister_in_wc, color: "#14b8a6" },
          { label: "Draft", val: bd.kiln_draft_in_wc, color: "#38bdf8" },
        ];
  const totalDPInWC = isLocal && frugal
    ? frugal.required_draft_inwc
    : arch?.eductor.enabled
      ? arch.eductor.dry_fan_static_inwc
      : arch?.blower_drive.required_static_inwc ?? design.blower.total_static_pressure_in_wc;
  const maxDP = Math.max(isLocal ? 0.25 : 1, ...dpBars.map((b) => b.val));

  const effPts = design.venturi.efficiency_curve || [];
  const maxUm = Math.max(2.0, ...effPts.map((p) => p.particle_diameter_um));

  const op = design.blower.operating_point;
  const activeFlowACFM = arch?.eductor.enabled
    ? arch.eductor.motive_air_cfm
    : op.flow_acfm;
  const activePressInWC = isLocal && frugal
    ? frugal.available_draft_inwc
    : arch?.eductor.enabled
      ? arch.eductor.dry_fan_static_inwc
      : arch?.blower_drive.required_static_inwc ?? op.pressure_in_wc;
  const flowScale = op.flow_acfm > 0 ? activeFlowACFM / op.flow_acfm : 1;
  const pressScale = op.pressure_in_wc > 0 ? activePressInWC / op.pressure_in_wc : 1;

  const fanPts = (design.blower.fan_curve || []).map((p) => ({
    flow_acfm: p.flow_acfm * flowScale,
    pressure_in_wc: p.pressure_in_wc * pressScale,
  }));
  // Keep physical y-intercept (|target_kiln_draft_in_wc|) unscaled on the quadratic resistance curve.
  const draftOffsetInWC = Math.abs(design.input.target_kiln_draft_in_wc || 0.05);
  const sysPts = (design.blower.system_curve || []).map((p) => {
    const q = p.flow_acfm * flowScale;
    const dynBase = Math.max(0, activePressInWC - draftOffsetInWC);
    const qRatio = activeFlowACFM > 0 ? q / activeFlowACFM : 0;
    return {
      flow_acfm: q,
      pressure_in_wc: draftOffsetInWC + dynBase * qRatio * qRatio,
    };
  });
  const maxFlow = Math.max(
    100,
    activeFlowACFM * 1.15,
    ...fanPts.map((p) => p.flow_acfm),
    ...sysPts.map((p) => p.flow_acfm)
  );
  const maxPress = Math.max(
    5,
    activePressInWC * 1.15,
    ...fanPts.map((p) => p.pressure_in_wc),
    ...sysPts.map((p) => p.pressure_in_wc)
  );

  const W = 340;
  const H = 185;
  const mL = 38;
  const mR = 14;
  const mT = 16;
  const mB = 28;
  const pW = W - mL - mR;
  const pH = H - mT - mB;

  const poly = (
    pts: Array<{ x: number; y: number }>,
    xMax: number,
    yMax: number
  ) =>
    pts
      .map((p, idx) => {
        const px = mL + (Math.min(xMax, Math.max(0, p.x)) / xMax) * pW;
        const py = mT + pH - (Math.min(yMax, Math.max(0, p.y)) / yMax) * pH;
        return `${idx === 0 ? "M" : "L"}${px.toFixed(1)},${py.toFixed(1)}`;
      })
      .join(" ");

  const opX = mL + (Math.min(maxFlow, activeFlowACFM) / maxFlow) * pW;
  const opY = mT + pH - (Math.min(maxPress, activePressInWC) / maxPress) * pH;

  return (
    <div className="charts-grid">
      {/* 1. Pressure Drop Breakdown */}
      <div className="card">
        <div className="card-header">
          <h3 className="card-title">
            {units === "mm" ? "Static Pressure Breakdown (Pa)" : "Static Pressure Breakdown (inWC)"}
          </h3>
          <span className="pill info">
            {units === "mm"
              ? `Total ${fmt(totalDPInWC * PA_PER_INWC, 0)} Pa (${fmt(totalDPInWC, 2)} inWC)`
              : `Total ${fmt(totalDPInWC, 2)} inWC`}
          </span>
        </div>
        <svg id="chart-dp" viewBox={`0 0 ${W} ${H}`} width="100%" height={H}>
          <rect x={mL} y={mT} width={pW} height={pH} fill="#0a1320" rx="4" />
          {dpBars.map((b, i) => {
            const slot = pW / dpBars.length;
            const bw = slot * 0.62;
            const bh = (b.val / maxDP) * (pH - 12);
            const x = mL + i * slot + (slot - bw) / 2;
            const y = mT + pH - bh;
            return (
              <g key={b.label}>
                <rect x={x} y={y} width={bw} height={Math.max(2, bh)} fill={b.color} rx="3" />
                <text
                  x={x + bw / 2}
                  y={y - 4}
                  textAnchor="middle"
                  fill="#e2e8f0"
                  fontSize="9.5"
                  fontFamily="monospace"
                >
                  {units === "mm" ? `${Math.round(b.val * PA_PER_INWC)}` : b.val.toFixed(2)}
                </text>
                <text
                  x={x + bw / 2}
                  y={H - 10}
                  textAnchor="middle"
                  fill="#94a3b8"
                  fontSize="9.5"
                >
                  {b.label}
                </text>
              </g>
            );
          })}
        </svg>
      </div>

      {/* 2. Yung–Calvert Particulate Capture Curve / Local Ceramic Capture Profile */}
      <div className="card">
        <div className="card-header">
          <h3 className="card-title">
            {isLocal && frugal ? "Local Ceramic Capture Profile" : "Yung–Calvert Particulate Capture Curve"}
          </h3>
          <span className="pill ok">
            {isLocal && frugal
              ? `HCl ${fmt(frugal.hcl_removal_pct, 1)}% · NaCl ${fmt(frugal.submicron_nacl_capture_pct, 0)}%`
              : `d₅₀ ${fmt(design.venturi.cut_diameter_d50_um, 2)} µm`}
          </span>
        </div>
        {isLocal && frugal ? (
          <svg id="chart-efficiency" viewBox={`0 0 ${W} ${H}`} width="100%" height={H}>
            <rect x={mL} y={mT} width={pW} height={pH} fill="#0a1320" rx="4" />
            {[
              { label: "HCl Gas", val: frugal.hcl_removal_pct, color: "#10b981" },
              { label: "Coarse Ash", val: frugal.coarse_ash_capture_pct, color: "#f97316" },
              { label: "Submicron NaCl", val: frugal.submicron_nacl_capture_pct, color: "#38bdf8" },
              ...((frugal.so2_inlet_ppm ?? 0) > 0
                ? [{ label: "SO₂ Gas", val: frugal.so2_removal_pct ?? 0, color: "#a78bfa" }]
                : []),
            ].map((bar, idx, arr) => {
              const slot = pW / arr.length;
              const bw = slot * 0.56;
              const bh = (Math.min(100, Math.max(0, bar.val)) / 100) * (pH - 18);
              const x = mL + idx * slot + (slot - bw) / 2;
              const y = mT + pH - bh;
              return (
                <g key={bar.label}>
                  <rect x={x} y={y} width={bw} height={Math.max(2, bh)} fill={bar.color} rx="4" />
                  <text x={x + bw / 2} y={y - 5} textAnchor="middle" fill="#e2e8f0" fontSize="10" fontFamily="monospace">
                    {bar.val.toFixed(1)}%
                  </text>
                  <text x={x + bw / 2} y={H - 10} textAnchor="middle" fill="#94a3b8" fontSize="9">
                    {bar.label}
                  </text>
                </g>
              );
            })}
          </svg>
        ) : (
        <svg
          id="chart-efficiency"
          viewBox={`0 0 ${W} ${H}`}
          width="100%"
          height={H}
        >
          <rect x={mL} y={mT} width={pW} height={pH} fill="#0a1320" rx="4" />
          {[0.25, 0.5, 0.75, 1.0].map((g) => {
            const y = mT + pH - g * pH;
            return (
              <g key={g}>
                <line
                  x1={mL}
                  y1={y}
                  x2={mL + pW}
                  y2={y}
                  stroke="#1e344d"
                  strokeDasharray="3 3"
                />
                <text
                  x={mL - 5}
                  y={y + 3}
                  textAnchor="end"
                  fill="#647c99"
                  fontSize="9"
                  fontFamily="monospace"
                >
                  {Math.round(g * 100)}%
                </text>
              </g>
            );
          })}
          {effPts.length > 1 && (
            <>
              <path
                d={poly(
                  effPts.map((p) => ({
                    x: p.particle_diameter_um,
                    y: p.wood_ash_efficiency,
                  })),
                  maxUm,
                  1
                )}
                fill="none"
                stroke="#f97316"
                strokeWidth="2.2"
              />
              <path
                d={poly(
                  effPts.map((p) => ({
                    x: p.particle_diameter_um,
                    y: p.nacl_fume_efficiency,
                  })),
                  maxUm,
                  1
                )}
                fill="none"
                stroke="#38bdf8"
                strokeWidth="2.2"
              />
              {effPts.some((p) => typeof p.wood_smoke_efficiency === "number") && (
                <path
                  d={poly(
                    effPts.map((p) => ({
                      x: p.particle_diameter_um,
                      y: p.wood_smoke_efficiency ?? 0,
                    })),
                    maxUm,
                    1
                  )}
                  fill="none"
                  stroke="#a78bfa"
                  strokeWidth="1.9"
                  strokeDasharray="4 2.5"
                />
              )}
            </>
          )}
          <text x={mL + pW / 2} y={H - 8} textAnchor="middle" fill="#94a3b8" fontSize="9">
            Diameter (0–{maxUm.toFixed(1)} µm) · Orange=Ash · Cyan=NaCl
            {effPts.some((p) => typeof p.wood_smoke_efficiency === "number") ? " · Purple=Smoke" : ""}
          </text>
        </svg>
        )}
      </div>

      {/* 3. Blower Fan / Passive Draft vs System Curve */}
      <div className="card">
        <div className="card-header">
          <h3 className="card-title">
            {isLocal && frugal ? "Passive Draft vs. System Budget" : "Blower Fan vs. System Curve"}
          </h3>
          <span className="pill info">
            {isLocal && frugal
              ? units === "mm"
                ? `Avail ${fmt(frugal.available_draft_inwc * PA_PER_INWC, 0)} Pa vs Req ${fmt(frugal.required_draft_inwc * PA_PER_INWC, 0)} Pa`
                : `Avail ${fmt(frugal.available_draft_inwc, 3)}" vs Req ${fmt(frugal.required_draft_inwc, 3)}"`
              : units === "mm"
                ? `${fmt(activeFlowACFM * M3H_PER_CFM, 0)} m³/h @ ${fmt(activePressInWC * PA_PER_INWC, 0)} Pa`
                : `${fmt(activeFlowACFM, 0)} ACFM @ ${fmt(activePressInWC, 1)}"`}
          </span>
        </div>
        {isLocal && frugal ? (
          <svg id="chart-fan" viewBox={`0 0 ${W} ${H}`} width="100%" height={H}>
            <rect x={mL} y={mT} width={pW} height={pH} fill="#0a1320" rx="4" />
            {[
              { label: "Required", val: frugal.required_draft_inwc, color: "#f97316" },
              { label: "Available", val: frugal.available_draft_inwc, color: frugal.draft_feasible ? "#10b981" : "#ef4444" },
              ...(frugal.steam_enabled ? [{ label: "Ejector", val: frugal.ejector_draft_inwc, color: "#38bdf8" }] : []),
            ].map((bar, idx, arr) => {
              const maxD = Math.max(
                0.25,
                frugal.required_draft_inwc,
                frugal.available_draft_inwc,
                frugal.steam_enabled ? frugal.ejector_draft_inwc : 0
              );
              const slot = pW / arr.length;
              const bw = slot * 0.52;
              const bh = (bar.val / maxD) * (pH - 18);
              const x = mL + idx * slot + (slot - bw) / 2;
              const y = mT + pH - bh;
              return (
                <g key={bar.label}>
                  <rect x={x} y={y} width={bw} height={Math.max(2, bh)} fill={bar.color} rx="4" />
                  <text x={x + bw / 2} y={y - 5} textAnchor="middle" fill="#e2e8f0" fontSize="10" fontFamily="monospace">
                    {units === "mm" ? `${Math.round(bar.val * PA_PER_INWC)} Pa` : `${bar.val.toFixed(3)}"`}
                  </text>
                  <text x={x + bw / 2} y={H - 10} textAnchor="middle" fill="#94a3b8" fontSize="10">
                    {bar.label}
                  </text>
                </g>
              );
            })}
          </svg>
        ) : (
        <svg id="chart-fan" viewBox={`0 0 ${W} ${H}`} width="100%" height={H}>
          <rect x={mL} y={mT} width={pW} height={pH} fill="#0a1320" rx="4" />
          {[0.25, 0.5, 0.75, 1.0].map((g) => {
            const y = mT + pH - g * pH;
            return (
              <g key={g}>
                <line
                  x1={mL}
                  y1={y}
                  x2={mL + pW}
                  y2={y}
                  stroke="#1e344d"
                  strokeDasharray="3 3"
                />
                <text
                  x={mL - 5}
                  y={y + 3}
                  textAnchor="end"
                  fill="#647c99"
                  fontSize="9"
                  fontFamily="monospace"
                >
                  {units === "mm" ? `${Math.round(g * maxPress * PA_PER_INWC)}` : `${(g * maxPress).toFixed(0)}"`}
                </text>
              </g>
            );
          })}
          {fanPts.length > 1 && (
            <path
              d={poly(
                fanPts.map((p) => ({ x: p.flow_acfm, y: p.pressure_in_wc })),
                maxFlow,
                maxPress
              )}
              fill="none"
              stroke="#38bdf8"
              strokeWidth="2.2"
            />
          )}
          {sysPts.length > 1 && (
            <path
              d={poly(
                sysPts.map((p) => ({ x: p.flow_acfm, y: p.pressure_in_wc })),
                maxFlow,
                maxPress
              )}
              fill="none"
              stroke="#10b981"
              strokeWidth="2.2"
            />
          )}
          <circle cx={opX} cy={opY} r="4.5" fill="#f97316" stroke="#fff" strokeWidth="1.5" />
          <text x={mL + pW / 2} y={H - 8} textAnchor="middle" fill="#94a3b8" fontSize="9.5">
            {units === "mm"
              ? `Flow (0 – ${Math.round(maxFlow * M3H_PER_CFM)} m³/h) · Cyan=Fan · Green=System`
              : `Flow (0 – ${Math.round(maxFlow)} ACFM) · Cyan=Fan · Green=System`}
          </text>
        </svg>
        )}
      </div>
    </div>
  );
}

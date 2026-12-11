// Zero-dependency Node.js E2E test harness that launches the compiled ./bin/kilnscrub ui
// binary on an ephemeral localhost port, verifies the client reconcileProject() logic across
// all UI decision-tree transitions, and exercises every live HTTP endpoint end-to-end.

import { describe, it, before, after } from "node:test";
import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import net from "node:net";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { reconcileProject } from "../web/src/lib/reconcile.mjs";

const REPO_ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const BINARY =
  process.platform === "win32" && fs.existsSync(path.resolve(REPO_ROOT, "bin/kilnscrub.exe"))
    ? path.resolve(REPO_ROOT, "bin/kilnscrub.exe")
    : path.resolve(REPO_ROOT, "bin/kilnscrub");

function getFreePort() {
  return new Promise((resolve, reject) => {
    const srv = net.createServer();
    srv.listen(0, "127.0.0.1", () => {
      const addr = srv.address();
      srv.close(() => resolve(addr.port));
    });
    srv.on("error", reject);
  });
}

async function waitForHealth(baseURL, timeoutMs = 8000) {
  const start = Date.now();
  while (Date.now() - start < timeoutMs) {
    try {
      const r = await fetch(`${baseURL}/api/health`);
      if (r.ok) return;
    } catch {
      // retry until server listens
    }
    await new Promise((r) => setTimeout(r, 80));
  }
  throw new Error(`kilnscrub ui failed to become healthy at ${baseURL}`);
}

describe("Live kilnscrub Binary E2E Decision-Tree Walkthrough", () => {
  let proc;
  let baseURL;
  let refProject;

  before(async () => {
    assert.ok(fs.existsSync(BINARY), `Expected compiled binary at ${BINARY} (run make build)`);
    const port = await getFreePort();
    baseURL = `http://127.0.0.1:${port}`;
    proc = spawn(BINARY, ["ui", "--addr", `127.0.0.1:${port}`], { stdio: "ignore" });
    await waitForHealth(baseURL);

    const res = await fetch(`${baseURL}/api/studio/presets`);
    assert.equal(res.status, 200);
    const { presets, informative_cases } = await res.json();
    assert.equal(presets.length, 7);
    assert.equal(informative_cases.length, 1);
    assert.equal(informative_cases[0].id, "chimney_top_spray");
    refProject = presets.find((p) => p.id === "wood_salt_24").project;
  });

  after(() => {
    if (proc) proc.kill("SIGTERM");
  });

  async function evalOK(proj, label) {
    const reconciled = reconcileProject(proj);
    const r = await fetch(`${baseURL}/api/studio/evaluate`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(reconciled),
    });
    const text = await r.text();
    assert.equal(r.status, 200, `${label}: expected HTTP 200, got ${r.status}: ${text}`);
    return JSON.parse(text);
  }

  it("serves the embedded Phase 17 Guided Web UI HTML at GET /", async () => {
    const r = await fetch(`${baseURL}/`);
    assert.equal(r.status, 200);
    const html = await r.text();
    assert.match(html, /Design &amp; 3D Studio/);
    assert.match(html, /Build &amp; Firing Guide/);
    assert.match(html, /Shop Plans &amp; Cut Sheets/);
    assert.match(html, /Live Control &amp; Telemetry/);
  });

  it("walks sequential UI click transitions across Deluxe, Eductor, Budget DIY & Off-Grid without a single 400", async () => {
    let cur = structuredClone(refProject);

    // 1. Deluxe + all 3 eco upgrades -> switch to Eductor -> switch to No-Weld Budget DIY
    cur = reconcileProject({
      ...cur,
      build_path: "custom_fab_deluxe",
      deluxe_condensing_reclaimer: true,
      deluxe_variable_throat_vfd: true,
      deluxe_stage1_heat_recovery: true,
    });
    let ev = await evalOK(cur, "Deluxe all eco");
    assert.ok(ev.shop_plan.deluxe_spec.water_saved_pct > 50);

    cur = reconcileProject({ ...cur, stage_alignment: "eductor_dry_fan" });
    assert.equal(cur.deluxe_variable_throat_vfd, false);
    await evalOK(cur, "Deluxe -> Eductor");

    cur = reconcileProject({
      ...cur,
      build_path: "cots_no_weld",
      stage_alignment: "inline_id_blower",
      packed_bed_layout: "parallel_manifold",
      parallel_pipe_size_in: 4,
      blower_drive_option: "industrial_radial_vfd",
      packing_media_option: "diy_ceramic_rings",
      compact_footprint: true,
    });
    assert.notEqual(cur.blower_drive_option, "compressor_air_atomize");
    await evalOK(cur, "Budget DIY combo");

    // 2. Off-Grid ON -> OFF (regression guard for Bug A voltage recovery!) -> ON
    cur = reconcileProject({
      ...cur,
      build_path: "local_ceramic_masonry",
      zero_electricity: true,
      local_region: "khurja_dhaka",
      local_alkali: "slaked_lime",
      local_draft_mode: "steam_ejector_hp",
      local_pump_mode: "sump_pool_no_pump",
      local_afterburner: true,
      input: { ...cur.input, fuel_type: "coal_salt", salt_rate_lbs_per_hr: 2.0 },
    });
    ev = await evalOK(cur, "Khurja Coal+Salt 60 psig zero-pump");
    assert.equal(ev.frugal.power_watts, 0);
    assert.ok(ev.frugal.so2_inlet_ppm > 500);
    assert.equal(ev.frugal.has_overhead_tank, false);

    // Uncheck Zero Electricity while staying in Local Ceramic -> must recover 230V!
    cur = reconcileProject({ ...cur, zero_electricity: false });
    assert.equal(cur.available_voltage, 230);
    await evalOK(cur, "Local Hybrid after unchecking zero_electricity");

    // Step 20 psig coil -> 60 psig HP -> 6 psig subsonic -> 0 psig natural chimney
    cur = reconcileProject({
      ...cur,
      zero_electricity: true,
      local_region: "cusco_andes",
      local_draft_mode: "steam_ejector_lp",
      local_boiler_source: "kiln_exhaust_coil",
      local_pump_mode: "steam_ppcp",
      vapor_glaze_mode: "none",
      input: { ...cur.input, fuel_type: "peat" },
    });
    ev = await evalOK(cur, "Cusco 3,400m Peat 20 psig coil + PPCP");
    assert.ok(ev.frugal.ambient_pressure_kpa < 68);
    assert.ok(ev.frugal.bed_diameter_in >= 30);

    cur = reconcileProject({ ...cur, local_draft_mode: "steam_ejector_hp" });
    assert.equal(cur.local_boiler_source, "stage1_water_jacket");
    await evalOK(cur, "Cusco 20 psig coil -> 60 psig HP auto-migration");

    cur = reconcileProject({ ...cur, local_draft_mode: "steam_ejector_subsonic" });
    assert.equal(cur.local_boiler_source, "stage1_feedwater_preheater");
    assert.equal(cur.local_pump_mode, "manual_treadle");
    await evalOK(cur, "Cusco 60 psig -> 6 psig subsonic downgrade");

    // Return to standard No-Weld DIY -> local_afterburner must reset cleanly.
    cur = reconcileProject({ ...cur, build_path: "cots_no_weld" });
    assert.equal(cur.local_afterburner, false);
    assert.equal(cur.available_voltage, 240);
    await evalOK(cur, "Back to No-Weld COTS");

    // Verify Part 2 physics & hardware selectors (kiln_construction, quench_spray_mode,
    // venturi_atomization_mode, absorber_htu_basis, flooding_correlation) evaluate & reconcile cleanly.
    const evPart2 = await evalOK(
      {
        ...cur,
        vapor_glaze_mode: "salt",
        quench_spray_mode: "fully_modulated",
        venturi_atomization_mode: "passive_throat_shear",
        absorber_htu_basis: "onda_plus30",
        flooding_correlation: "epa_eq_1_19",
        credit_upstream_hcl_prescrub: true,
        input: {
          ...cur.input,
          kiln_construction: "soft_brick",
          salt_rate_lbs_per_hr: 2.0,
        },
      },
      "Part 2 selectors (soft_brick + fully_modulated + passive_throat_shear + onda_plus30 + epa_eq_1_19)"
    );
    assert.equal(evPart2.design.quench.spray_hardware.spray_mode, "fully_modulated");
    assert.equal(evPart2.design.packed_bed.htu_basis, "onda_plus30");
    assert.equal(evPart2.design.packed_bed.flooding_basis, "epa_eq_1_19");
    assert.ok(evPart2.design.blower.standard_air_static_pressure_in_wc > evPart2.design.blower.total_static_pressure_in_wc);

    // Switching to electromechanical_only clears modulated quench_spray_mode to fixed_open_loop automatically.
    const recElectro = reconcileProject({
      ...cur,
      control_tier: "electromechanical_only",
      quench_spray_mode: "fully_modulated",
    });
    assert.equal(recElectro.quench_spray_mode, "");
    const evElectro = await evalOK(recElectro, "Electromechanical fixed_open_loop auto-reconcile");
    assert.equal(evElectro.design.quench.spray_hardware.spray_mode, "fixed_open_loop");

    // Verify Chimney-Top Spray Special-Case Informative toggle round-trip (non-destructive).
    const evChimney = await evalOK(
      { ...cur, informative_case: "chimney_top_spray" },
      "Chimney-Top Spray Informative ON"
    );
    assert.equal(evChimney.chimney_spray_case_study?.enabled, true);
    assert.equal(evChimney.chimney_spray_case_study?.droplet_sweep?.length, 5);
    const evChimneyOff = await evalOK(
      { ...cur, informative_case: "" },
      "Chimney-Top Spray Informative OFF"
    );
    assert.equal(Boolean(evChimneyOff.chimney_spray_case_study?.enabled), false);

    // Verify bourry_wood_20 off-grid zero-pressure-vessel Kusakabe ceramic & portable_wood_6 fast-fire drum refill alerts.
    const presetsRes = await fetch(`${baseURL}/api/studio/presets`);
    const presetsBundle = await presetsRes.json();
    const bourryProj = presetsBundle.presets.find((p) => p.id === "bourry_wood_20").project;
    const evBourry = await evalOK(bourryProj, "bourry_wood_20 Off-Grid Ceramic");
    assert.equal(evBourry.project.build_path, "local_ceramic_masonry");
    assert.equal(evBourry.project.local_draft_mode, "natural_chimney");
    assert.equal(evBourry.frugal.steam_enabled, false);
    assert.ok(evBourry.frugal.wood_smoke_pm25_capture_pct > 55);

    const fast6Proj = presetsBundle.presets.find((p) => p.id === "portable_wood_6").project;
    const evFast6 = await evalOK(fast6Proj, "portable_wood_6 Fast-Fire 3-Hr");
    assert.equal(evFast6.recirculation.fits_single_200l_drum, false);
    assert.ok(evFast6.recirculation.mid_firing_drum_refills >= 1);
    assert.match(evFast6.recirculation.drum_refill_alert, /MID-FIRING DRUM REFILL ALERT/);

    // Verify POST /api/control/stoke-hold toggle ON -> OFF round-trip.
    const holdOnRes = await fetch(`${baseURL}/api/control/stoke-hold`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ enabled: true }),
    });
    assert.equal(holdOnRes.status, 200);
    const holdOnStatus = await holdOnRes.json();
    assert.equal(holdOnStatus.stoke_hold_active, true);

    const holdOffRes = await fetch(`${baseURL}/api/control/stoke-hold`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ enabled: false }),
    });
    assert.equal(holdOffRes.status, 200);
    const holdOffStatus = await holdOffRes.json();
    assert.equal(Boolean(holdOffStatus.stoke_hold_active), false);

    // 3. Verify Build Packet .zip export endpoint returns valid zip bytes.
    const pktRes = await fetch(`${baseURL}/api/studio/packet`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(cur),
    });
    assert.equal(pktRes.status, 200);
    assert.equal(pktRes.headers.get("content-type"), "application/zip");
    const pktBuf = Buffer.from(await pktRes.arrayBuffer());
    assert.equal(pktBuf.subarray(0, 2).toString("ascii"), "PK");

    // 4. Verify Live Control API fault/trip/clear/reset cycle.
    const waitForControlStatus = async (predicate, label, timeoutMs = 3000) => {
      const deadline = Date.now() + timeoutMs;
      let lastStatus = null;
      while (Date.now() < deadline) {
        const res = await fetch(`${baseURL}/api/control/status`);
        assert.equal(res.status, 200);
        lastStatus = await res.json();
        const st = lastStatus?.status ?? lastStatus;
        if (predicate(st)) {
          return st;
        }
        await new Promise((r) => setTimeout(r, 50));
      }
      assert.fail(`Timed out waiting for control status (${label}): ${JSON.stringify(lastStatus)}`);
    };

    const stRes = await fetch(`${baseURL}/api/control/status`);
    assert.equal(stRes.status, 200);
    const waterLossRes = await fetch(`${baseURL}/api/control/fault`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ action: "water_loss" }),
    });
    assert.equal(waterLossRes.status, 200);
    await waitForControlStatus((st) => st.interlock_active === true, "interlock trip");

    const resetBlocked = await fetch(`${baseURL}/api/control/reset`, { method: "POST" });
    assert.equal(resetBlocked.status, 409);

    const clearRes = await fetch(`${baseURL}/api/control/fault`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ action: "clear_all" }),
    });
    assert.equal(clearRes.status, 200);
    await waitForControlStatus(
      (st) => st.readings.water_flow_gpm >= 0.70 && st.readings.quench_outlet_temp_k < 366.0,
      "fault clear recovery"
    );

    const resetOK = await fetch(`${baseURL}/api/control/reset`, { method: "POST" });
    assert.equal(resetOK.status, 200);
    await waitForControlStatus((st) => st.interlock_active === false, "interlock reset");
  });
});

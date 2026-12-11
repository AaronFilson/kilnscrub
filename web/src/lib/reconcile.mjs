// Reconciles A2 mutual-exclusivity rules client-side so invalid combinations
// are disabled and never fail validation when switching build paths or alignments.
export function reconcileProject(proj) {
  const next = {
    ...proj,
    input: { ...proj.input },
  };

  if (next.firing_duration_hours > 0) {
    next.input.firing_duration_hours = next.firing_duration_hours;
  }

  if (next.build_path !== "local_ceramic_masonry") {
    next.zero_electricity = false;
    next.local_draft_mode = "natural_chimney";
    next.local_boiler_source = "dedicated_hearth";
    next.local_pump_mode = "manual_treadle";
    next.local_afterburner = false;
    if (next.available_voltage === 0) {
      next.available_voltage = 240;
    }
  } else {
    if (next.zero_electricity) {
      next.available_voltage = 0;
      next.include_plume_diluter = false;
    } else if (next.available_voltage === 0) {
      next.available_voltage = 230;
    }
    const isSteam =
      next.local_draft_mode === "steam_ejector_subsonic" ||
      next.local_draft_mode === "steam_ejector_lp" ||
      next.local_draft_mode === "steam_ejector_hp";
    const isLP = next.local_draft_mode === "steam_ejector_lp";
    const isHP = next.local_draft_mode === "steam_ejector_hp";
    const has20Plus = isLP || isHP;
    if (!isSteam) {
      next.local_boiler_source = "dedicated_hearth";
    } else if (next.local_boiler_source === "kiln_exhaust_coil" && !isLP) {
      // Phase 14 No-Monotube-at-60-psig rule: kiln_exhaust_coil is strictly 20 psig LP (<2 L)
      next.local_boiler_source = isHP ? "stage1_water_jacket" : "stage1_feedwater_preheater";
    } else if (next.local_boiler_source === "stage1_water_jacket" && !has20Plus) {
      next.local_boiler_source = "stage1_feedwater_preheater";
    }
    if (!has20Plus) {
      next.local_pump_mode = "manual_treadle";
    } else if (next.local_pump_mode === "sump_pool_no_pump" && !isHP) {
      // High-capture co-current sump-pool mode strictly requires 60 psig HP draft
      next.local_pump_mode = "manual_treadle";
    }
  }

  if (next.build_path === "custom_fab_deluxe") {
    next.packed_bed_layout = "single_column";
  } else {
    next.deluxe_condensing_reclaimer = false;
    next.deluxe_variable_throat_vfd = false;
    next.deluxe_stage1_heat_recovery = false;
  }

  if (next.stage_alignment === "eductor_dry_fan") {
    next.venturi_layout = "single_throat";
    if (
      next.blower_drive_option === "compressor_air_atomize" ||
      next.blower_drive_option === "compressor_eductor_only" ||
      next.blower_drive_option === "dual_bypass_blowers"
    ) {
      next.blower_drive_option = "industrial_radial_vfd";
    }
  }

  // Phase 14: Variable-throat VFD strictly requires inline_id_blower + single_throat + VFD drive
  const hasVFDDrive =
    !next.blower_drive_option ||
    next.blower_drive_option === "industrial_radial_vfd" ||
    next.blower_drive_option === "compressor_air_atomize";
  if (
    next.deluxe_variable_throat_vfd &&
    (next.stage_alignment !== "inline_id_blower" ||
      next.venturi_layout !== "single_throat" ||
      !hasVFDDrive)
  ) {
    next.deluxe_variable_throat_vfd = false;
  }

  if (next.vapor_glaze_mode === "salt") {
    if (!(next.salting_hours > 0)) {
      next.salting_hours = Math.min(3.0, next.firing_duration_hours || 10);
    }
    if (next.salting_hours > next.firing_duration_hours) {
      next.salting_hours = next.firing_duration_hours;
    }
    if (!(next.input.salt_rate_lbs_per_hr > 0)) {
      next.input.salt_rate_lbs_per_hr = 2.0;
    }
    if (next.input.fuel_type === "wood") next.input.fuel_type = "wood_salt";
    if (next.input.fuel_type === "gas") next.input.fuel_type = "gas_salt";
    if (next.input.fuel_type === "coal") next.input.fuel_type = "coal_salt";
    if (next.input.fuel_type === "peat") next.input.fuel_type = "peat_salt";
    if (next.input.fuel_type === "biomass_ag") next.input.fuel_type = "biomass_ag_salt";
  } else {
    next.salting_hours = 0;
    next.input.salt_rate_lbs_per_hr = 0;
    if (next.input.fuel_type === "wood_salt") next.input.fuel_type = "wood";
    if (next.input.fuel_type === "gas_salt") next.input.fuel_type = "gas";
    if (next.input.fuel_type === "coal_salt") next.input.fuel_type = "coal";
    if (next.input.fuel_type === "peat_salt") next.input.fuel_type = "peat";
    if (next.input.fuel_type === "biomass_ag_salt") next.input.fuel_type = "biomass_ag";
  }

  if (
    next.build_path === "local_ceramic_masonry" ||
    next.control_tier === "electromechanical_only"
  ) {
    if (next.quench_spray_mode && next.quench_spray_mode !== "fixed_open_loop") {
      next.quench_spray_mode = "";
    }
    if (
      next.input.quench_spray_mode &&
      next.input.quench_spray_mode !== "fixed_open_loop"
    ) {
      next.input.quench_spray_mode = "";
    }
  }

  return next;
}

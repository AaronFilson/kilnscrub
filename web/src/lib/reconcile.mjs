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

  if (next.corrosion_tier === "hobby_316l") {
    next.corrosion_tier = "standard_316l";
  }
  if (next.flooding_correlation === "turton_leva") {
    next.flooding_correlation = "leva_1992";
  }
  if (next.input.flooding_correlation === "turton_leva") {
    next.input.flooding_correlation = "leva_1992";
  }
  if (![2, 3, 4, 8].includes(Math.round(next.parallel_pipe_size_in || 0))) {
    next.parallel_pipe_size_in = 4;
  } else {
    next.parallel_pipe_size_in = Math.round(next.parallel_pipe_size_in);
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
      next.include_silencer = false;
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
  // Treat omitted/empty stage_alignment or venturi_layout as their inline_id_blower/single_throat defaults.
  const effAlign = next.stage_alignment || "inline_id_blower";
  const effVentLayout = next.venturi_layout || "single_throat";
  const hasVFDDrive =
    !next.blower_drive_option ||
    next.blower_drive_option === "industrial_radial_vfd" ||
    next.blower_drive_option === "compressor_air_atomize";
  if (
    next.deluxe_variable_throat_vfd &&
    (effAlign !== "inline_id_blower" ||
      effVentLayout !== "single_throat" ||
      !hasVFDDrive)
  ) {
    next.deluxe_variable_throat_vfd = false;
  }

  // Keep project.input.* physics basis flags mirrored with top-level project flags so
  // clearing or changing options never leaves stale nested project.input values behind.
  if (next.quench_spray_mode !== undefined) {
    next.input.quench_spray_mode = next.quench_spray_mode;
  }
  if (next.venturi_atomization_mode !== undefined) {
    next.input.venturi_atomization_mode = next.venturi_atomization_mode;
  }
  if (next.absorber_htu_basis !== undefined) {
    next.input.absorber_htu_basis = next.absorber_htu_basis;
  }
  if (next.flooding_correlation !== undefined) {
    next.input.flooding_correlation = next.flooding_correlation;
  }
  if (next.credit_upstream_hcl_prescrub !== undefined) {
    next.input.credit_upstream_hcl_prescrub = !!next.credit_upstream_hcl_prescrub;
  }

  const rawHCl = Math.max(0, Number(next.input.salt_to_hcl_fraction) || 0);
  const rawFume = Math.max(0, Number(next.input.salt_to_fume_fraction) || 0);
  const rawRet = Math.min(1, Math.max(0, Number(next.input.salt_retained_fraction) || 0));
  if (rawHCl > 0 && rawFume > 0) {
    const splitSum = rawHCl + rawFume + rawRet;
    if (Math.abs(splitSum - 1.0) > 1e-4 && splitSum > 0) {
      const normHCl = Number((rawHCl / splitSum).toFixed(4));
      const normRet = Number(Math.min(1 - normHCl, rawRet / splitSum).toFixed(4));
      next.input.salt_to_hcl_fraction = normHCl;
      next.input.salt_retained_fraction = normRet;
      next.input.salt_to_fume_fraction = Number(Math.max(0, 1 - normHCl - normRet).toFixed(4));
    }
  } else if (rawHCl + rawFume + rawRet > 1.0) {
    const clampedHCl = Math.min(1, rawHCl);
    const clampedRet = Math.min(1 - clampedHCl, rawRet);
    next.input.salt_to_hcl_fraction = Number(clampedHCl.toFixed(4));
    next.input.salt_retained_fraction = Number(clampedRet.toFixed(4));
    next.input.salt_to_fume_fraction =
      rawFume > 0 ? Number(Math.max(0, 1 - clampedHCl - clampedRet).toFixed(4)) : 0;
  }

  if (next.vapor_glaze_mode === "salt") {
    if (!(next.salting_hours > 0)) {
      next.salting_hours =
        next.input.salting_window_hours > 0
          ? next.input.salting_window_hours
          : Math.min(3.0, next.firing_duration_hours || 10);
    }
    if (next.firing_duration_hours > 0 && next.salting_hours > next.firing_duration_hours) {
      next.salting_hours = next.firing_duration_hours;
    }
    if (next.salting_hours > 48) {
      next.salting_hours = 48;
    }
    if (!(next.input.salt_rate_lbs_per_hr > 0)) {
      if (next.input.total_salt_lbs > 0 && next.salting_hours > 0) {
        next.input.salt_rate_lbs_per_hr = Number(
          (next.input.total_salt_lbs / next.salting_hours).toFixed(4)
        );
      } else if (
        next.input.salt_charge_mass_lbs > 0 &&
        next.input.salt_charge_interval_min > 0
      ) {
        next.input.salt_rate_lbs_per_hr = Number(
          ((next.input.salt_charge_mass_lbs * 60) / next.input.salt_charge_interval_min).toFixed(4)
        );
      } else {
        next.input.salt_rate_lbs_per_hr = 2.0;
      }
    }
    next.input.salting_window_hours = next.salting_hours;
    next.input.total_salt_lbs = Number(
      (next.input.salt_rate_lbs_per_hr * next.salting_hours).toFixed(4)
    );
    if (next.input.salt_charge_interval_min > 0) {
      next.input.salt_charge_mass_lbs = Number(
        ((next.input.salt_rate_lbs_per_hr * next.input.salt_charge_interval_min) / 60).toFixed(4)
      );
    } else {
      next.input.salt_charge_interval_min = 0;
      next.input.salt_charge_mass_lbs = 0;
    }
    if (next.input.fuel_type === "wood") next.input.fuel_type = "wood_salt";
    if (next.input.fuel_type === "gas") next.input.fuel_type = "gas_salt";
    if (next.input.fuel_type === "coal") next.input.fuel_type = "coal_salt";
    if (next.input.fuel_type === "peat") next.input.fuel_type = "peat_salt";
    if (next.input.fuel_type === "biomass_ag") next.input.fuel_type = "biomass_ag_salt";
  } else {
    next.salting_hours = 0;
    next.input.salt_rate_lbs_per_hr = 0;
    next.input.total_salt_lbs = 0;
    next.input.salting_window_hours = 0;
    next.input.salt_charge_mass_lbs = 0;
    next.input.salt_charge_interval_min = 0;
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

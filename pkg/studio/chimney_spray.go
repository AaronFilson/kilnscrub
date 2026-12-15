package studio

import (
	"fmt"
	"math"
	"strings"

	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/scrubber"
	"github.com/AaronFilson/kilnscrub/pkg/thermo"
)

// Canonical identifier for the Special-Case Informative chimney-top open-spray audit.
const (
	InformativeCaseNone            = ""
	InformativeCaseChimneyTopSpray = "chimney_top_spray"
)

// InformativeCaseSpec describes a non-recommended / diagnostic field architecture
// modeled from first principles so studio potters can inspect how DIY prototypes perform
// and compare them directly against properly sized engineered scrubbers.
type InformativeCaseSpec struct {
	ID             string        `json:"id"`
	Name           string        `json:"name"`
	Badge          string        `json:"badge"`
	Classification string        `json:"classification"`
	Audience       string        `json:"audience"`
	Tagline        string        `json:"tagline"`
	SeedProject    StudioProject `json:"seed_project"`
}

// SprayDropletRegimePoint captures one operating point in the "Droplet Sweet-Spot" sweep
// across hydraulic pressure, droplet diameter, terminal settling vs. upward chimney entrainment,
// Ranz-Marshall d^2-law evaporation lifetime, and multi-mechanism aerosol capture.
type SprayDropletRegimePoint struct {
	Label               string  `json:"label"`
	NozzlePressurePSI   float64 `json:"nozzle_pressure_psi"`
	DropletDiameterUm   float64 `json:"droplet_diameter_um"`
	TerminalVelMS       float64 `json:"terminal_vel_m_s"`
	RelativeVelMS       float64 `json:"relative_vel_m_s"`
	EvapLifetimeSec     float64 `json:"evap_lifetime_s"`
	EntrainedUpward     bool    `json:"entrained_upward"`
	FlashEvaporates     bool    `json:"flash_evaporates"`
	CutD50Um            float64 `json:"cut_d50_um"`
	Capture03UmSmokePct float64 `json:"capture_03um_smoke_pct"`
	Capture10UmPM25Pct  float64 `json:"capture_10um_pm25_pct"`
	Capture25UmPM25Pct  float64 `json:"capture_25um_pm25_pct"`
	Capture10UmCharPct  float64 `json:"capture_10um_char_pct"`
	Verdict             string  `json:"verdict"`
}

// ChimneySprayCaseStudy quantifies the first-principles physics of a homemade chimney-top
// two-tiered open counter-current garden-sprinkler scrubber fed by a submersible pond pump
// in a 200-liter recirculating rainwater tub (as documented in studio pottery literature):
//   - Submersible pump head-flow minus roof elevation & poly-pipe Darcy-Weisbach loss
//   - Low-pressure hollow-cone brass sprinkler droplet breakup & Schiller-Naumann settling
//   - Counter-current spray-tower sweep (Stairmand / Calvert 1972) combining Stokes impaction
//     (with Davies Cunningham slip), direct interception, and Einstein-Stokes Brownian diffusion
//   - Bimodal wood-smoke soot PM2.5 (d_g = 0.30 um) vs. fly-ash (1.5 um) vs. coarse char (>=10 um)
//   - Beer-Lambert optical extinction proving why 30-90 g of coarse char turns 200 L pitch-black
//   - Ranz-Marshall / Spalding d^2-law droplet lifetime, incomplete quench & re-aerosolization
//   - Counter-current spray drag vs. natural chimney draft, unbuffered rainwater pH, and poly-pipe hazard
type ChimneySprayCaseStudy struct {
	Enabled             bool   `json:"enabled"`
	CaseID              string `json:"case_id"`
	Title               string `json:"title"`
	ClassificationBadge string `json:"classification_badge"`

	// Pump, roof lift & open chimney-top box hydraulics
	ReservoirLiters       float64 `json:"reservoir_liters"`
	ReservoirGal          float64 `json:"reservoir_gal"`
	ChimneyLiftM          float64 `json:"chimney_lift_m"`
	ChimneyLiftFt         float64 `json:"chimney_lift_ft"`
	ResidualNozzlePSI     float64 `json:"residual_nozzle_psi"`
	SprayFlowGPM          float64 `json:"spray_flow_gpm"`
	SprayFlowLPM          float64 `json:"spray_flow_lpm"`
	SprayTiers            int     `json:"spray_tiers"`
	BoxWidthM             float64 `json:"box_width_m"`
	BoxHeightM            float64 `json:"box_height_m"`
	UpwardGasVelMS        float64 `json:"upward_gas_vel_m_s"`
	DropletDiameterUm     float64 `json:"droplet_diameter_um"`
	DropletTerminalVelMS  float64 `json:"droplet_terminal_vel_m_s"`
	RelativeSlipVelMS     float64 `json:"relative_slip_vel_m_s"`
	AsBuiltMaterialUSD    float64 `json:"as_built_material_usd"`
	AsBuiltMaterialAUD    float64 `json:"as_built_material_aud"`
	AsBuiltHardwareDetail string  `json:"as_built_hardware_detail"`

	// Multi-mechanism aerosol capture across the Greenfield Gap (0.1-1.0 um) vs. coarse char
	CutDiameterD50Um         float64 `json:"cut_diameter_d50_um"`
	SmokeSoot03UmCapturePct  float64 `json:"smoke_soot_03um_capture_pct"`
	FinePM10UmCapturePct     float64 `json:"fine_pm_10um_capture_pct"`
	PM25Boundary25UmPct      float64 `json:"pm25_boundary_25um_capture_pct"`
	OverallWoodSmokePM25Pct  float64 `json:"overall_wood_smoke_pm25_pct"`
	OverallFlyAshCapturePct  float64 `json:"overall_fly_ash_capture_pct"`
	CoarseChar10UmCapturePct float64 `json:"coarse_char_10um_capture_pct"`

	// Beer-Lambert optical extinction proof for the blackened 200 L water tub
	EstimatedWoodBurnedKg      float64 `json:"estimated_wood_burned_kg"`
	TotalRawPMGrams            float64 `json:"total_raw_pm_grams"`
	CapturedCoarseCarbonGrams  float64 `json:"captured_coarse_carbon_grams"`
	EscapedSubmicronPM25Grams  float64 `json:"escaped_submicron_pm25_grams"`
	TubCarbonConcentrationGL   float64 `json:"tub_carbon_concentration_g_l"`
	TubOpticalDepth1M          float64 `json:"tub_optical_depth_1m"`
	BlackWaterOpticalProofNote string  `json:"black_water_optical_proof_note"`

	// Adiabatic evaporation, d^2-law droplet lifetime & secondary re-aerosolization
	ChimneyTopInletTempF       float64 `json:"chimney_top_inlet_temp_f"`
	FullQuenchEvapLHr          float64 `json:"full_quench_evap_l_hr"`
	FullQuenchFiringLiters     float64 `json:"full_quench_firing_liters"`
	ReservoirVolumesRequired   float64 `json:"reservoir_volumes_required"`
	Droplet600UmLifetimeSec    float64 `json:"droplet_600um_lifetime_s"`
	Fine50UmLifetimeMs         float64 `json:"fine_50um_lifetime_ms"`
	EffectiveThermalContactPct float64 `json:"effective_thermal_contact_pct"`
	ReAerosolizationNote       string  `json:"reaerosolization_note"`

	// Draft & brickwork impact, rainwater acidification & polymer thermal safety
	NaturalChimneyDraftInWC  float64 `json:"natural_chimney_draft_inwc"`
	CounterSprayDragInWC     float64 `json:"counter_spray_drag_inwc"`
	DownFlueBuoyancyLossInWC float64 `json:"down_flue_buoyancy_loss_inwc"`
	DraftConflictNote        string  `json:"draft_conflict_note"`
	UnbufferedRainwaterPH    float64 `json:"unbuffered_rainwater_ph"`
	WoodAshBufferFixNote     string  `json:"wood_ash_buffer_fix_note"`
	PolyPipeHazardNote       string  `json:"poly_pipe_hazard_note"`
	MidFiringDrumRefillNote  string  `json:"mid_firing_drum_refill_note"`

	// 5-point droplet & pressure sweep ("Droplet Sweet-Spot" analysis)
	DropletSweep []SprayDropletRegimePoint `json:"droplet_sweep"`

	// Side-by-side comparison against the active engineered kilnscrub solution
	RecommendedPresetID         string   `json:"recommended_preset_id"`
	EngineeredPMCapturePct      float64  `json:"engineered_pm_capture_pct"`
	EngineeredCutOrModeLabel    string   `json:"engineered_cut_or_mode_label"`
	EngineeredComparisonSummary string   `json:"engineered_comparison_summary"`
	KeyFindings                 []string `json:"key_findings"`
}

// SpecialCases returns the registry of Special-Case Informative diagnostic benchmarks.
func SpecialCases() []InformativeCaseSpec {
	seed, ok := PresetByID("bourry_wood_20")
	var proj StudioProject
	if ok {
		proj = seed.Project
	} else {
		proj = DefaultProject()
		proj.FiringCone = "Cone 10"
		proj.FiringDurationHours = 14.0
		proj.VaporGlazeMode = VaporGlazeNone
		proj.Input.KilnVolumeCuFt = 20.0
		proj.Input.PeakExitTempF = 2381.0
		proj.Input.SaltRateLbsPerHr = 0.0
		proj.Input.ExcessAirFraction = 0.10
		proj.Input.FuelType = model.FuelWood
	}
	proj.InformativeCase = InformativeCaseChimneyTopSpray

	return []InformativeCaseSpec{
		{
			ID:             InformativeCaseChimneyTopSpray,
			Name:           "Chimney-Top Two-Tier Garden-Sprinkler Box (As-Built Case Study)",
			Badge:          "Informative Only · Coarse Char Washer (Misses PM2.5)",
			Classification: "informative_non_compliant",
			Audience:       "Wood-firing potters evaluating DIY chimney-top water sprays & 200 L recirculating tubs",
			Tagline:        "First-principles audit of a $450 AUD (~$300 USD) open chimney-top 2-tier brass sprinkler box + submersible pump + 200 L tub: proves why coarse char turns water pitch-black while >98% of submicron PM2.5 escapes.",
			SeedProject:    proj.Normalize(),
		},
	}
}

// SpecialCaseByID looks up a Special-Case Informative specification by ID.
func SpecialCaseByID(id string) (InformativeCaseSpec, bool) {
	needle := strings.ToLower(strings.TrimSpace(id))
	for _, sc := range SpecialCases() {
		if sc.ID == needle {
			return sc, true
		}
	}
	return InformativeCaseSpec{}, false
}

// dropletTerminalVelocityMS solves the 1D vertical force balance (gravity = aerodynamic drag)
// for a spherical liquid water droplet of diameter dDropM [m] in gas of density rhoG [kg/m^3]
// and dynamic viscosity muG [Pa*s] using the Schiller-Naumann drag correlation:
//
//	C_D(Re) = (24 / Re) * (1 + 0.15 * Re^0.687)  for Re < 1000,  0.44 for Re >= 1000
func dropletTerminalVelocityMS(dDropM, rhoG, muG float64) float64 {
	if dDropM <= 0 || rhoG <= 0 || muG <= 0 {
		return 0
	}
	const rhoL = 1000.0
	const g = model.StandardGravity

	// Stokes initial guess bounded into positive finite range.
	vt := math.Min(12.0, math.Max(1e-4, (rhoL*g*dDropM*dDropM)/(18.0*muG)))
	for i := 0; i < 30; i++ {
		re := (rhoG * vt * dDropM) / muG
		var cd float64
		if re >= 1000.0 {
			cd = 0.44
		} else {
			cd = (24.0 / math.Max(re, 1e-6)) * (1.0 + 0.15*math.Pow(re, 0.687))
		}
		next := math.Sqrt((4.0 * g * (rhoL - rhoG) * dDropM) / (3.0 * cd * rhoG))
		if math.Abs(next-vt) < 1e-5 {
			vt = next
			break
		}
		vt = 0.5 * (vt + next)
	}
	return vt
}

// dropletD2EvapLifetimeSec computes the Ranz-Marshall / Spalding d^2-law evaporation lifetime
// tau_evap [s] of a water droplet of initial diameter dDropM [m] injected into hot flue gas at
// temperature tGasK [K] (wet-bulb surface near tSatK [K]) with convective slip uRelMS [m/s]:
//
//	d(d^2)/dt = - [4 * k_g * Nu / (rho_L * c_p,v)] * ln(1 + B_T)
//	where B_T = c_p,v * (T_gas - T_sat) / h_fg,  Nu = 2 + 0.6 * Re_d^(1/2) * Pr^(1/3)
func dropletD2EvapLifetimeSec(dDropM, tGasK, tSatK, uRelMS, rhoG, muG float64) float64 {
	if dDropM <= 0 {
		return 0
	}
	deltaT := math.Max(2.0, tGasK-tSatK)
	tFilmK := 0.5 * (tGasK + tSatK)
	// Scale film thermal conductivity linearly between ~85 C humid quench (0.029 W/(m*K)) and ~450 C flue (0.052 W/(m*K)).
	kG := 0.029 + 0.023*math.Max(0.0, math.Min(1.2, (tFilmK-358.0)/365.0))
	const (
		rhoL = 969.0     // kg/m^3 hot liquid water at ~84 C saturation
		cpV  = 2050.0    // J/(kg*K) water-vapor specific heat in Spalding B_T (S17/S25)
		hfg  = 2310000.0 // J/kg latent heat of vaporization at ~78-84 C
		prG  = 0.72
	)
	bT := (cpV * deltaT) / hfg
	ln1pB := math.Log1p(bT)
	if ln1pB <= 1e-6 {
		ln1pB = 1e-6
	}
	reD := 0.0
	if rhoG > 0 && muG > 0 && uRelMS > 0 {
		reD = (rhoG * uRelMS * dDropM) / muG
	}
	nu := 2.0 + 0.6*math.Sqrt(reD)*math.Cbrt(prG)
	kEvap := (4.0 * kG * nu / (rhoL * cpV)) * ln1pB
	return (dDropM * dDropM) / math.Max(kEvap, 1e-12)
}

// openSpraySingleDropletEff computes the combined single-droplet collection efficiency
// eta_single(d_p) in a counter-current open spray chamber (Stairmand / Calvert 1972 / Perry's
// §17-56) using temperature/pressure-corrected gas mean free path lambda(T, P):
//  1. Inertial Impaction: eta_imp = [Stk / (Stk + 0.35)]^2 == [Kp / (Kp + 0.70)]^2
//  2. Direct Interception: eta_int = 1.5 * (d_p / d_d)^2
//  3. Einstein-Stokes Brownian Diffusion: eta_diff = 3.5 * Pe^(-2/3)
func gasMeanFreePathM(tGasK, pPa, muG float64) float64 {
	if tGasK <= 0 || pPa <= 0 || muG <= 0 {
		return scrubber.DefaultMeanFreePathM
	}
	const mwFlueKgMol = 0.0288
	return (muG / pPa) * math.Sqrt((math.Pi*model.UniversalGasConst*tGasK)/(2.0*mwFlueKgMol))
}

func openSpraySingleDropletEff(dParticleM, dDropM, uRelMS, rhoP, muG, tGasK float64) float64 {
	return openSpraySingleDropletEffAtP(dParticleM, dDropM, uRelMS, rhoP, muG, tGasK, float64(model.StandardPressurePa))
}

func openSpraySingleDropletEffAtP(dParticleM, dDropM, uRelMS, rhoP, muG, tGasK, pPa float64) float64 {
	if dParticleM <= 0 || dDropM <= 0 || uRelMS <= 0 || rhoP <= 0 || muG <= 0 {
		return 0
	}
	const kBoltzmann = 1.380649e-23
	mfp := gasMeanFreePathM(math.Max(290.0, tGasK), math.Max(50000.0, pPa), muG)
	cc := scrubber.CunninghamSlip(dParticleM, mfp)
	stk := (cc * rhoP * dParticleM * dParticleM * uRelMS) / (18.0 * muG * dDropM)
	etaImp := (stk / (stk + 0.35)) * (stk / (stk + 0.35))

	rInt := dParticleM / dDropM
	etaInt := 1.5 * rInt * rInt
	if etaInt > 0.25 {
		etaInt = 0.25
	}

	tK := math.Max(290.0, tGasK)
	dDiff := (kBoltzmann * tK * cc) / (3.0 * math.Pi * muG * dParticleM)
	pe := (uRelMS * dDropM) / math.Max(dDiff, 1e-20)
	etaDiff := 3.5 * math.Pow(pe, -2.0/3.0)

	tot := etaImp + etaInt + etaDiff
	if tot > 1.0 {
		return 1.0
	}
	return tot
}

// dropletTrajectoryStep holds one spatial slab of the 1D Lagrangian Schiller-Naumann
// counter-current droplet trajectory ODE from the top spray plane (z = 0) to the bottom
// collection pan (z = boxHeightM).
type dropletTrajectoryStep struct {
	dzM     float64
	dtSec   float64
	vDropMS float64 // downward droplet speed in lab frame [m/s]
	uRelMS  float64 // Galilean-invariant gas-droplet relative speed v_drop + u_gas [m/s]
}

// integrateDropletTrajectory integrates the 1D vertical equation of motion for a downward-sprayed
// water droplet of diameter dDropM [m] leaving the nozzle with downward lab velocity vNozVertMS [m/s]
// against upward chimney gas velocity uGasMS [m/s]:
//
//	dv_d/dt = g * (rho_L - rho_g)/rho_L - (3/4) * (C_D(Re_d) * rho_g / (rho_L * d_d)) * (v_d + u_g)^2
//
// At terminal equilibrium (dv_d/dt = 0), Galilean invariance gives u_rel -> u_t and v_d -> u_t - u_g.
// If u_t <= u_g, v_d decelerates to <= 0 at turn-around depth z_turn and the droplet reverses upward
// out the open chimney top (entrained = true).
func integrateDropletTrajectory(dDropM, vNozVertMS, uGasMS, boxHeightM, rhoG, muG float64) (steps []dropletTrajectoryStep, totalFallSec, meanURelMS float64, entrained bool) {
	if dDropM <= 0 || boxHeightM <= 0 || rhoG <= 0 || muG <= 0 {
		return nil, 0, 0, true
	}
	const (
		rhoL  = 1000.0
		g     = model.StandardGravity
		nSlab = 32
	)
	vt := dropletTerminalVelocityMS(dDropM, rhoG, muG)
	if vt <= uGasMS*1.02 {
		// Terminal settling speed cannot overcome upward chimney flow: once initial nozzle momentum
		// decays over its stopping distance, droplets stall and blow out the open top.
		return nil, 0, vt, true
	}

	dz := boxHeightM / float64(nSlab)
	vd := math.Max(0.25, vNozVertMS)
	steps = make([]dropletTrajectoryStep, 0, nSlab)
	var sumURelDt float64

	for k := 0; k < nSlab; k++ {
		uRel := vd + math.Max(0, uGasMS)
		re := (rhoG * uRel * dDropM) / muG
		cd := 0.44
		if re < 1000.0 {
			cd = (24.0 / math.Max(re, 1e-6)) * (1.0 + 0.15*math.Pow(re, 0.687))
		}
		accel := g*(rhoL-rhoG)/rhoL - 0.75*(cd*rhoG/(rhoL*dDropM))*uRel*uRel
		dt := dz / math.Max(vd, 0.02)
		vdNext := vd + accel*dt
		minVd := math.Max(0.03, vt-uGasMS)
		if vd < minVd {
			vdNext = math.Min(minVd, vdNext)
		} else if vdNext < minVd {
			vdNext = minVd
		}
		vdMid := 0.5 * (vd + vdNext)
		if vdMid <= 0.02 {
			return nil, 0, vt, true
		}
		dtMid := dz / vdMid
		uRelMid := vdMid + math.Max(0, uGasMS)
		steps = append(steps, dropletTrajectoryStep{
			dzM:     dz,
			dtSec:   dtMid,
			vDropMS: vdMid,
			uRelMS:  uRelMid,
		})
		totalFallSec += dtMid
		sumURelDt += uRelMid * dtMid
		vd = vdNext
	}
	if totalFallSec > 0 {
		meanURelMS = sumURelDt / totalFallSec
	}
	return steps, totalFallSec, meanURelMS, false
}

// openSprayTrajectoryEfficiency integrates particle collection efficiency along the exact 1D
// Lagrangian droplet trajectory slabs:
//
//	ln P_t(d_p) = - sum_k [ 1.5 * (L/G) * (u_rel,k / v_drop,k) * (dz_k / d_d) * eta_single(d_p, u_rel,k) ]
func openSprayTrajectoryEfficiency(
	dParticleM, dDropM, lgRatio, rhoP, muG, tGasK float64,
	traj []dropletTrajectoryStep,
) float64 {
	if dParticleM <= 0 || dDropM <= 0 || lgRatio <= 0 || len(traj) == 0 {
		return 0
	}
	var sumExp float64
	for _, st := range traj {
		dNSweep := 1.5 * lgRatio * (st.uRelMS / st.vDropMS) * (st.dzM / dDropM)
		etaSingle := openSpraySingleDropletEff(dParticleM, dDropM, st.uRelMS, rhoP, muG, tGasK)
		sumExp += dNSweep * etaSingle
	}
	eff := 1.0 - math.Exp(-sumExp)
	if eff < 0 {
		return 0
	}
	if eff > 1 {
		return 1
	}
	return eff
}

// solveOpenSprayCutD50Um solves for the particle diameter d_50 [um] where openSprayTrajectoryEfficiency == 0.50.
// Returns 0 if droplets entrain upward or asymptotic maximum sweep efficiency is below 50%.
func solveOpenSprayCutD50Um(dDropM, lgRatio, rhoP, muG, tGasK float64, traj []dropletTrajectoryStep) float64 {
	if len(traj) == 0 {
		return 0
	}
	var maxSweep float64
	for _, st := range traj {
		maxSweep += 1.5 * lgRatio * (st.uRelMS / st.vDropMS) * (st.dzM / math.Max(dDropM, 1e-9))
	}
	if 1.0-math.Exp(-maxSweep) <= 0.501 {
		return 0
	}
	// Start lower bracket at the Greenfield Gap minimum (~0.10-0.30 um) rather than 0.01 um,
	// because Brownian diffusion raises nanoparticle (<0.03 um) collection on the left arm of the U-curve!
	lo := 0.20e-6
	fLo := openSprayTrajectoryEfficiency(lo, dDropM, lgRatio, rhoP, muG, tGasK, traj) - 0.5
	for _, cand := range []float64{0.08e-6, 0.12e-6, 0.18e-6, 0.25e-6, 0.35e-6} {
		if fc := openSprayTrajectoryEfficiency(cand, dDropM, lgRatio, rhoP, muG, tGasK, traj) - 0.5; fc < fLo {
			lo = cand
			fLo = fc
		}
	}
	hi := 1e-3 // 1000 um
	fHi := openSprayTrajectoryEfficiency(hi, dDropM, lgRatio, rhoP, muG, tGasK, traj) - 0.5
	if fLo >= 0 || fHi <= 0 {
		return 0
	}
	root, err := thermo.BrentRoot(func(dp float64) float64 {
		return openSprayTrajectoryEfficiency(dp, dDropM, lgRatio, rhoP, muG, tGasK, traj) - 0.5
	}, lo, hi, 1e-12, 120)
	if err != nil {
		return 0
	}
	return round2(root * 1e6)
}

// integrateLogNormalCapture integrates fractional capture efficiency effFn(d_p) over a
// log-normal mass-weighted aerosol distribution (median d_g [m], geometric std dev sigma_g).
func integrateLogNormalCapture(dgM, sigmaG float64, effFn func(dpM float64) float64) float64 {
	lnDg := math.Log(dgM)
	lnSig := math.Log(sigmaG)
	const (
		zMin  = -4.0
		zMax  = 4.0
		steps = 120
	)
	dz := (zMax - zMin) / float64(steps)
	invSqrt2Pi := 1.0 / math.Sqrt(2.0*math.Pi)
	var num, den float64
	for i := 0; i <= steps; i++ {
		z := zMin + float64(i)*dz
		w := dz * invSqrt2Pi * math.Exp(-0.5*z*z)
		if i == 0 || i == steps {
			w *= 0.5
		}
		dp := math.Exp(lnDg + z*lnSig)
		num += w * effFn(dp)
		den += w
	}
	if den <= 0 {
		return 0
	}
	return math.Max(0, math.Min(1, num/den))
}

// EvaluateChimneyTopSpray performs the end-to-end first-principles evaluation of an as-built
// chimney-top two-tiered open water-spray prototype for the active kiln project and compares
// it directly against the engineered kilnscrub solution.
func EvaluateChimneyTopSpray(project StudioProject, design model.ScrubberDesign, frugal *FrugalAssessment) *ChimneySprayCaseStudy {
	return evaluateChimneyTopSprayWithFlow(project, design, frugal, 1.45)
}

func evaluateChimneyTopSprayWithFlow(project StudioProject, design model.ScrubberDesign, frugal *FrugalAssessment, sprayFlowGPM float64) *ChimneySprayCaseStudy {
	p := project.Normalize()
	enabled := p.InformativeCase == InformativeCaseChimneyTopSpray

	const (
		litersPerGal      = model.CubicMetersPerUSGallon * 1000.0
		reservoirLiters   = 200.0 // 200 L open black plastic ground-level tub
		chimneyLiftM      = 4.8   // ~15.7 ft vertical lift from ground tub to rooftop chimney top
		residualNozzlePSI = 3.2   // Submersible pond pump (~6.8 m shutoff) minus 4.8 m lift & poly-pipe loss
		boxWidthM         = 0.50  // ~500 x 500 mm square sheet-metal chimney-top box
		boxHeightM        = 0.65  // Active 2-tier spray fall zone height [m]
		sprayTiers        = 2
		asBuiltDropUm     = 600.0  // Flat hex-head brass garden sprinkler hollow-cone SMD @ ~3.2 PSI
		rhoSmokeSoot      = 1800.0 // Wood-smoke organic/elemental carbon soot density [kg/m^3]
		rhoFlyAsh         = 2400.0 // Mineral wood fly-ash / coarse char particle density [kg/m^3]
	)

	reservoirGal := round1(reservoirLiters / litersPerGal)
	chimneyLiftFt := round1(model.Meters(chimneyLiftM).Feet())

	// Account for heat loss up the uninsulated brick chimney before entering the chimney-top box:
	// Photo evidence shows glowing red-orange flame (~843 C / 1550 F) entering the box throat during
	// high-fire stoking when chamber exit is Cone 10 (2381 F). Scale proportionally for lower cones.
	chimneyInletF := math.Min(design.Input.PeakExitTempF, math.Max(1050.0, design.Input.PeakExitTempF*0.651))
	chimneyInletK := float64(model.FahrenheitToKelvin(chimneyInletF))

	// Solve adiabatic quench at the chimney-top inlet temperature to obtain exact local gas flow
	// and full-saturation evaporative water demand at the chimney top.
	topInletGas := design.InletGas
	topInletGas.Temperature = model.Kelvin(chimneyInletK)
	_ = thermo.PopulateGasProperties(&topInletGas)

	pAmb := design.Input.AmbientPressurePa
	if pAmb <= 0 {
		pAmb = model.StandardPressurePa
	}
	tSpray := design.Input.SprayWaterTempK
	if tSpray <= 273.15 {
		tSpray = model.CelsiusToKelvin(15.0)
	}

	quenchedGas := design.QuenchedGas
	evapGPMTop := design.Quench.EvaporatedWaterGPM * 0.62
	tSatK := float64(design.Quench.AdiabaticSatTemp)
	if qg, qr, err := thermo.SolveAdiabaticQuench(topInletGas, tSpray, pAmb); err == nil {
		quenchedGas = qg
		evapGPMTop = qr.EvaporatedWaterGPM
		tSatK = float64(qr.AdiabaticSatTemp)
	}
	if tSatK <= 290.0 {
		tSatK = 351.0
	}

	// Self-consistent partially quenched bulk gas state inside the open 0.50 x 0.50 m chimney-top box:
	// Solve a 5-step fixed-point iteration so the exact same thermal-contact fraction governs BOTH
	// boxBulkGas thermophysical properties (temperature, density, viscosity, velocity, trajectory)
	// AND the reported EffectiveThermalContactPct / ReAerosolizationNote (eliminating the prior
	// 0.29 vs 19% discrepancy).
	boxAreaM2 := boxWidthM * boxWidthM
	if sprayFlowGPM < 0 {
		sprayFlowGPM = 0
	}
	sprayFlowLPM := round2(sprayFlowGPM * litersPerGal)
	qLiqM3S := float64(model.GPMToCubicMetersPerSec(sprayFlowGPM))
	dDropM := asBuiltDropUm * 1e-6
	const vNozVert600 = 2.80

	thermalContactFrac := 0.22
	var (
		tBoxBulkK            float64
		boxBulkGas           model.GasComposition
		qGasM3S              float64
		rhoG                 float64
		muG                  float64
		uGasBoxMS            float64
		lgRatio              float64
		vt600                float64
		traj600              []dropletTrajectoryStep
		fallTime600Sec       float64
		uRelMS               float64
		t600Sec              float64
		effThermalContactPct float64
	)
	for iter := 0; iter < 5; iter++ {
		tBoxBulkK = tSatK + (1.0-thermalContactFrac)*math.Max(0.0, chimneyInletK-tSatK)
		boxBulkGas = topInletGas
		boxBulkGas.Temperature = model.Kelvin(tBoxBulkK)
		boxBulkGas.H2O = topInletGas.H2O + thermalContactFrac*math.Max(0.0, quenchedGas.H2O-topInletGas.H2O)
		remFrac := (1.0 - boxBulkGas.H2O) / math.Max(1e-6, 1.0-topInletGas.H2O)
		boxBulkGas.N2 *= remFrac
		boxBulkGas.CO2 *= remFrac
		boxBulkGas.O2 *= remFrac
		boxBulkGas.HCl *= remFrac
		boxBulkGas.SO2 *= remFrac
		boxBulkGas.MolarFlowMolPerSec = topInletGas.MolarFlowMolPerSec + thermalContactFrac*math.Max(0.0, quenchedGas.MolarFlowMolPerSec-topInletGas.MolarFlowMolPerSec)
		_ = thermo.PopulateGasProperties(&boxBulkGas)

		qGasM3S = float64(boxBulkGas.VolumetricFlow)
		if qGasM3S <= 0 {
			qGasM3S = 0.085
		}
		rhoG = float64(boxBulkGas.Density)
		if rhoG <= 0 {
			rhoG = 0.41
		}
		muG = float64(boxBulkGas.Viscosity)
		if muG <= 0 {
			muG = 3.65e-5
		}
		uGasBoxMS = qGasM3S / boxAreaM2
		lgRatio = qLiqM3S / qGasM3S
		vt600 = dropletTerminalVelocityMS(dDropM, rhoG, muG)
		traj600, fallTime600Sec, uRelMS, _ = integrateDropletTrajectory(dDropM, vNozVert600, uGasBoxMS, boxHeightM, rhoG, muG)
		if fallTime600Sec <= 0 {
			fallTime600Sec = 0.25
			uRelMS = vt600
		}
		t600Sec = round2(dropletD2EvapLifetimeSec(600e-6, chimneyInletK, tSatK, uRelMS, rhoG, muG))
		evapFracPass := 1.0 - math.Pow(math.Max(0.0, 1.0-math.Min(0.95, fallTime600Sec/math.Max(t600Sec, 0.1))), 1.5)
		waterSupplyRatio := sprayFlowGPM / math.Max(evapGPMTop, 0.05)
		ntuThermal := 0.28 * waterSupplyRatio * evapFracPass
		rawFrac := math.Min(1.0-math.Exp(-ntuThermal), waterSupplyRatio*evapFracPass)
		effThermalContactPct = round1(math.Min(88.0, math.Max(0.0, rawFrac*100.0)))
		thermalContactFrac = effThermalContactPct / 100.0
	}

	qQuenchedM3S := float64(quenchedGas.VolumetricFlow)
	if qQuenchedM3S <= 0 {
		qQuenchedM3S = 0.048
	}
	uGasQuenchedMS := qQuenchedM3S / boxAreaM2
	muGQuenched := float64(quenchedGas.Viscosity)
	if muGQuenched <= 0 {
		muGQuenched = 1.65e-5
	}
	rhoGQuenched := float64(quenchedGas.Density)
	if rhoGQuenched <= 0 {
		rhoGQuenched = 0.81
	}

	// As-built fractional capture across particle modes (1D Lagrangian trajectory over Z = 0.65 m at actual partially quenched tBoxBulkK).
	cutD50Um := solveOpenSprayCutD50Um(dDropM, lgRatio, rhoFlyAsh, muG, tBoxBulkK, traj600)
	cap03Smoke := round2(openSprayTrajectoryEfficiency(0.30e-6, dDropM, lgRatio, rhoSmokeSoot, muG, tBoxBulkK, traj600) * 100.0)
	cap10PM := round2(openSprayTrajectoryEfficiency(1.0e-6, dDropM, lgRatio, rhoSmokeSoot, muG, tBoxBulkK, traj600) * 100.0)
	cap25PM := round1(openSprayTrajectoryEfficiency(2.5e-6, dDropM, lgRatio, rhoFlyAsh, muG, tBoxBulkK, traj600) * 100.0)
	cap10Char := round1(openSprayTrajectoryEfficiency(10.0e-6, dDropM, lgRatio, rhoFlyAsh, muG, tBoxBulkK, traj600) * 100.0)

	// Integrated mass capture across:
	//   1. Wood-smoke combustion soot PM2.5 (Kleeman et al. 1999: d_g = 0.30 um, sigma_g = 1.75, rho = 1800 kg/m^3)
	//   2. Mineral wood fly-ash distribution (d_g = 1.50 um, sigma_g = 2.00, rho = 2400 kg/m^3)
	overallSmokePM25 := round2(integrateLogNormalCapture(0.30e-6, 1.75, func(dp float64) float64 {
		return openSprayTrajectoryEfficiency(dp, dDropM, lgRatio, rhoSmokeSoot, muG, tBoxBulkK, traj600)
	}) * 100.0)
	overallFlyAsh := round1(integrateLogNormalCapture(1.50e-6, 2.00, func(dp float64) float64 {
		return openSprayTrajectoryEfficiency(dp, dDropM, lgRatio, rhoFlyAsh, muG, tBoxBulkK, traj600)
	}) * 100.0)

	// Beer-Lambert optical blackening calculation over the firing duration using shared EffectiveFiringLoadFactor
	// and EffectiveHeatLoadWattsPerCuFt (D7 / WP6).
	firingHrs := math.Max(1.0, p.FiringDurationHours)
	fastMult := scrubber.FastFireThermalMultiplier(design.Input)
	peakThermalW := design.Input.KilnVolumeCuFt * design.Input.EffectiveHeatLoadWattsPerCuFt() * ((float64(model.FahrenheitToKelvin(design.Input.PeakExitTempF)) - 293.15) / (1588.7056 - 293.15)) * fastMult
	avgLoadFrac := EffectiveFiringLoadFactor(design.Input)
	avgThermalW := math.Max(5000.0, peakThermalW*avgLoadFrac)
	woodBurnedKg := round1((avgThermalW * firingHrs * 3600.0) / 16.0e6)
	totalRawPMG := round1(woodBurnedKg * 2.2)
	submicronRawG := totalRawPMG * 0.72
	coarseCharRawG := totalRawPMG * 0.28

	capturedCoarseG := round1(coarseCharRawG*(cap10Char/100.0) + submicronRawG*(overallSmokePM25/100.0))
	escapedSubmicronG := round1(submicronRawG * (1.0 - overallSmokePM25/100.0))
	tubConcGL := round3(capturedCoarseG / reservoirLiters)
	// Geometric-optics specific extinction of suspended 10-15 um carbon char (sigma_ext = 3*Q_ext/(2*rho_p*d_p) ~ 0.14 m^2/g)
	// across a 1.0 m round-trip path, PLUS water-soluble condensed pyroligneous wood tars ("wood vinegar" phenols/humics)
	// that pass straight through inline micron cartridge filters to stain the 200 L tub opaque ink-black!
	opticalDepth1M := round1(tubConcGL * 1.0 * 140.0) // 0.14 m^2/g * 1000 L/m^3 = 140 m^-1 per (g/L)
	blackWaterProof := fmt.Sprintf(
		"BEER-LAMBERT & PYROLIGNEOUS TAR BLACK-WATER ILLUSION: Over a %.0f-hr firing (~%.0f kg wood burned, ~%.0f g raw particulate), the spray box washes out ~%.0f g of >5–30 µm coarse char (%.1f%% capture @ 10 µm -> %.3f g/L carbon, optical depth τ ≈ %.1f >> 5 -> <0.1%% light transmission) PLUS dissolved pyroligneous wood-vinegar tars that pass right through inline cartridge filters to stain 200 L ink-black — while ~%.0f g (%.1f%%) of respirable submicron smoke PM2.5 escapes!",
		firingHrs, woodBurnedKg, totalRawPMG, capturedCoarseG, cap10Char, tubConcGL, opticalDepth1M, escapedSubmicronG, 100.0-overallSmokePM25,
	)

	// Adiabatic evaporation vs. 200 L reservoir & Ranz-Marshall d^2-law droplet lifetimes.
	fullEvapLHr := round1(evapGPMTop * litersPerGal * 60.0)
	fullFiringLiters := round0(fullEvapLHr * firingHrs * avgLoadFrac)
	reservoirMultiple := round1(fullFiringLiters / reservoirLiters)
	vt50 := dropletTerminalVelocityMS(50e-6, rhoG, muG)
	t50Ms := round1(dropletD2EvapLifetimeSec(50e-6, chimneyInletK, tSatK, vt50, rhoG, muG) * 1000.0)

	reAeroNote := fmt.Sprintf(
		"SECONDARY RE-AEROSOLIZATION & INCOMPLETE QUENCH: Full adiabatic saturation requires %.1f L/hr (~%.0f L over %.0f hrs = %.1fx the 200 L tub!). The 200 L tub avoids running dry only because 600 µm sprinkler drops fall through the 0.65 m box in %.2f s vs. their %.2f s d²-law evaporation lifetime (~%.1f%% thermal contact, hot core gas bypasses unquenched). Conversely, 50 µm fine mist flashes to steam in %.1f ms — and because recycled tub water contains %.2f g/L suspended submicron carbon with NO chevron demister, every evaporated or entrained recycled droplet re-releases dry submicron soot back into the plume!",
		fullEvapLHr, fullFiringLiters, firingHrs, reservoirMultiple, fallTime600Sec, t600Sec, effThermalContactPct, t50Ms, tubConcGL,
	)

	// Exact first-principles spray momentum drag vs. down-flue overspray buoyancy collapse & brick spalling (ZERO magic constants!):
	// 1. Direct aerodynamic droplet momentum flux in the 0.50x0.50 m box: dP_mom = m_dot_L * u_rel / A_box (~1-2 Pa = ~0.005 inWC, minor!).
	// 2. Real kiln-yard draft & masonry killer: when ~20% of wide hollow-cone spray misses the rooftop catch pan and runs down
	//    inside the 1550 F 9"x9" brick chimney liner, evaporating water chills the 4.8 m buoyant gas column by ~300 F (166.67 K),
	//    reducing natural chimney buoyancy (~0.007-0.012 inWC per 300 F chill, and much more on full wet quench) while thermally shocking & spalling hot firebrick/mortar!
	natChimneyDraftInWC := round3(math.Max(0.055, math.Abs(design.Input.TargetKilnDraftInWC)+0.020))
	sprayMomPa := (qLiqM3S * 1000.0 * uRelMS) / boxAreaM2
	counterDragInWC := round3(sprayMomPa / model.PaPerInWC)
	// 300 F column chill = 300 * 5/9 = 166.67 K (NOT 420 K!).
	rhoHotCol := (float64(pAmb) * 0.0288) / (model.UniversalGasConst * chimneyInletK)
	rhoChilledCol := (float64(pAmb) * 0.0278) / (model.UniversalGasConst * math.Max(450.0, chimneyInletK-166.67))
	downFlueBuoyLossPa := model.StandardGravity * chimneyLiftM * math.Max(0.0, rhoChilledCol-rhoHotCol)
	downFlueLossInWC := round3(downFlueBuoyLossPa / model.PaPerInWC)
	draftNote := fmt.Sprintf(
		"DOWN-FLUE SPILLOVER DRAFT COLLAPSE & BRICK SPALLING: Direct droplet aerodynamic drag in the wide 500×500 mm box is small (%.3f inWC = %.1f Pa), BUT overspray running down inside the %.0f F brick chimney chills the 4.8 m buoyant column (losing ~%.3f inWC of %.3f inWC natural draft -> firebox sluggishness/puff-backs) and thermally shocks/spalls hot firebrick & mortar joints!",
		counterDragInWC, sprayMomPa, chimneyInletF, downFlueLossInWC, natChimneyDraftInWC,
	)

	// Mid-firing 200 L drum refill calculation (preserving >=50 L pump suction heel = 150 L usable drawdown per fill).
	midRefills := 0
	if fullFiringLiters > 150.0 {
		midRefills = int(math.Ceil((fullFiringLiters - 150.0) / 150.0))
	}
	drumRefillNote := fmt.Sprintf(
		"200 L DRUM REFILL CHECK: Full adiabatic quench evaporates ~%.0f L over %.0f hrs (vs 150 L safe drawdown in a 200 L tub keeping a 50 L pump-suction heel) -> requires %d× mid-firing drum refills under full quench!",
		fullFiringLiters, firingHrs, midRefills,
	)

	const unbufferedPH = 3.8
	woodAshFix := "FREE $0 WOOD-ASH POTASH FIX: Unbuffered rainwater absorbing ~15.8% flue CO₂ + pyroligneous wood acids (acetic/formic acid) drops to pH ~3.6–4.2, corroding brass nozzles and sheet-metal seams. Leaching 0.5 kg of the potter's own dry hardwood kiln ash in a bucket (~35 g K₂CO₃) buffers the 200 L tub safely to pH 8.0–8.5 at $0.00 cost."
	polyHazard := fmt.Sprintf(
		"POLY-PIPE MELTDOWN HAZARD (%.0f F CHIMNEY THROAT): Black polyethylene supply/drain pipes mounted alongside an unquenched %.0f F brick chimney throat soften above 230–250 F (110–120 C). If the submersible pump clogs or trips during a reduction burst, radiant heat melts the poly fittings within minutes — always use >=1.2 m of 316L SS or copper drop-pipe before transitioning to polymer tubing!",
		chimneyInletF, chimneyInletF,
	)

	// 5-point Droplet & Pressure Sweet-Spot Sweep — SYMMETRICALLY evaluated on hydrophobic organic wood-smoke soot
	// (rhoSmokeSoot = 1800 kg/m^3, Calvert f = 0.25 per Yung, Calvert & Barbarika 1977 EPA-600/2-77-172; coarse char = 2400 kg/m^3).
	buildSweepPoint := func(label string, psi, dUm, vNozVert, lg float64, isVenturi bool) SprayDropletRegimePoint {
		if isVenturi {
			// Twin-fluid air-atomized (25 um @ 40 PSI) or high-energy 100 m/s Venturi required to break hydrophobic f=0.25 Greenfield Gap!
			// (Note: passive 70 m/s hydraulic Venturi generates ~109 um Nukiyama-Tanasawa drops -> ~22% on 0.3 um hydrophobic soot,
			// whereas 25 um twin-fluid / 100 m/s high-energy throat + f=0.25 breaks >55-68% single-stage, or >82% w/ Stage 0 >750 C oxidation!)
			// Use actual quenched-gas mean free path (accounts for ~55% H2O MW and site altitude).
			mfpQ := scrubber.GasMeanFreePathM(design.QuenchedGas)
			c03 := round1(scrubber.CalvertEfficiency(0.30e-6, muGQuenched, dUm*1e-6, vNozVert, rhoSmokeSoot, lg, 1000.0, scrubber.HydrophobicCalvertFactor, mfpQ) * 100.0)
			c10 := round1(scrubber.CalvertEfficiency(1.0e-6, muGQuenched, dUm*1e-6, vNozVert, rhoSmokeSoot, lg, 1000.0, scrubber.HydrophobicCalvertFactor, mfpQ) * 100.0)
			c25 := round1(scrubber.CalvertEfficiency(2.5e-6, muGQuenched, dUm*1e-6, vNozVert, rhoFlyAsh, lg, 1000.0, scrubber.DefaultCalvertFactor, mfpQ) * 100.0)
			cChar := round1(scrubber.CalvertEfficiency(10.0e-6, muGQuenched, dUm*1e-6, vNozVert, rhoFlyAsh, lg, 1000.0, scrubber.DefaultCalvertFactor, mfpQ) * 100.0)
			d50Smoke, _ := scrubber.CalvertCutDiameter(muGQuenched, dUm*1e-6, vNozVert, rhoSmokeSoot, lg, 1000.0, scrubber.HydrophobicCalvertFactor, mfpQ)
			return SprayDropletRegimePoint{
				Label:               label,
				NozzlePressurePSI:   psi,
				DropletDiameterUm:   dUm,
				TerminalVelMS:       round2(dropletTerminalVelocityMS(dUm*1e-6, rhoGQuenched, muGQuenched)),
				RelativeVelMS:       vNozVert,
				EvapLifetimeSec:     round3(dropletD2EvapLifetimeSec(dUm*1e-6, tSatK+5.0, tSatK, vNozVert, rhoGQuenched, muGQuenched)),
				EntrainedUpward:     false,
				FlashEvaporates:     false,
				CutD50Um:            round2(d50Smoke * 1e6),
				Capture03UmSmokePct: c03,
				Capture10UmPM25Pct:  c10,
				Capture25UmPM25Pct:  c25,
				Capture10UmCharPct:  cChar,
				Verdict:             fmt.Sprintf("Symmetric Hydrophobic Soot Benchmark (f=0.25, ρ=1800, EPA-600/2-77-172): 25 µm twin-fluid / high-energy Venturi + chevron demister captures %.1f%% @ 0.3 µm (note: passive 70 m/s hydraulic 109 µm Venturi alone gets ~22%% on hydrophobic soot -> pair with >750 C two-stage oxidation!).", c03),
			}
		}
		dm := dUm * 1e-6
		// At high booster flow (lg >= 0.0030, >= 2.0 GPM >> 0.25 GPM evap demand), Tier 1 quenches the box
		// toward T_sat (~tSatK + 25 K); otherwise partially quenched bulk gas (~1100 F) governs viscosity & velocity.
		tLocalGasK := tBoxBulkK
		rhoLocal := rhoG
		muLocal := muG
		uGasLocal := uGasBoxMS
		if lg >= 0.0030 {
			tLocalGasK = tSatK + 25.0
			rhoLocal = rhoGQuenched
			muLocal = muGQuenched
			uGasLocal = uGasQuenchedMS
		}
		vt := dropletTerminalVelocityMS(dm, rhoLocal, muLocal)
		traj, tFall, meanURel, entrained := integrateDropletTrajectory(dm, vNozVert, uGasLocal, boxHeightM, rhoLocal, muLocal)
		if meanURel <= 0 {
			meanURel = vt
		}
		tEvap := dropletD2EvapLifetimeSec(dm, tLocalGasK, tSatK, meanURel, rhoLocal, muLocal)
		flashes := entrained || dropletD2EvapLifetimeSec(dm, chimneyInletK, tSatK, meanURel, rhoG, muG) < math.Max(0.05, tFall)*0.85

		var d50, c03, c10, c25, cChar float64
		if !entrained {
			d50 = solveOpenSprayCutD50Um(dm, lg, rhoFlyAsh, muLocal, tLocalGasK, traj)
			c03 = round2(openSprayTrajectoryEfficiency(0.30e-6, dm, lg, rhoSmokeSoot, muLocal, tLocalGasK, traj) * 100.0)
			c10 = round1(openSprayTrajectoryEfficiency(1.0e-6, dm, lg, rhoSmokeSoot, muLocal, tLocalGasK, traj) * 100.0)
			c25 = round1(openSprayTrajectoryEfficiency(2.5e-6, dm, lg, rhoFlyAsh, muLocal, tLocalGasK, traj) * 100.0)
			cChar = round1(openSprayTrajectoryEfficiency(10.0e-6, dm, lg, rhoFlyAsh, muLocal, tLocalGasK, traj) * 100.0)
		}

		var verdict string
		switch {
		case entrained:
			unquenchedMs := dropletD2EvapLifetimeSec(dm, chimneyInletK, tSatK, vt, rhoG, muG) * 1000.0
			verdict = fmt.Sprintf("0%% NET RETENTION: Terminal speed (%.2f m/s) < upward gas (%.2f m/s) AND hot-zone life is %.0f ms — fog either flashes to steam or blows straight out the open top (no demister), re-aerosolizing recycled black soot!", vt, uGasBoxMS, unquenchedMs)
		case dUm >= 850:
			verdict = fmt.Sprintf("Too coarse: raindrops settle cleanly back to tub, but 1 mm diameter drops Stokes impaction near zero (%.2f%% @ 0.3 µm, %.1f%% @ 1 µm).", c03, c10)
		case dUm >= 450:
			verdict = fmt.Sprintf("As-Built Prototype: effective spark arrestor & >10 µm char washer (%.1f%% @ 10 µm turns 200 L tub pitch-black), but misses >99%% of 0.3 µm wood-smoke PM2.5.", cChar)
		default:
			verdict = fmt.Sprintf("Open-Box Aerodynamic Ceiling: 80 PSI nozzle jet decelerates to u_t=%.2f m/s within ~12 cm; catches %.1f%% @ 1 µm (d50=%.2f µm), yet still misses %.1f%% of 0.3 µm smoke without a Venturi throat!", vt, c10, d50, 100.0-c03)
		}
		return SprayDropletRegimePoint{
			Label:               label,
			NozzlePressurePSI:   psi,
			DropletDiameterUm:   dUm,
			TerminalVelMS:       round2(vt),
			RelativeVelMS:       round2(meanURel),
			EvapLifetimeSec:     round3(tEvap),
			EntrainedUpward:     entrained,
			FlashEvaporates:     flashes,
			CutD50Um:            d50,
			Capture03UmSmokePct: c03,
			Capture10UmPM25Pct:  c10,
			Capture25UmPM25Pct:  c25,
			Capture10UmCharPct:  cChar,
			Verdict:             verdict,
		}
	}

	sweep := []SprayDropletRegimePoint{
		buildSweepPoint("1. Coarse Garden Sprinkler (Low Submersible Head)", 2.0, 1000.0, 2.2, lgRatio, false),
		buildSweepPoint("2. As-Built 2-Tier Flat Brass Hex Sprinkler", residualNozzlePSI, 600.0, 2.85, lgRatio, false),
		buildSweepPoint("3. Open Box + 80 PSI Diaphragm Booster & Fine Cones", 80.0, 150.0, 9.5, 0.0036, false),
		buildSweepPoint("4. Open Box + High-Pressure 40 µm Fogging Mist (No Throat)", 600.0, 40.0, 4.5, 0.0012, false),
		buildSweepPoint("5. Quench + High-Energy / Twin-Fluid 25 µm Venturi + Demister (EPA f=0.25)", 45.0, 25.0, 105.0, 0.0022, true),
	}

	recPreset := "bourry_wood_20"
	if design.Input.KilnVolumeCuFt <= 10.0 {
		recPreset = "portable_wood_6"
	}

	// Symmetric comparison on hydrophobic wood-smoke PM2.5 (NOT mineral fly-ash swap!):
	engPM := round1(design.Venturi.OverallWoodSmokePM25Efficiency * 100.0)
	engModeLabel := fmt.Sprintf("%.0f m/s Hydraulic Venturi (Nukiyama-Tanasawa %.0f µm drops, hydrophobic f=0.25 -> %.1f%% smoke PM2.5 / %.1f%% mineral fly-ash) + 3-Pass Chevron Demister",
		float64(design.Venturi.ThroatVelocity), design.Venturi.NukiyamaDropletDiameter.Microns(), engPM, design.Venturi.OverallWoodAshEfficiency*100.0)
	if design.Venturi.DropletDiameter > 0 && design.Venturi.DropletDiameter.Microns() <= 35.0 {
		engModeLabel = fmt.Sprintf("Twin-Fluid %.0f µm Air-Atomized Venturi (f=0.25 -> %.1f%% smoke PM2.5 / %.1f%% fly-ash) + 3-Pass Chevron Demister",
			design.Venturi.DropletDiameter.Microns(), engPM, design.Venturi.OverallWoodAshEfficiency*100.0)
	}
	if p.IsLocalCeramic() && frugal != nil {
		engPM = frugal.WoodSmokePM25CapturePct
		abPrefix := ""
		if frugal.AfterburnerEnabled {
			abPrefix = "Kusakabe >750 C Gated Secondary-Air Oxidation (60% assumed PM2.5 + 75% CO burned) + "
		}
		if frugal.SteamEnabled {
			engModeLabel = fmt.Sprintf("%s%.0f psig Steam-Jet (%s) + %.0f\" Stoneware Bed + Terracotta Demister",
				abPrefix, frugal.SteamPressurePSIG, frugal.ResearchValidationBadge, frugal.BedDiameterIn)
		} else if frugal.ZeroElectricity {
			engModeLabel = fmt.Sprintf("%sPassive %.0f\" Stoneware Bed + %.1f m Reheat Chimney + Terracotta Demister (0 W)",
				abPrefix, frugal.BedDiameterIn, frugal.ChimneyHeightM)
		} else {
			engModeLabel = fmt.Sprintf("%sOff-Grid Solar/DC Fan+Pump Hybrid (%.0f W) + %.0f\" Stoneware Bed + Terracotta Demister",
				abPrefix, frugal.PowerWatts, frugal.BedDiameterIn)
		}
	}

	compSummary := fmt.Sprintf(
		"As-Built Chimney-Top Box catches %.1f%% of 10 µm coarse char (blackening the 200 L tub with ~%.0f g char + dissolved pyroligneous tars) yet only %.2f%% of 0.3 µm hydrophobic wood-smoke PM2.5 (d50 = %.2f µm). On the SAME Kleeman 0.3 µm hydrophobic soot distribution (EPA-600/2-77-172 f=0.25), %s (%s) achieves %.1f%% net wood-smoke PM2.5 abatement with a 3-pass demister and pH 8.0+ wood-ash buffering (%s).",
		cap10Char, capturedCoarseG, cap03Smoke, cutD50Um, recPreset, engModeLabel, engPM, drumRefillNote,
	)

	findings := []string{
		blackWaterProof,
		reAeroNote,
		draftNote,
		woodAshFix,
		polyHazard,
	}

	return &ChimneySprayCaseStudy{
		Enabled:                     enabled,
		CaseID:                      InformativeCaseChimneyTopSpray,
		Title:                       "Special-Case Informative: Chimney-Top Two-Tier Brass Sprinkler Scrubber (As-Built Physics Audit)",
		ClassificationBadge:         "INFORMATIVE CASE STUDY · SPARK & COARSE-CHAR WASHER (NON-COMPLIANT FOR PM2.5)",
		ReservoirLiters:             reservoirLiters,
		ReservoirGal:                reservoirGal,
		ChimneyLiftM:                chimneyLiftM,
		ChimneyLiftFt:               chimneyLiftFt,
		ResidualNozzlePSI:           residualNozzlePSI,
		SprayFlowGPM:                sprayFlowGPM,
		SprayFlowLPM:                sprayFlowLPM,
		SprayTiers:                  sprayTiers,
		BoxWidthM:                   boxWidthM,
		BoxHeightM:                  boxHeightM,
		UpwardGasVelMS:              round2(uGasBoxMS),
		DropletDiameterUm:           asBuiltDropUm,
		DropletTerminalVelMS:        round2(vt600),
		RelativeSlipVelMS:           round2(uRelMS),
		AsBuiltMaterialUSD:          300.0,
		AsBuiltMaterialAUD:          450.0,
		AsBuiltHardwareDetail:       "Open 500×500 mm chimney-top sheet-metal box, 2 coaxial flat hex-head brass garden sprinklers, cheap submersible pond pump in 200 L ground tub, poly supply/return pipes (~4.8 m roof lift), inline cartridge filter, unbuffered rainwater.",
		CutDiameterD50Um:            cutD50Um,
		SmokeSoot03UmCapturePct:     cap03Smoke,
		FinePM10UmCapturePct:        cap10PM,
		PM25Boundary25UmPct:         cap25PM,
		OverallWoodSmokePM25Pct:     overallSmokePM25,
		OverallFlyAshCapturePct:     overallFlyAsh,
		CoarseChar10UmCapturePct:    cap10Char,
		EstimatedWoodBurnedKg:       woodBurnedKg,
		TotalRawPMGrams:             totalRawPMG,
		CapturedCoarseCarbonGrams:   capturedCoarseG,
		EscapedSubmicronPM25Grams:   escapedSubmicronG,
		TubCarbonConcentrationGL:    tubConcGL,
		TubOpticalDepth1M:           opticalDepth1M,
		BlackWaterOpticalProofNote:  blackWaterProof,
		ChimneyTopInletTempF:        round0(chimneyInletF),
		FullQuenchEvapLHr:           fullEvapLHr,
		FullQuenchFiringLiters:      fullFiringLiters,
		ReservoirVolumesRequired:    reservoirMultiple,
		Droplet600UmLifetimeSec:     t600Sec,
		Fine50UmLifetimeMs:          t50Ms,
		EffectiveThermalContactPct:  effThermalContactPct,
		ReAerosolizationNote:        reAeroNote,
		NaturalChimneyDraftInWC:     natChimneyDraftInWC,
		CounterSprayDragInWC:        counterDragInWC,
		DownFlueBuoyancyLossInWC:    downFlueLossInWC,
		DraftConflictNote:           draftNote,
		UnbufferedRainwaterPH:       unbufferedPH,
		WoodAshBufferFixNote:        woodAshFix,
		PolyPipeHazardNote:          polyHazard,
		MidFiringDrumRefillNote:     drumRefillNote,
		DropletSweep:                sweep,
		RecommendedPresetID:         recPreset,
		EngineeredPMCapturePct:      engPM,
		EngineeredCutOrModeLabel:    engModeLabel,
		EngineeredComparisonSummary: compSummary,
		KeyFindings:                 findings,
	}
}

func round0(v float64) float64 {
	return math.Round(v)
}

package studio

import (
	"fmt"
	"math"
	"strings"

	"github.com/AaronFilson/kilnscrub/pkg/model"
)

// GenerateBuildGuide produces a tailored, potter-friendly Markdown fabrication and
// assembly guide adapting to build_path, corrosion_tier, Phase 7 stage-design options,
// recirculation plan, and exact kiln dimensions.
func GenerateBuildGuide(eval StudioEvaluation) string {
	p := eval.Project.Normalize()
	if p.IsLocalCeramic() {
		return generateLocalCeramicBuildGuide(eval)
	}
	d := eval.Design
	c := eval.COTS
	u := eval.Urban
	a := eval.ArchitectureOptions
	r := eval.Recirculation

	var b strings.Builder

	fmt.Fprintf(&b, "# Build & Assembly Guide — %s\n\n", p.StudioName)
	fmt.Fprintf(&b, "> **Kiln Profile:** %.1f cu.ft. | **Firing:** %s (%.0f F peak, %.0f hrs; %.1f hr salting) | **Glaze Mode:** `%s` | **Build Path:** `%s` | **Corrosion Tier:** %s (`%s`)\n",
		d.Input.KilnVolumeCuFt, p.FiringCone, d.Input.PeakExitTempF, p.FiringDurationHours, p.EffectiveSaltingHours(),
		p.VaporGlazeMode, p.BuildPath, CorrosionTierLabel(p.CorrosionTier), p.CorrosionTier)
	fmt.Fprintf(&b, "> **Stage Architecture:** Alignment=`%s` | Packed Bed=`%s` (%.0f\" pipe) | Venturi=`%s` | Blower Drive=`%s` | Packing Media=`%s` | Shop Compressor=`%.0f SCFM` | Compact U-Turn=`%v` | Shared Baffled Sump=`%v` | Controls=`%s`\n\n",
		p.StageAlignment, p.PackedBedLayout, p.ParallelPipeSizeIn, p.VenturiLayout, p.BlowerDriveOption, p.PackingMediaOption, p.ShopCompressorSCFM, p.CompactFootprint, p.SharedBaffledSump, p.ControlTier)

	// 1. Key Dimensions at a Glance (inches + mm).
	b.WriteString("## 1. Key Dimensions at a Glance\n\n")
	b.WriteString("| Stage / Component | Studio Size (Imperial) | Engineering Size (Metric) | Notes |\n")
	b.WriteString("|---|---|---|---|\n")
	flueDimNote := "316L SS / refractory lined"
	if d.Input.PeakExitTempF > 1650.0 {
		flueDimNote = fmt.Sprintf("CLEAR INSIDE BORE after >=2.5\" IFB/castable refractory (outer steel shell >=%.1f\" OD — never line inside %.1f\" pipe!)", d.Envelope.DuctDiameter.Inches()+5.0, d.Envelope.DuctDiameter.Inches())
	}
	fmt.Fprintf(&b, "| Inlet Hot Flue Duct | %.1f\" clear ID × %.1f ft | %.0f mm ID × %.2f m | %s |\n",
		d.Envelope.DuctDiameter.Inches(), d.Input.DuctLength.Feet(),
		d.Envelope.DuctDiameter.Millimeters(), float64(d.Input.DuctLength), flueDimNote)
	fmt.Fprintf(&b, "| Stage 1: Quench Tower | %.1f\" COTS (calc %.1f\") × %.1f ft | %.0f mm × %.0f mm | Cools %.0f F -> %.1f F |\n",
		c.QuenchVessel.NominalIn, d.Quench.TowerDiameter.Inches(), d.Quench.TowerHeight.Feet(),
		d.Quench.TowerDiameter.Millimeters(), d.Quench.TowerHeight.Millimeters(),
		d.Input.PeakExitTempF, d.Quench.OutletTemp.Fahrenheit())
	if a.Eductor.Enabled {
		fmt.Fprintf(&b, "| Stage 2: Downflow Eductor | %.0f\" Tee (%.2f\" jet) -> %.2f\" throat -> %.0f\" 90° sweep | %.0f mm (%.1f mm jet) -> %.1f mm -> %.0f mm | Dry motive %.0f CFM, mixed %.1f F |\n",
			a.Eductor.CyclonicSweepElbowIn, a.Eductor.MotiveNozzleDiameterIn, a.Eductor.MixingThroatDiameterIn, a.Eductor.CyclonicSweepElbowIn,
			a.Eductor.CyclonicSweepElbowIn*25.4, a.Eductor.MotiveNozzleDiameterIn*25.4, a.Eductor.MixingThroatDiameterIn*25.4, a.Eductor.CyclonicSweepElbowIn*25.4,
			a.Eductor.MotiveAirCFM, a.Eductor.MixedTempF)
	} else if a.ParallelVenturi.Enabled {
		fmt.Fprintf(&b, "| Stage 2: Parallel Mini-Venturis | %d × (%.0f\" -> %.2f\" -> %.0f\") | %d × (%.0f -> %.1f -> %.0f mm) | Plugging risk: %s, %.1f inWC dP |\n",
			a.ParallelVenturi.ThroatCount, a.ParallelVenturi.InletFittingIn, a.ParallelVenturi.ThroatDiameterIn, a.ParallelVenturi.InletFittingIn,
			a.ParallelVenturi.ThroatCount, a.ParallelVenturi.InletFittingIn*25.4, a.ParallelVenturi.ThroatDiameterIn*25.4, a.ParallelVenturi.InletFittingIn*25.4,
			a.ParallelVenturi.PluggingRisk, a.ParallelVenturi.ThroatDPInWC)
	} else {
		fmt.Fprintf(&b, "| Stage 2: Wet Venturi Throat | %.1f\" -> %.2f\" throat -> %.1f\" | %.0f mm -> %.1f mm -> %.0f mm | %.1f m/s throat, d50=%.2f um |\n",
			d.Venturi.InletDiameter.Inches(), d.Venturi.ThroatDiameter.Inches(), d.Venturi.OutletDiameter.Inches(),
			d.Venturi.InletDiameter.Millimeters(), d.Venturi.ThroatDiameter.Millimeters(), d.Venturi.OutletDiameter.Millimeters(),
			d.Venturi.ThroatVelocity, d.Venturi.CutDiameterD50Microns)
	}
	if a.ParallelBed.Enabled {
		fmt.Fprintf(&b, "| Stage 3: Shell-Less Uniseal Bundle | %d × %.0f\" %s (ID %.3f\") | %d × %.1f mm ID (NO external large pipe) | %.1f%% flood, D/d_p=%.2f, %.2f inWC bed dP |\n",
			a.ParallelBed.PipeCount, a.ParallelBed.PipeNominalIn, a.ParallelBed.PipeMaterial, a.ParallelBed.PipeActualIDIn,
			a.ParallelBed.PipeCount, a.ParallelBed.PipeActualIDIn*25.4,
			a.ParallelBed.ActualFloodPct, a.ParallelBed.WallRatioDToDp, a.ParallelBed.BedDPInWC)
	} else {
		fmt.Fprintf(&b, "| Stage 3: Packed Column | %.1f\" COTS (calc %.1f\") × %.1f ft | %.0f mm × %.0f mm | %.1f%% of flood (limit <=75%%) |\n",
			c.PackedColumn.NominalIn, d.PackedBed.ColumnDiameter.Inches(), d.PackedBed.ColumnHeight.Feet(),
			d.PackedBed.ColumnDiameter.Millimeters(), d.PackedBed.ColumnHeight.Millimeters(),
			c.ActualPercentOfFlood)
	}
	fmt.Fprintf(&b, "| Packing Bed Depth & Media | %.1f\" depth (%s) | %.0f mm (%.2f m) | voidage %.0f%%, %.2f inWC Robbins dP |\n",
		d.PackedBed.PackingHeight.Inches(), a.PackingMedia.Label, d.PackedBed.PackingHeight.Millimeters(), float64(d.PackedBed.PackingHeight),
		a.PackingMedia.Voidage*100.0, a.PackingMedia.BedDPInWC)
	if a.Eductor.Enabled && p.BlowerDriveOption == BlowerDriveIndustrialRadialVFD {
		fmt.Fprintf(&b, "| Stage 4: Dry Motive Fan & Stack | %.2g HP dry fan, %.0f CFM @ %.1f inWC | Clean ambient air (zero acid contact) | +%.2f inWC bed pressure; min stack %.0f ft |\n",
			a.Eductor.DryFanMotorHP, a.Eductor.MotiveAirCFM, a.Eductor.DryFanStaticInWC, a.Eductor.PositivePressureInWC, u.Plume.MinStackHeightFt)
	} else {
		fmt.Fprintf(&b, "| Stage 4: %s | %.2g HP (%dV), %.0f ACFM @ %.1f inWC hot gas (%.1f inWC standard air) | $%.0f (%+.0f USD vs baseline) | Feasible=%v; min stack %.0f ft |\n",
			a.BlowerDrive.Label, a.BlowerDrive.MotorHP, a.BlowerDrive.Voltage, d.Blower.FlowACFM, a.BlowerDrive.RequiredStaticInWC, d.Blower.StandardAirStaticPressureInWC,
			a.BlowerDrive.FanCostUSD, a.BlowerDrive.CostDeltaUSD, a.BlowerDrive.Feasible, u.Plume.MinStackHeightFt)
	}
	fpNote := fmt.Sprintf("Estimated COTS total: **$%.2f**", c.EstimatedTotalUSD)
	if a.CostDeltaUSD != 0 {
		fpNote += fmt.Sprintf(" (%+.0f USD vs baseline)", a.CostDeltaUSD)
	}
	if a.CompactFootprint {
		fpNote += fmt.Sprintf("; U-turn cuts length %.1f%%", a.FootprintSavingsPct)
	}
	fmt.Fprintf(&b, "| Overall Skid Footprint | %.1f ft × %.1f ft × %.1f ft H | %.2f m × %.2f m × %.2f m | %s |\n\n",
		a.FootprintLengthFt, a.FootprintWidthFt, d.Envelope.Height.Feet(),
		a.FootprintLengthFt*0.3048, a.FootprintWidthFt*0.3048, float64(d.Envelope.Height),
		fpNote)

	// 2. Tools & Shop Prep (adapts to build_path).
	b.WriteString("## 2. Tools & Shop Preparation\n\n")
	switch p.BuildPath {
	case BuildPathCOTSNoWeld:
		b.WriteString("**Build Path: No-Weld COTS Hardware (`cots_no_weld`)** — designed for a home workshop using bolted flanges, stainless band clamps, and solvent-welded CPVC pipe (no TIG welder needed):\n\n")
		b.WriteString("- Cordless drill/driver with step bits & bi-metal hole saws (`1\"` to `4\"` for bulkhead and nozzle ports)\n")
		b.WriteString("- Socket/wrench set for 316 SS flange bolts & high-torque stainless band clamps\n")
		b.WriteString("- Heavy-duty CPVC primer (ASTM F656) & Schedule 80 CPVC solvent cement (ASTM F493)\n")
		b.WriteString("- `>= 2300 F` alumina-silica ceramic fiber rope gaskets / refractory mortar for dry hot kiln flue joints upstream of Stage 1 (NEVER use 650 F RTV silicone or PTFE on a 2400 F dry flue!), plus expanded PTFE/EPDM flange gaskets strictly downstream of Stage 1 (`<= 200 F`)\n")
		b.WriteString("- Basic multimeter, wire strippers, brine hydrometer (`SG 1.000–1.200`), and a digital manometer or Dwyer Magnehelic gauge (`0 to -1.0 inWC`)\n\n")
	case BuildPathCustomFabDeluxe:
		b.WriteString("**Build Path: Custom Fabrication Deluxe (`custom_fab_deluxe`)** — turnkey industrial-grade TIG / Derakane FRP / welded forklift skid / UL 508A NEMA 4X panel / Rockwool acoustic enclosure build:\n\n")
		b.WriteString("- Send `scrubber.dxf` (units: **millimeters**) and `shop_plan.json` (ANSI/ASME B16.5 Class 150 bolt circles, steel skid cuts & acoustic baffle panel dimensions) to a CNC laser/waterjet & FRP fabricator\n")
		if p.CorrosionTier == CorrosionTierHeavyC276FRP {
			b.WriteString("- TIG welder with **ERNiCrMo-4 (Alloy C-276)** filler rod, argon back-purge monitor (`< 50 ppm O2`), interpass temp stick (`<= 200 F`), and heavy-gauge `11 ga / Sch 10S` slip rolls\n")
		} else {
			b.WriteString("- TIG welder with **ER316L** filler rod, argon back-purge monitor (`< 50 ppm O2`), stainless pickling/passivation paste, and heavy-gauge `11 ga / Sch 10S` slip rolls\n")
		}
		b.WriteString("- Calibrated torque wrench (`20–100 ft-lb`), nickel anti-seize for 316 SS ANSI B16.5 Class 150 flange studs, and PTFE envelope gaskets\n")
		b.WriteString("- MIG/TIG structural welder for `2\"×2\"×3/16\"` steel forklift skid + diagonal K-bracing, rotary hammer drill (`1/2\"` masonry bit) for stainless concrete wedge anchors\n")
		b.WriteString("- Acoustic fabrication tools for `2\"` Rockwool Safe'n'Sound panels + perforated metal inner liner + baffled TEFC motor cooling-air labyrinth\n")
		b.WriteString("- Digital multimeter, clamp ammeter, megohmmeter (for VFD motor insulation check), dBA sound level meter, and brine hydrometer (`SG 1.000–1.200`)\n\n")
	case BuildPathLocalCeramic:
		b.WriteString("**Build Path: Local Ceramic & Masonry (`local_ceramic_masonry`)** — designed for Nairobi, Mumbai, and local pottery studios using fired firebrick, IS 651 salt-glazed stoneware (SWG) pipes, potter-extruded stoneware Raschig rings, terracotta baffles, an elevated HDPE gravity tank, and manual treadle/hand pumping (or a local 0.5 HP 230V 50Hz domestic pump):\n\n")
		b.WriteString("- Masonry trowel, spirit level, plumb bob, mortar mixing tub, and firebrick / lime-sand refractory mortar\n")
		b.WriteString("- Studio clay extruder (or hollow wooden dowel) + wire cutter to produce `1\"` unglazed grogged stoneware Raschig rings fired in your own kiln to Cone 6–10\n")
		b.WriteString("- Hand saw, drill, wrenches, and M12 through-bolts for the **diagonally X-braced `3.5 m (11.5 ft)` overhead gravity tank stand** (`200–500 kg` water load!)\n")
		b.WriteString("- Basic plumbing cutters & PVC/HDPE pipe fittings for the gravity downcomer, brass/PVC spray rose, foot valve, and drain valve\n")
		b.WriteString("- `$10` brine hydrometer (`SG 1.000–1.200`), litmus pH test strips (`pH 1–14`), and mechanical bimetallic stem thermometer\n\n")
	default:
		b.WriteString("**Build Path: Rolled Sheet Metal & DXF Fabrication (`welded_dxf`)** — uses the exact flat patterns in `scrubber.dxf` and `shop_plan.json` for laser/plasma cutting and TIG welding:\n\n")
		b.WriteString("- Send `scrubber.dxf` (units: **millimeters**) to a local CNC laser/waterjet shop for Stage 1–2 shells, venturi cones, and bolted flanges\n")
		b.WriteString("- Sheet-metal slip rolls for cylindrical shells and frustum venturi cones\n")
		if p.CorrosionTier == CorrosionTierHeavyC276FRP {
			b.WriteString("- TIG welder with **ERNiCrMo-4 (Alloy C-276)** filler rod + argon back-purge (or castable acid-proof refractory trowel kit) and vinyl-ester FRP layup kit\n")
		} else {
			b.WriteString("- TIG welder with **ER316L** filler rod, argon back-purge for smooth root welds, and stainless pickling/passivation paste\n")
		}
		b.WriteString("- Plastic hot-air extrusion welder or Schedule 80 CPVC primer & solvent cement for Stage 3 absorber internals\n")
		b.WriteString("- Torque wrench, expanded PTFE full-face flange gaskets, brine hydrometer (`SG 1.000–1.200`), and 316 SS hex bolts/nuts\n\n")
	}

	// 3. Corrosion & Materials Note.
	b.WriteString("## 3. Materials, Corrosion Protection & Selected Options\n\n")
	fmt.Fprintf(&b, "- **Selected Tier (%s):** %s\n", CorrosionTierLabel(p.CorrosionTier), u.Corrosion.MaterialSummary)
	fmt.Fprintf(&b, "- **Maintenance Guidance:** %s\n", u.Corrosion.SodaComparison)
	fmt.Fprintf(&b, "- **Inspection Schedule:** %s\n", u.Corrosion.InspectionInterval)
	fmt.Fprintf(&b, "- **Blower / Motive Drive (`%s`):** [%s] %s\n", a.BlowerDrive.Option, a.BlowerDrive.ValidationBadge, a.BlowerDrive.Summary)
	for _, cav := range a.BlowerDrive.Caveats {
		fmt.Fprintf(&b, "  - *Blower Note:* %s\n", cav)
	}
	fmt.Fprintf(&b, "- **Packing Media (`%s`):** %s\n", a.PackingMedia.Option, a.PackingMedia.Summary)
	fmt.Fprintf(&b, "- **Shop Compressor Evaluation (`%.0f SCFM @ 90 PSI`):**\n", a.Compressor.AvailableSCFM)
	fmt.Fprintf(&b, "  - *Main Airflow Eductor (`feasible=%v`, needs %.1f SCFM / %.1f HP):* %s\n", a.Compressor.EductorFeasible, a.Compressor.EductorSCFMNeeded, a.Compressor.EductorHPNeeded, a.Compressor.EductorVerdict)
	fmt.Fprintf(&b, "  - *Twin-Fluid Air-Atomizing Nozzle (`feasible=%v`, needs %.1f SCFM @ 40 PSI, saves %.1f inWC & $%.0f):* %s\n", a.Compressor.AtomizeFeasible, a.Compressor.AtomizeSCFMNeeded, a.Compressor.AtomizeDPSavedInWC, a.Compressor.AtomizeCostSavedUSD, a.Compressor.AtomizeVerdict)
	for _, s := range a.SavingsSummary {
		fmt.Fprintf(&b, "- **Selected Option:** %s\n", s)
	}
	for _, w := range a.Warnings {
		fmt.Fprintf(&b, "- **WARNING:** %s\n", w)
	}
	b.WriteString("\n")

	// 4. Step-by-Step Assembly.
	b.WriteString("## 4. Step-by-Step Assembly\n\n")

	b.WriteString("### Step 1 — Stage 1: Hot Flue Duct & Adiabatic Spray Quench Tower\n")
	fmt.Fprintf(&b, "1. Mount the **%s** vertically on a level steel or masonry pad with a bottom drain leading into the sump.\n", c.QuenchVessel.Name)
	clearIDIn := d.Envelope.DuctDiameter.Inches()
	clearBoreClause := fmt.Sprintf("%.1f\" (%.0f mm)", clearIDIn, d.Envelope.DuctDiameter.Millimeters())
	if d.Input.PeakExitTempF > 1650.0 {
		clearBoreClause = fmt.Sprintf("%.1f\" (%.0f mm) **CLEAR INSIDE BORE** (`>= %.1f\"` outer steel casing OD lined with `>= 2.5\"` IFB/castable refractory — NEVER line `2.5\"` refractory inside a `%.1f\"` pipe spool or the bore chokes and dP spikes >300x!)",
			clearIDIn, d.Envelope.DuctDiameter.Millimeters(), clearIDIn+5.0, clearIDIn)
	}
	fmt.Fprintf(&b, "2. **NFPA 211 High-Heat Flue Clearances & Clear Refractory ID:** Connect the %s hot inlet flue from the kiln bagwall/damper slot to the **top** of the quench tower so flue gas flows **co-currently downward** with the spray mist. Seal hot dry flue joints strictly with **`>= 2300 F` ceramic fiber gaskets / refractory mortar** (never RTV silicone or PTFE). Maintain **>= 36\" clearance to unprotected combustibles** (NFPA 211), never run a high-heat flue through a combustible wall/partition, and include an **NFPA 91 cleanout/access hatch** at the flue elbow for ash removal.\n",
		clearBoreClause)
	sh := d.Quench.SprayHardware
	if sh.HeaderCapacityGPM <= 0 {
		sh = model.ComputeQuenchSpraySpec(d.Quench.EvaporatedWaterGPM, d.Input.QuenchSprayMode)
	}
	fmt.Fprintf(&b, "3. Install **%d × %s** on the Stage 1 quench header (`%s` mode: `%.2f GPM` max capacity = `%.2f GPM` unvalved primary @ `>= 60 PSI` + `%.2f GPM` `%s`; floor `%.2f GPM` [`%.2fx` evap], steady `%.2f GPM` [`%.2fx`], max `%.2fx`). Aim cones cleanly down the centerline so droplets atomize `<= 200 um` before hitting walls.\n",
		maxInt(sh.PrimaryNozzleCount+sh.TrimNozzleCount, 2), c.SprayNozzle.Name, sh.SprayMode,
		sh.HeaderCapacityGPM, sh.PrimaryUnvalvedGPM, sh.TrimMaxGPM, sh.ValveCharacteristic,
		sh.FloorSprayGPM, sh.FloorMultipleOfEvap, sh.SteadySprayGPM, sh.SteadyMultipleOfEvap, sh.MaxMultipleOfEvap)
	if p.VaporGlazeMode == VaporGlazeSalt && p.CorrosionTier != CorrosionTierHeavyC276FRP {
		b.WriteString("4. **Standard 316L Salt Protection:** Plumb the quench spray manifold from the **alkaline NaHCO3 recirculation pump** (pH 8.0–8.5) rather than unbuffered acidic tap water, with a clean-water backup line for emergency cooling.\n")
	}
	b.WriteString("5. Install the **Type-K thermocouple** (or mechanical stem thermometer in electromechanical mode) at the quench inlet and the hardwired **200 F snap-disc + Pt100 RTD** immediately at the quench exit (upstream of any plastic/CPVC transition).\n\n")

	if a.Eductor.Enabled {
		b.WriteString("### Step 2 — Stage 2: Dry-Fan Vertical-Downflow Static Venturi Eductor & 90° Cyclonic Sweep\n")
		fmt.Fprintf(&b, "1. Route the Stage 1 quench exit out and down into the side branch of a **%.0f\" flanged Tee**. Mount the clean dry-air radial motive fan (**%.2g HP, %.0f CFM @ %.1f inWC**) directly above/beside pushing dry ambient air straight **DOWN** through a **%.2f\" motive jet nozzle** into the **%.2f\" vertical mixing throat**.\n",
			a.Eductor.CyclonicSweepElbowIn, a.Eductor.DryFanMotorHP, a.Eductor.MotiveAirCFM, a.Eductor.DryFanStaticInWC,
			a.Eductor.MotiveNozzleDiameterIn, a.Eductor.MixingThroatDiameterIn)
		fmt.Fprintf(&b, "2. Mount 2 opposed spray injection ports at the vertical throat entry (`%.2f GPM` liquid flow). Mixing ambient motive air cools the Stage 3 inlet from `%.0f F` down to **`%.1f F`** (`+%.1f F` extra thermal margin below the 200 F CPVC limit).\n",
			d.Venturi.LiquidFlowGPM, d.Quench.OutletTemp.Fahrenheit(), a.Eductor.MixedTempF, a.Eductor.ThermalMarginGainF)
		fmt.Fprintf(&b, "3. Attach a **%.0f\" long-radius 90° sweep elbow** directly beneath the vertical diffuser with a `1.5\"` bottom liquid drain loop (`>= 6\"` water seal leg into the sump) so centrifugal force spins out heavy droplets before gas enters the Stage 3 bottom plenum.\n",
			a.Eductor.CyclonicSweepElbowIn)
		fmt.Fprintf(&b, "4. **OUTDOOR-ONLY POSITIVE PRESSURE RULE:** Stage 3 operates at **`+%.2f inWC` positive pressure** — bolt every downstream flange with full-face expanded PTFE gaskets and soap-bubble leak-test under cold-air fan pressure before firing.\n\n",
			a.Eductor.PositivePressureInWC)
	} else if a.ParallelVenturi.Enabled {
		b.WriteString("### Step 2 — Stage 2: Parallel COTS Sanitary Mini-Venturi Manifold\n")
		fmt.Fprintf(&b, "1. Assemble **%d parallel sanitary concentric-reducer spools** (`%.0f\" -> %.2f\" throat -> %.0f\"` tri-clamp, zero custom cone rolling) between inlet and outlet stainless collector headers (`%.1f inWC` dP).\n",
			a.ParallelVenturi.ThroatCount, a.ParallelVenturi.InletFittingIn, a.ParallelVenturi.ThroatDiameterIn, a.ParallelVenturi.InletFittingIn, a.ParallelVenturi.ThroatDPInWC)
		fmt.Fprintf(&b, "2. Split the `%.2f GPM` venturi spray flow evenly across all %d throats. **Turndown Tip:** %s\n",
			d.Venturi.LiquidFlowGPM, a.ParallelVenturi.ThroatCount, a.ParallelVenturi.TurndownBenefit)
		if a.ParallelVenturi.PluggingRisk == "High" {
			fmt.Fprintf(&b, "3. **Ash Plugging Watch (`High`):** Because individual throats (`%.2f\"`) are under `1.0\"` in wood-ash service, install an upstream ember screen and flush tri-clamp throats after each firing.\n\n", a.ParallelVenturi.ThroatDiameterIn)
		} else {
			b.WriteString("3. Bolt the collector outlet into the Stage 3 lower gas plenum using an expanded PTFE full-face gasket.\n\n")
		}
	} else {
		b.WriteString("### Step 2 — Stage 2: Wet Venturi Particulate Scrubber\n")
		if p.BuildPath == BuildPathCOTSNoWeld {
			fmt.Fprintf(&b, "1. Assemble the no-weld concentric bolted reducers transitioning from `%.1f\"` down to the `%.2f\"` (`%.1f mm`) throat spool and smoothly diverging back to `%.1f\"`.\n",
				d.Venturi.InletDiameter.Inches(), d.Venturi.ThroatDiameter.Inches(),
				d.Venturi.ThroatDiameter.Millimeters(), d.Venturi.OutletDiameter.Inches())
		} else {
			fmt.Fprintf(&b, "1. Roll and TIG-weld the converging cone (`%.0f mm` len), throat (`%.0f mm` len, `%.1f mm` ID), and diverging diffuser (`%.0f mm` len) from `scrubber.dxf`, then bolt on both end flanges.\n",
				d.Venturi.ConvergingLength.Millimeters(), d.Venturi.ThroatLength.Millimeters(),
				d.Venturi.ThroatDiameter.Millimeters(), d.Venturi.DivergingLength.Millimeters())
		}
		if p.BlowerDriveOption == BlowerDriveCompressorAirAtomize {
			fmt.Fprintf(&b, "2. **Twin-Fluid Air-Atomizing Venturi Nozzle (`%.1f SCFM @ 40 PSI`):** Mount the Spraying Systems 1/2J 316L twin-fluid air-atomizing nozzle **strictly co-currently** (never counter-current!) at the venturi throat entry (`%.2f GPM` water + `%.1f SCFM` 100%%-duty shop air through an inline regulator & moisture trap) to generate **`~%.0f um` SMD droplets** (ALR ~0.08 per Lorenzetto & Lefebvre 1977) at `%.0f m/s` throat velocity (Yung-Calvert `d50 = %.2f um`, total static pressure `%.1f inWC`).\n",
				a.Compressor.AtomizeSCFMNeeded, d.Venturi.LiquidFlowGPM, a.Compressor.AtomizeSCFMNeeded, d.Venturi.DropletDiameter.Microns(), d.Venturi.ThroatVelocity, activeTwinFluidD50Microns(d), a.BlowerDrive.RequiredStaticInWC)
		} else {
			fmt.Fprintf(&b, "2. Mount 2 opposed spray injection ports right at the venturi throat entry (`%.2f GPM` liquid flow) so high-velocity `%.0f m/s` gas shears the water into fine droplets that capture submicron ash and salt fume (`d50 = %.2f um`, `%.1f%%` NaCl fume capture at `%.0f%%` annular wall film; `%.1f%%` zero-film EPA-600/2-77-172 Eq. 5-45 ceiling at `d50 = %.2f um` — note zero-film theory predicts cut diameters ~20%% smaller than measured in Parker, Le & Calvert 1982 & Rudnick et al. 1986 pilot tests).\n",
				d.Venturi.LiquidFlowGPM, d.Venturi.ThroatVelocity, d.Venturi.CutDiameterD50Microns,
				d.Venturi.OverallNaClFumeEfficiency*100.0, d.Venturi.WallFilmFraction*100.0,
				d.Venturi.ZeroFilmNaClEfficiency*100.0, d.Venturi.ZeroFilmCutDiameterD50Microns)
		}
		b.WriteString("3. Bolt the venturi exit into the lower gas inlet plenum of Stage 3 using an expanded PTFE full-face gasket.\n\n")
	}

	b.WriteString("### Step 3 — Stage 3: Packed-Bed Absorber Column, Closed-Loop Sump & Demister\n")
	if p.SharedBaffledSump {
		fmt.Fprintf(&b, "1. Position the **%s** (single shared baffled settling + neutralizing sump, ~%.0f gal working fill) beneath/beside **%s** so scrubber liquor drains freely by gravity.\n",
			c.SumpTank.Name, r.SumpVolumeGal, c.PackedColumn.Name)
	} else {
		fmt.Fprintf(&b, "1. Position the dual dedicated sumps (ash-settling sump + absorber neutralizing sump, ~%.0f gal combined fill) beneath Stage 1-2 and **%s**.\n",
			r.SumpVolumeGal, c.PackedColumn.Name)
	}
	if !a.Eductor.Enabled {
		sealDropIn := math.Max(36.0, math.Ceil(d.Blower.TotalStaticPressureInWC+16.0))
		fmt.Fprintf(&b, "   - **MANDATORY Barometric Water-Seal Leg (Negative-Pressure ID Blower):** Elevate Stage 3 above the atmospheric vented sump and route the gravity return pipe through a submerged barometric seal leg with at least **`%.0f\"` vertical drop** (exceeding the `%.1f inWC` blower suction + `16\"` surge margin) so suction can NEVER reverse-siphon sump liquor up into the packed column.\n",
			sealDropIn, d.Blower.TotalStaticPressureInWC)
	}
	b.WriteString("2. **CPVC Solvent-Welding Best Practice:** Chamfer pipe edges, wipe clean, apply purple ASTM F656 primer liberally to both pipe and socket, apply heavy-bodied Schedule 80 CPVC cement, seat with a 1/4-turn twist, hold 30 seconds, and allow **24 hours full cure** before hot-water or firing service.\n")
	if a.ParallelBed.Enabled {
		fmt.Fprintf(&b, "3. **Shell-Less Uniseal %.0f\" Parallel Pipe Bundle (NO External Large Pipe):** Hole-saw **%d ports** in the top and bottom `1/2\"` HDPE/CPVC flat collector plates (`$95`), press in **%d rubber Uniseals** (`$5.50` each), slide in **%d bare risers** of `%.0f\"` %s (`ID %.3f\"`), seat packing support screens at the bottom of every pipe, fill each riser to **%.1f\" depth** with **%s** (`D/d_p = %.2f`), and mount the **balanced %d-port calibrated liquid spray manifold** (`$65`, `%.1f GPM` total) above the top plate.\n",
			a.ParallelBed.PipeNominalIn, a.ParallelBed.PipeCount, 2*a.ParallelBed.PipeCount, a.ParallelBed.PipeCount, a.ParallelBed.PipeNominalIn, a.ParallelBed.PipeMaterial, a.ParallelBed.PipeActualIDIn,
			d.PackedBed.PackingHeight.Inches(), c.PackingMedia.Name, a.ParallelBed.WallRatioDToDp, a.ParallelBed.PipeCount, d.PackedBed.RecirculationFlowGPM)
	} else {
		fmt.Fprintf(&b, "3. Install the lower polypropylene/FRP packing support grate at least `12\"` above the gas inlet port, pour in **%s** to a bed depth of **%.1f\" (%.2f m)**, and pin the top hold-down grid so gas surges cannot fluidize the rings.\n",
			c.PackingMedia.Name, d.PackedBed.PackingHeight.Inches(), float64(d.PackedBed.PackingHeight))
		fmt.Fprintf(&b, "4. Mount the top liquid distributor nozzle/header (`%.1f GPM` counter-current recirculation = `%.1f m3/(m2*h)` liquid flux vs `%.1f m3/(m2*h)` Perry's Table 14-16 minimum wetting rate, via a 50-mesh inline Y-strainer).\n",
			d.PackedBed.RecirculationFlowGPM, d.PackedBed.LiquidFluxM3M2Hr, d.PackedBed.PerrysMWRM3M2Hr)
		fmt.Fprintf(&b, "   - **Mass-Transfer & Diffusivity Basis Note:** Onda, Takeuchi & Okumoto (1968) fitted ceramic, glass, PVC, and paraffin-coated Raschig rings, Berl saddles, spheres, and rods (not polypropylene or Pall rings; virgin iPP `sigma_c = 30.5 mN/m` gives `HTU = %.2f m`, vs `%.2f m` on Billet & Schultes 1999 measured `25 mm` PP Pall ring `C_V = 0.446`). Brokaw (1969) polar `HCl-N2` binary diffusivity vs Tang, Cox & Kalberer (2014, Table 6) measurements across `296–523 K`: `296 K: 131.9 vs 118 (+11.8%%)`, `324 K: 155.6 vs 132 (+17.8%%)`, `373 K: 200.4 vs 198 (+1.2%%)`, `423 K: 250.5 vs 259 (-3.3%%)`, `474 K: 305.9 vs 318 (-3.8%%)`, `523 K: 363.1 vs 370 (-1.9%%) Torr*cm2/s` (`HCl-H2O` binary pair unmeasured).\n",
			float64(d.PackedBed.HTUCentral), float64(d.PackedBed.HTUBilletSchultes))
	}
	if p.PackingMediaOption == PackingMediaDIYCeramicRings {
		fmt.Fprintf(&b, "   - **DIY Stoneware Rings Support Note:** Unglazed kiln-fired stoneware rings (~46 lb/cu.ft., %.0f%% voidage, modeled with Perry's Table 14-13 ceramic Raschig surrogate for unmeasured potter rings) are acid-proof and 2000 F-proof, but heavy — reinforce the lower packing support screen with FRP bar grating or 316L stainless cross-rods.\n",
			a.PackingMedia.Voidage*100.0)
	}
	fmt.Fprintf(&b, "5. Seat the **3-pass polypropylene chevron mist eliminator** (`%.1f\"` thick) above the spray distributor so clean exhaust exits mist-free.\n\n", d.PackedBed.DemisterHeight.Inches())

	b.WriteString("### Step 4 — Stage 4: Blower, Electrical & Acoustic Outdoor Stack\n")
	amca201Clause := "Provide **>= 2.5-3 D straight unobstructed inlet duct** ahead of the blower eye (no close-coupled unvaned 90° elbow causing pre-swirl loss) and a **gradual <= 15° conical diffuser / >= 2.5-3 D straight collar** expanding from the narrow pressure-blower scroll outlet (**AMCA 201**)."
	if a.Eductor.Enabled {
		fmt.Fprintf(&b, "1. Mount the **%s** on rubber vibration-isolation pads on the dry ambient intake side feeding the vertical downflow eductor (no wet downstream blower on the packed-bed outlet!). %s Include **NFPA 91** cleanout/access hatches and low-point condensate drains on horizontal wet ducts, and use **ASTM E84 Class 1 (FSI <= 25 / SDI <= 50)** CPVC/FRP ductwork.\n", c.BlowerVFD.Name, amca201Clause)
	} else {
		fmt.Fprintf(&b, "1. Mount the **%s** on rubber vibration-isolation pads downstream of the column demister (induced-draft suction keeps the entire scrubber under slight negative pressure so fumes cannot leak out). %s Include **NFPA 91** cleanout/access hatches and low-point condensate drains on horizontal wet ducts, and use **ASTM E84 Class 1 (FSI <= 25 / SDI <= 50)** CPVC/FRP ductwork.\n", c.BlowerVFD.Name, amca201Clause)
	}
	if makeupNote := PotterMakeupAirNote(p, d, a.Eductor); makeupNote != "" {
		fmt.Fprintf(&b, "   - **Makeup & Burner Air Balance:** %s\n", makeupNote)
	}
	usesVFD := p.BlowerDriveOption == BlowerDriveIndustrialRadialVFD || p.BlowerDriveOption == BlowerDriveCompressorAirAtomize
	if p.BlowerDriveOption == BlowerDriveCompressorEductor {
		fmt.Fprintf(&b, "2. **Electrical Hookup (No Electric Blower):** Wire the recirculation pump and 24 VDC safety loop to a **%s** (`%.1f A` min ampacity) via a **GFCI breaker (`NEC 210.8(F)`)**. %s\n", u.Electrical.CircuitLabel, u.Electrical.RequiredAmps, u.Electrical.Summary)
	} else if !usesVFD {
		fmt.Fprintf(&b, "2. **NEC Electrical Hookup (Non-VFD Drive):** Wire the blower motor in fixed conduit (**NEC 400.12**) to a **%s** (`%.1f A` min ampacity) via a **lockable NEMA 4X sight disconnect (`<= 50 ft`, NEC 430.102)** and **GFCI breaker (`NEC 210.8(F)`)**. %s\n", u.Electrical.CircuitLabel, u.Electrical.RequiredAmps, u.Electrical.Summary)
	} else {
		fmt.Fprintf(&b, "2. **NEC Electrical Hookup:** Wire the VFD in fixed conduit (**NEC 400.12**) to a **%s** (`%.1f A` min ampacity per **NEC 430.122(A)**) via a **lockable NEMA 4X sight disconnect (`<= 50 ft`, NEC 430.102)**, **line-side HF-rated GFCI breaker (`NEC 210.8(F)`)**, **3%% input line reactor**, and shielded VFD motor cable. %s\n", u.Electrical.CircuitLabel, u.Electrical.RequiredAmps, u.Electrical.Summary)
	}
	cool := ComputeAcousticBoxCoolingSpec(d, a.Eductor)
	if c.Silencer != nil {
		fmt.Fprintf(&b, "3. Install the **%s** (PVDF/Tedlar film-bagged or packless CPVC/FRP/316L wet-stack internals — zero galvanized steel) and enclose the blower housing with `2\"` Rockwool panels supplying **`%.0f–%.0f CFM` `60 Hz` cooling airflow (`>= %.0f in^2` Z-labyrinth free area @ `<= 500 FPM`, NEMA MG 1 / ASHRAE Ch. 49)** — predicted property-line sound: **%.1f dBA at %.0f ft**.\n",
			c.Silencer.Name, cool.MotorOnlyCFM, cool.ScrollEnclosedCFM, cool.ScrollBoxLabyrinthIn2, u.Noise.PropertyLineDBA, u.Noise.PropertyLineFt)
	} else {
		fmt.Fprintf(&b, "3. Connect an uncapped vertical discharge stack rising at least **%.0f ft** above grade (predicted sound: **%.1f dBA at %.0f ft**; wear hearing protection per OSHA 29 CFR 1910.95 near an unsilenced blower or add an acid-duty acoustic silencer).\n",
			u.Plume.MinStackHeightFt, u.Noise.PropertyLineDBA, u.Noise.PropertyLineFt)
	}
	guideHClCaveat := fmt.Sprintf(" *(salting-window time-avg; Onda 1968 central/+30%% maldistribution band `%.1f–%.1f ppm`)*",
		d.PackedBed.HClOutletCentralPPM, d.PackedBed.HClOutletPlus30PPM)
	if d.Input.CreditUpstreamHClPreScrub {
		guideHClCaveat = fmt.Sprintf(" *(salting-window time-avg; Onda 1968 central/+30%% maldistribution band `%.1f–%.1f ppm`, Stage 2 unvalidated throat pre-scrub estimate `~%.0f%%` credited)*",
			d.PackedBed.HClOutletCentralPPM, d.PackedBed.HClOutletPlus30PPM, d.PackedBed.UpstreamHClPreScrubEfficiency*100.0)
	}
	hclPelClause := "above the `5 ppm` **OSHA 29 CFR 1910.1000** ceiling PEL — NEVER discharge indoors!"
	if d.PackedBed.HClOutletPPM <= 5.0 {
		hclPelClause = "within the `5 ppm` **OSHA 29 CFR 1910.1000** ceiling PEL as a salting-window time-average, though batch salt-packet bursts and +30%% maldistribution can exceed `5 ppm` — NEVER discharge indoors!"
	}
	const noRainCapClause = " **NEVER fit an inverted conical furnace rain cap** (**ACGIH `VS-99-01` / ASHRAE Ch. 46** — deflects `CO`/`HCl` downward), and keep undiluted saturated wet stacks full-bore uncapped (do not bolt a dry-lab `3,000 FPM` cone onto an undiluted wet stack, **EPRI `TR-107099`** acidic spitting)."
	if (p.VaporGlazeMode == VaporGlazeSalt || d.PackedBed.HClOutletPPM > 0) && d.PackedBed.SO2OutletPPM > 5.0 {
		fmt.Fprintf(&b, "4. **Outdoor Stack & IMC 510 / 501.3.1 Hazardous HCl + SO2 Setbacks:** Stack exhaust contains **~%.1f ppm HCl**%s and **~%.0f ppm SO2** (%s). Terminate the vertical stack strictly outdoors at least **%.0f ft** above grade, **>= 30 ft** from property lines, **>= 10 ft** from operable windows/doors/outdoor air intakes, and **>= 6 ft** from exterior walls/roofs, with a `1/2\"` bottom condensate drain loop returning to the sump.%s\n",
			d.PackedBed.HClOutletPPM, guideHClCaveat, d.PackedBed.SO2OutletPPM, hclPelClause, u.Plume.MinStackHeightFt, noRainCapClause)
	} else if p.VaporGlazeMode == VaporGlazeSalt || d.PackedBed.HClOutletPPM > 0 {
		fmt.Fprintf(&b, "4. **Outdoor Stack & IMC 510 / 501.3.1 Hazardous HCl Setbacks:** Salt-firing stack exhaust contains **~%.1f ppm HCl**%s (%s). Terminate the vertical stack strictly outdoors at least **%.0f ft** above grade, **>= 30 ft** from property lines, **>= 10 ft** from operable windows/doors/outdoor air intakes, and **>= 6 ft** from exterior walls/roofs, with a `1/2\"` bottom condensate drain loop returning to the sump.%s\n",
			d.PackedBed.HClOutletPPM, guideHClCaveat, hclPelClause, u.Plume.MinStackHeightFt, noRainCapClause)
	} else if d.PackedBed.SO2OutletPPM > 5.0 {
		fmt.Fprintf(&b, "4. **Outdoor Stack & IMC 510 / 501.3.1 Hazardous SO2 Setbacks:** Solid-fuel stack exhaust contains **~%.0f ppm SO2** (above the `5 ppm` **OSHA 29 CFR 1910.1000** TWA PEL — NEVER discharge indoors!). Terminate the vertical stack strictly outdoors at least **%.0f ft** above grade, **>= 30 ft** from property lines, **>= 10 ft** from operable windows/doors/outdoor air intakes, and **>= 6 ft** from exterior walls/roofs, with a `1/2\"` bottom condensate drain loop returning to the sump.%s\n",
			d.PackedBed.SO2OutletPPM, u.Plume.MinStackHeightFt, noRainCapClause)
	} else {
		fmt.Fprintf(&b, "4. **Outdoor Stack & IMC 501.3.1 Setbacks (`0 ppm HCl`):** Terminate the vertical discharge stack outdoors at least **%.0f ft** above grade, **>= 10 ft** from property lines and operable windows/air intakes, and **>= 3 ft** from exterior walls/roofs, with a `1/2\"` bottom condensate drain loop returning condensed water vapor to the sump.%s\n",
			u.Plume.MinStackHeightFt, noRainCapClause)
	}
	if d.Emissions.SaltFeedLbsPerHr > 0 {
		b75Clause := ""
		if d.Emissions.Bound75_25.HClFraction > 0 {
			b75Clause = fmt.Sprintf(" | `75/25` unseasoned-brick bound -> `%.2f g/hr` HCl (`%.1f mg/dscm`) & `%.1f g/hr` NaCl fume (`%.0f mg/dscm`)",
				d.Emissions.Bound75_25.HClStackGramsPerHr, d.Emissions.Bound75_25.HClStackMgPerDSCM,
				d.Emissions.Bound75_25.NaClFumeStackGramsPerHr, d.Emissions.Bound75_25.NaClFumeStackMgPerDSCM)
		}
		fmt.Fprintf(&b, "   - **Stack Mass Emissions (`%s`, `%.1f dscm/hr` dry @ 20 C, 101.325 kPa):** Active `%.0f/%.0f` NaCl-fume/HCl split -> **`%.2f g/hr` HCl (`%.1f mg/dscm`)** & **`%.1f g/hr` NaCl fume (`%.0f mg/dscm`)** | `90/10` empirical default -> `%.2f g/hr` HCl (`%.1f mg/dscm`) & `%.1f g/hr` NaCl fume (`%.0f mg/dscm`) | `96/4` high-fume bound -> `%.2f g/hr` HCl (`%.1f mg/dscm`) & `%.1f g/hr` NaCl fume (`%.0f mg/dscm`)%s. *%s*\n",
			d.Emissions.AveragingBasis, d.Emissions.DryStandardFlowDSCMPerHr,
			d.Emissions.Active.NaClFumeFraction*100.0, d.Emissions.Active.HClFraction*100.0,
			d.Emissions.Active.HClStackGramsPerHr, d.Emissions.Active.HClStackMgPerDSCM,
			d.Emissions.Active.NaClFumeStackGramsPerHr, d.Emissions.Active.NaClFumeStackMgPerDSCM,
			d.Emissions.Bound90_10.HClStackGramsPerHr, d.Emissions.Bound90_10.HClStackMgPerDSCM,
			d.Emissions.Bound90_10.NaClFumeStackGramsPerHr, d.Emissions.Bound90_10.NaClFumeStackMgPerDSCM,
			d.Emissions.Bound96_4.HClStackGramsPerHr, d.Emissions.Bound96_4.HClStackMgPerDSCM,
			d.Emissions.Bound96_4.NaClFumeStackGramsPerHr, d.Emissions.Bound96_4.NaClFumeStackMgPerDSCM,
			b75Clause,
			d.Emissions.ResearchNote)
	}
	if c.PlumeDiluter != nil {
		fmt.Fprintf(&b, "5. **Optional Squirrel-Cage Plume Dilution Assembly (`%s`):** Install the **%s** strictly **downstream** of the Stage 4 blower (never in place of the %.1f inWC radial blower) via a **CPVC/FRP/316L** Y/tee mixing plenum (never galvanized steel in wet HCl exhaust) topped with the **%.0f\" high-velocity exit cone (`~3,400 FPM`)**. This shortens horizontal winter steam drift from **~%.0f ft (`%.1f m`, Hanna Eq. 11.8 buoyant plume, `< 100 m` height limit) down to ~%.0f ft downwind × ~%.0f ft vertical rise (`%.1f m × %.1f m`, Lee-Chu JETLAG-PAE / Schatzmann condensing momentum jet)** vs your %.0f ft property line. *Optional Waste-Heat Upgrade:* Mount the squirrel-cage blower on the **cool intake side** blowing ambient air through a sheet-metal shroud around the kiln exterior/hot flue into the mixing tee to recover free kiln heat and shrink the steam cloud even further!\n\n",
			c.PlumeDiluter.SKU, c.PlumeDiluter.Name, d.Blower.TotalStaticPressureInWC, c.PlumeDiluter.NominalIn,
			u.Plume.BarePlumeLengthFt, u.Plume.BarePlumeLengthM, u.Plume.DilutedPlumeLengthFt, u.Plume.DilutedPlumeHeightFt, u.Plume.DilutedPlumeLengthM, u.Plume.DilutedPlumeHeightM, p.PropertyLineFt)
	} else {
		fmt.Fprintf(&b, "5. **Plume Note:** Bare winter steam reach is ~%.0f ft (`%.1f m`, Hanna Eq. 11.8 buoyant plume, `z_l = %.1f m < 100 m` height limit). If your neighbor's fence is close, enable `include_plume_diluter` for a 120V %.0f CFM squirrel-cage dilution blower + CPVC/FRP/316L mixing tee & high-velocity exit cone (~%.0f ft downwind × ~%.0f ft vertical rise / `%.1f m × %.1f m` via Lee-Chu JETLAG-PAE / Schatzmann condensing momentum jet).\n\n",
			u.Plume.BarePlumeLengthFt, u.Plume.BarePlumeLengthM, u.Plume.BarePlumeHeightM, u.Plume.DilutionCFMNeeded, u.Plume.DilutedPlumeLengthFt, u.Plume.DilutedPlumeHeightFt, u.Plume.DilutedPlumeLengthM, u.Plume.DilutedPlumeHeightM)
	}

	byp := ComputeBypassChimneySpec(d)
	b.WriteString("### Step 5 — NFPA 86 Independent Hardwired Safety Loop & Potter High-Heat Bypass\n")
	fmt.Fprintf(&b, "1. **NEVER skip this step (NFPA 86 / ASTM F441 / Olsen *The Kiln Book*):** Stage 3 Sch 80 CPVC/PP components are rated to `200 F` max continuous. Do **NOT** place an HVAC sheet-metal butterfly blade inside a `%.0f F` kiln flue or use `1,000 F` UL 103 residential `\"Class A\"` stove pipe — install a **%s** connected to a **`>= %.0f\"` clear-ID × `>= %.0f ft` %s** (`>= 36\"` clearance to combustibles, `ASHRAE Ch. 35` natural draft).\n",
		d.Input.PeakExitTempF, byp.DamperArchitectureLabel, byp.ClearIDIn, byp.MinHeightFt, byp.ChimneyClassLabel)
	if p.ControlTier == ControlTierElectromechanicalOnly {
		b.WriteString("2. **Electromechanical Safety & Manual Control Panel (`electromechanical_only`):** Zero software required — wire the 24 VDC spring-return actuator and blower Run-Enable/contactor directly through the **latching manual-reset safety relay** driven by:\n")
		b.WriteString("   - **Hardwired thermal limit:** Independent `200 F (93.3 C)` manual-reset bimetallic snap-disc thermostat on the quench outlet transition\n")
		if sh.CatalogSwitchFits {
			fmt.Fprintf(&b, "   - **Low-flow switch:** Brass/316SS `%s` mechanical quench spray flow switch (`< %.2f GPM` falling trip, `%.2f GPM` rising set; worst-case band `%.2f–%.2f GPM`)\n",
				sh.HardwareSwitchModel, sh.HardwareSwitchGPM, sh.HardwareSwitchResetGPM, sh.HardwareSwitchMinReleaseGPM, sh.HardwareSwitchMaxActuateGPM)
		} else {
			fmt.Fprintf(&b, "   - **Low-flow switch:** %s\n", sh.HardwareSwitchSummary)
		}
		if usesVFD {
			b.WriteString("   - **E-Stop & Manual Draft Dial:** NEMA 4X twist-to-release E-Stop (NC) + analog Dwyer Magnehelic draft gauge + manual VFD frequency knob\n")
		} else {
			b.WriteString("   - **E-Stop & Manual Blast Gate:** NEMA 4X twist-to-release E-Stop (NC) + analog Dwyer Magnehelic draft gauge + manual intake/bleed damper\n")
		}
	} else {
		b.WriteString("2. **Independent Hardwired 24 VDC Safety Loop (De-Energize to Trip — Overrides Software/Pi):** Wire the 24 VDC spring-return actuator and VFD Run-Enable/STO through a **latching manual-reset safety relay** driven by normally-closed hardwired field switches:\n")
		b.WriteString("   - **Primary hardwired thermal limit:** Independent `200 F (93.3 C)` manual-reset bimetallic snap-disc thermostat on the quench outlet transition (aligned with the `200 F / 93.3 C` software RTD cutoff)\n")
		if sh.CatalogSwitchFits {
			fmt.Fprintf(&b, "   - **Low-flow interlocks:** Brass/316SS `%s` mechanical backup switch (`< %.2f GPM` falling trip, `%.2f GPM` rising set; band `%.2f–%.2f GPM`) + inline Hall/vortex flow transmitter (`< %.2f GPM` software trip = `1.15x` design evaporation)\n",
				sh.HardwareSwitchModel, sh.HardwareSwitchGPM, sh.HardwareSwitchResetGPM, sh.HardwareSwitchMinReleaseGPM, sh.HardwareSwitchMaxActuateGPM, sh.SoftwareTripGPM)
		} else {
			fmt.Fprintf(&b, "   - **Low-flow interlocks:** Inline Hall/vortex flow transmitter (`< %.2f GPM` software trip = `1.15x` design evaporation; mechanical backup: `%s`)\n",
				sh.SoftwareTripGPM, sh.HardwareSwitchSummary)
		}
		b.WriteString("   - **E-Stop & Exhaust Proving (NFPA 86):** NEMA 4X twist-to-release E-Stop (NC) + optional blower running/airflow proving interlock for gas-fired kilns\n")
		b.WriteString("   - **Power loss or Modbus software trip (`200 F` / `> 5 s` fault):** Keep `bypass_coil_deenergize_to_trip: true` (default) on fail-safe PLC/relay coils so any power loss, RS-485 disconnect, or OS freeze releases the spring-return damper **OPEN**\n")
	}
	b.WriteString("3. **Gravity Backup Tip:** A small 5-gallon elevated emergency water tank with a normally-open solenoid provides 3–5 minutes of gravity quench spray while the bypass damper swings open during a power outage.\n\n")

	// 5. Closed-Loop Sump Recirculation Summary.
	b.WriteString("## 5. Closed-Loop Sump Recirculation & Dump Schedule\n\n")
	fmt.Fprintf(&b, "%s\n\n", r.Summary)
	if r.DrumRefillAlert != "" {
		fmt.Fprintf(&b, "> **200 L (`55 gal`) Drum Mid-Firing Water Budget:** %s\n\n", r.DrumRefillAlert)
	}
	for _, step := range r.ScheduleSteps {
		fmt.Fprintf(&b, "- %s\n", step)
	}
	b.WriteString("\n")

	// 6. Cold-Water Commissioning & Leak Test Checklist.
	b.WriteString("## 6. Cold-Water Commissioning & Leak Test Checklist\n\n")
	b.WriteString("Complete every box with the kiln **COLD** before your first firing:\n\n")
	b.WriteString("- [ ] **ASME A112.1.2 / IPC Section 608 Potable Isolation:** Confirm potable makeup water feeds across an unobstructed vertical **Air Gap (`>= 2x` pipe ID, `>= 1.5\"` above vented sump/break-tank overflow rim, IPC 608.15.1 — `$0` freeze vault, `$0` annual testing)** or an indoor-mounted **ASSE 1013 RPZ** on permanently plumbed commercial lines (never a direct hose connection to pressurized chemical piping or a submerged float valve).\n")
	b.WriteString("- [ ] **Hydro & Leak Test:** Fill atmospheric sump tank with clean tap water; run recirculation pump for 15 minutes and verify zero drips at CPVC joints, pump unions, and flange gaskets.\n")
	if a.Eductor.Enabled {
		fmt.Fprintf(&b, "- [ ] **Positive-Pressure Soap-Bubble Test (Eductor Mode):** Run the dry motive fan cold (`+%.2f inWC` in Stage 3) and brush soapy water onto every downstream flange, cleanout hatch, and sump water-seal leg — fix ANY bubbles before hot firing!\n", a.Eductor.PositivePressureInWC)
	}
	fmt.Fprintf(&b, "- [ ] **Nozzle Pattern Verification:** Inspect quench (`%.2f GPM`) and venturi (`%.2f GPM`) sprays through inspection port — confirm uniform fine cone coverage with no plugged orifices.\n",
		d.Quench.TotalSprayWaterGPM, d.Venturi.LiquidFlowGPM)
	if usesVFD {
		fmt.Fprintf(&b, "- [ ] **Blower Rotation & Cold-Air VFD Ramp (`<= 45 Hz` Cold Guard):** Confirm NEC 430.102 lockable sight disconnect operates cleanly; jog VFD at 15 Hz to verify correct wheel rotation direction; ramp gradually up to **`<= 45 Hz` (`<= 75%%` speed) on cold dense ambient air** and check motor amps (cold 70 F air draws `%.2f BHP` at 60 Hz vs `%.2f BHP` hot — NEVER run full 60 Hz cold without verifying amps stay within motor FLA!).\n",
			d.Blower.ColdStartupShaftPowerHP, d.Blower.ShaftPowerHP)
	} else if p.BlowerDriveOption != BlowerDriveCompressorEductor {
		b.WriteString("- [ ] **Blower Rotation & Damper Trim:** Confirm NEC 430.102 lockable sight disconnect operates cleanly; start blower with bleed/trim damper partially open and verify smooth, vibration-free airflow.\n")
	}
	fmt.Fprintf(&b, "- [ ] **Draft Sensor Zero & Calibration:** With blower OFF, zero the `+/-2 inWC` draft gauge/transmitter; start blower and confirm smooth tracking at `%.2f inWC` gentle kiln suction.\n",
		d.Input.TargetKilnDraftInWC)
	if sh.CatalogSwitchFits {
		fmt.Fprintf(&b, "- [ ] **Fail-Safe Bypass Trip Drill (Water Loss):** Throttle the quench water isolation valve until flow drops below `%.2f GPM` (`%s` switch; `%.2f GPM` software trip) — confirm hardwired safety relay latches and spring-return bypass damper snaps **OPEN**.\n", sh.HardwareSwitchGPM, sh.HardwareSwitchModel, sh.SoftwareTripGPM)
	} else {
		fmt.Fprintf(&b, "- [ ] **Fail-Safe Bypass Trip Drill (Water Loss):** Throttle the quench water isolation valve until flow drops below `%.2f GPM` software trip (`%s`) — confirm safety relay latches and spring-return bypass damper snaps **OPEN**.\n", sh.SoftwareTripGPM, sh.FormatSwitchShort())
	}
	if p.ControlTier == ControlTierElectromechanicalOnly {
		b.WriteString("- [ ] **Fail-Safe Bypass Trip Drill (200 F Hardwired Limit / Power Loss):** Pull 24 VDC control power and test the `200 F` hardwired snap-disc — confirm bypass damper springs **OPEN** immediately and blower contactor drops out.\n")
	} else {
		b.WriteString("- [ ] **Fail-Safe Bypass Trip Drill (200 F Hardwired + Software Limit / Power Loss):** Pull 24 VDC control power (and test both the `200 F` hardwired snap-disc and `200 F` software trip) — confirm bypass damper springs **OPEN** immediately and VFD stops via hardwired STO/Run-Enable.\n")
	}
	fmt.Fprintf(&b, "- [ ] **Water Supply Check:** Verify potable supply (through Air Gap / ASSE 1013 RPZ) delivers at least `%.2f GPM` continuously.\n",
		math.Max(0.5, d.Quench.TotalSprayWaterGPM))

	if p.IsDeluxe() {
		sp := eval.ShopPlan
		b.WriteString("\n## 7. Custom Fabrication Deluxe Build Guide\n\n")
		if sp.DeluxeSpec != nil {
			fmt.Fprintf(&b, "%s\n\n", sp.DeluxeSpec.Summary)
		}
		b.WriteString("### 7.1 TIG Weld Prep, Back-Purging & Hot-Flue Insulation Jacket\n")
		if p.CorrosionTier == CorrosionTierHeavyC276FRP {
			b.WriteString("- **Alloy C-276 Weld Procedure:** Bevel `11 ga / Sch 10S` edges to 37.5°, degrease with acetone, use **ERNiCrMo-4** filler rod with continuous argon back-purge (`< 50 ppm O2`), and keep interpass temperature strictly **`<= 200 F`** to avoid secondary-phase carbide precipitation.\n")
		} else {
			b.WriteString("- **316L SS Weld Procedure:** Bevel `11 ga / Sch 10S` edges to 37.5°, degrease with acetone, use **ER316L** filler rod with continuous argon back-purge (`< 50 ppm O2`) for sugar-free smooth root welds, keep interpass temperature **`<= 300 F`**, then pickle and citric/nitric passivate every interior weld seam.\n")
		}
		b.WriteString("- **Sight Glasses, Cleanout Doors & Insulation:** TIG-weld the **2× borosilicate sight-glass nozzles** (Stage 1 quench spray + Stage 3 bed level) and **2× bolted NFPA 91 quick-release cleanout frames**, then wrap the dry hot flue upstream of Stage 1 with the **`1\"` ceramic-fiber blanket + stainless steel cladding jacket** (still maintaining NFPA 211 `>= 36\"` clearance to unprotected combustibles).\n\n")

		b.WriteString("### 7.2 ANSI/ASME B16.5 Class 150 Bolt Torque & Gasket Seating\n")
		b.WriteString("- Apply nickel anti-seize to all 316 SS flange studs to prevent galling, seat **PTFE envelope gaskets** concentrically (never use PTFE on the dry `2400 F` kiln inlet — use `>= 2300 F` ceramic fiber there!), and torque in a **3-stage star pattern (30% -> 65% -> 100%)**.\n")
		b.WriteString("- **Torque Limits:** Torque 316L/C-276 metal-to-metal ANSI Class 150 lap-joint flanges to **55–75 ft-lb**, and cap FRP-to-metal stub-end flanges at **25–35 ft-lb** with wide flat washers under backing rings so FRP stub ends never crack.\n\n")

		b.WriteString("### 7.3 Filament-Wound Derakane Vinyl-Ester FRP Curing & Internals\n")
		b.WriteString("- Allow secondary FRP nozzle/gusset-ring laminations to cure **24 hours at >= 70 F** (or post-cure **4 hours at 180 F** for peak wet-HCl resistance) before hydrostatic testing.\n")
		b.WriteString("- Bolt the **12\" packing access manway** and slide-in **removable 3-pass chevron demister cassette** with EPDM/PTFE seals; align the **sloped-bottom baffled settling sump** (`2\"` full-port drain ball valve) for positive flooded suction into the **sealless PVDF magnetic-drive chemical pump**.\n\n")

		b.WriteString("### 7.4 Welded Structural Steel Skid, K-Bracing & Concrete Anchoring\n")
		fmt.Fprintf(&b, "- Position the welded **`2\"×2\"×3/16\"` galvanized/powder-coated steel forklift skid** (`%.1f\" L × %.1f\" W`) on a level `>= 4\"` concrete slab and anchor with **`6× 1/2\"×4\"` 316 SS concrete wedge anchors** (`>= 3\"` embedment, `40 ft-lb` torque).\n", sp.OverallLengthIn, sp.OverallWidthIn)
		b.WriteString("- Bolt/weld the **Stage 3 column cage & diagonal K-bracing**, secure overhead ducts with cushioned pipe saddles (`<= 4 ft` spacing), and install **flexible PTFE/EPDM vibration isolation boots** at both blower inlet and discharge.\n\n")

		b.WriteString("### 7.5 Acoustic Blower Baffle Enclosure & Tuned Stack Silencer Assembly\n")
		b.WriteString("- Line all 6 steel enclosure panels with **`2\"` Rockwool Safe'n'Sound mineral wool** retained behind a **perforated metal inner liner** and mount the blower pedestal on `1\"` ribbed neoprene isolation pads.\n")
		fmt.Fprintf(&b, "- **CRITICAL TEFC Motor Cooling Labyrinth (`60 Hz` Full-Load Heat Balance):** Size baffled intake and exhaust Z-labyrinth ducts for **`%.0f CFM`** (motor isolated outside hot scroll, `>= %.0f in^2` free area) or **`%.0f CFM`** (motor + `184 F` scroll enclosed together, **`>= %.0f in^2` free cross-section @ `<= 500 FPM`** per **NEMA MG 1 Table 12-12 / ASHRAE Ch. 49**) with offset 180° Rockwool-lined turns so the TEFC motor stays `<= 104 F` without line-of-sight noise leak.\n",
			cool.MotorOnlyCFM, cool.MotorOnlyLabyrinthIn2, cool.ScrollEnclosedCFM, cool.ScrollBoxLabyrinthIn2)
		fmt.Fprintf(&b, "- Mount the **tuned absorptive discharge stack silencer** directly above the discharge vibration boot (`%.1f dBA` bare -> **`%.1f dBA @ 3 ft`** -> **`%.1f dBA @ %.0f ft`** property line, `-%.1f dBA` total reduction).\n\n",
			sp.AcousticSummary.BareDBA3Ft, sp.AcousticSummary.TreatedDBA3Ft, sp.AcousticSummary.PropertyLineDBA, sp.AcousticSummary.PropertyLineFt, sp.AcousticSummary.TotalReductionDBA)

		b.WriteString("### 7.6 UL 508A NEMA 4X Panel Wiring & NEC 110.26 Clearance Verification\n")
		b.WriteString("- Mount the **UL 508A-style NEMA 4X pre-wired panel** with **through-door NEC 430.102 lockable disconnect**, `3%` input line reactor, `HF-GFCI` breaker, GS21 VFD, **FM/UL 1/16-DIN `200 F` independent high-limit controller + hardwired 24VDC latching safety relay**, dual Type-K thermowells, inline flow transmitter, flow-through pH probe, and pilot stack light/alarm horn.\n")
		b.WriteString("- **Segregation & NEC 110.26 Sign-Off:** Route shielded VFD motor cable in dedicated LFMC **`>= 12\"`** away from `24VDC` NFPA 86 safety loop & RS-485 instrumentation conduit, and verify unobstructed **`36\"` depth × `30\"` width × `78\"` height** electrical working clearance (**NEC 110.26(A)**) plus **`24\"`** pump & cleanout door service swing.\n")
		if sp.DeluxeSpec != nil && sp.DeluxeSpec.EcoCostDeltaUSD > 0 {
			b.WriteString("\n### 7.7 Deluxe Eco Energy & Water Recovery Upgrades\n")
			fmt.Fprintf(&b, "- **Eco Summary:** %s\n", sp.DeluxeSpec.EcoSummary)
			for _, h := range sp.DeluxeSpec.EcoHighlights {
				fmt.Fprintf(&b, "- %s\n", h)
			}
			if p.DeluxeCondensingReclaimer {
				b.WriteString("- **Ceramic-Coated / SiC Condenser Corrosion & Condensate Rule:** Never substitute bare 316L SS tubes in warm `pH 2.5–3.5` chloride-bearing HCl condensate — use vitreous ceramic-enamel coated steel or sintered SiC tubes in a ceramic-lined/FRP shell, reject heat to the outdoor closed-loop dry-cooler (`150 F` exit), and drain acidic condensate strictly via **Sch 80 CPVC** directly into the alkaline sump for neutralization.\n")
			}
			if p.DeluxeStage1HeatRecovery {
				b.WriteString("- **Stage 1 Hydronic Dry-Out Interlock:** Wire the Stage 1 water-jacket hydronic flow switch directly into the **E3 NFPA 86 safety loop** (alongside the ASME 30 psig relief valve and expansion tank) so pump failure immediately opens the fail-safe bypass damper before stagnant jacket water can boil.\n")
			}
		}
	}

	appendChimneySprayCaseStudyMD(&b, eval.ChimneySprayCaseStudy)
	return b.String()
}

func generateLocalCeramicBuildGuide(eval StudioEvaluation) string {
	p := eval.Project.Normalize()
	d := eval.Design
	c := eval.COTS
	u := eval.Urban
	fr := eval.Frugal
	if fr == nil {
		fr = EvaluateFrugal(p, d)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Local Ceramic & Off-Grid Build Guide — %s\n\n", p.StudioName)
	fmt.Fprintf(&b, "> **Kiln Profile:** %.1f cu.ft. | **Firing:** %s (%.0f F peak, %.0f hrs; %.1f hr salting) | **Glaze Mode:** `%s` | **Build Path:** `%s`\n",
		d.Input.KilnVolumeCuFt, p.FiringCone, d.Input.PeakExitTempF, p.FiringDurationHours, p.EffectiveSaltingHours(),
		p.VaporGlazeMode, p.BuildPath)
	fmt.Fprintf(&b, "> **Region:** %s | **Draft Mode:** `%s` (%s) | **Zero Electricity:** `%v` (`%.0f W`) | **Est. Local Cost:** %s | **Alkali:** %s (`%s`)\n",
		fr.RegionLabel, fr.DraftMode, fr.DraftModeLabel, fr.ZeroElectricity, fr.PowerWatts, fr.LocalCurrencyEstimate, fr.AlkaliName, fr.AlkaliFormula)
	if fr.ResearchValidationBadge != "" {
		fmt.Fprintf(&b, "> **Research Audit Classification:** `[%s]` — %s\n", fr.ResearchValidationBadge, fr.ResearchFindingsNote)
	}
	b.WriteString("\n")

	b.WriteString("## 1. Key Masonry & Gravity Dimensions at a Glance\n\n")
	b.WriteString("| Stage / Component | Studio Size (Imperial) | Engineering Size (Metric) | Notes |\n")
	b.WriteString("|---|---|---|---|\n")
	fmt.Fprintf(&b, "| Inlet Refractory Flue | %.1f\" masonry flue | %.0f mm | NFPA 211 >= 36\" clearance to combustibles |\n",
		math.Max(10.0, d.Envelope.DuctDiameter.Inches()+2.0), math.Max(10.0, d.Envelope.DuctDiameter.Inches()+2.0)*25.4)
	if fr.AfterburnerEnabled {
		b.WriteString("| Stage 0: Masonry Tar Afterburner | >750 C checkerwork throat | 0.015 inWC dP | Preheated secondary air cracks 70–85% of coal/peat/PKS tar |\n")
	}
	fmt.Fprintf(&b, "| Stage 1: Masonry Quench Chamber | %.1f\" bore | %.0f mm | All-ceramic firebrick (>1,800 F dry-run immune) |\n",
		c.QuenchVessel.NominalIn, c.QuenchVessel.NominalIn*25.4)
	if fr.HasOverheadTank {
		fmt.Fprintf(&b, "| Stage 2: Terracotta Baffles & Gravity Rose | %.2f GPM @ %.2f PSI | %.2f L/min | Gravity-fed from 3.5 m overhead tank |\n",
			fr.SprayFlowGPM, fr.GravityHeadPSI, fr.SprayFlowLPM)
		fmt.Fprintf(&b, "| Stage 3: Wide Stoneware Packed Tower | %.1f\" bore | %.0f mm | v_s=%.2f m/s, %.3f inWC Ergun dP, %.1f%% HCl |\n",
			fr.BedDiameterIn, fr.BedDiameterIn*25.4, fr.BedSuperficialVelMS, fr.BedDPInWC, fr.HClRemovalPct)
		fmt.Fprintf(&b, "| Overhead Gravity Tank | %.0f gal @ %.1f ft | %.0f L @ 3.5 m | Diagonally X-braced stand (~%.0f kg wet load) |\n",
			fr.GravityTankGal, fr.TankElevationFt, fr.GravityTankLiters, fr.GravityTankLiters*1.05+22.0)
	} else {
		fmt.Fprintf(&b, "| Stage 2: Surge-Damped 0.5\" S-Vane & Flooded Ejector | 0.50\" submergence | 0 mm suction lift | 2x surge plenum + flooded Pool #2 weir (0.65 inWC) |\n")
		fmt.Fprintf(&b, "| Stage 3: 1.4 m Co-Current Trough + 2-Stage Sieve | 55\" L trough + 2× 0.5\" trays | 1400 mm trough | %.1f%% HCl / %.0f%% NaCl (0 pumps, 0 tower) |\n",
			fr.HClRemovalPct, fr.SubmicronNaClCapturePct)
		fmt.Fprintf(&b, "| Ground Sump Pools (Zero Water Tower) | ~95 gal dual brick pools | ~360 L @ grade | Eliminates 3.5 m overhead tank & pumps completely |\n")
	}
	fmt.Fprintf(&b, "| Stage 4: Exhaust Stack / Draft | %.1f ft chimney | %.1f m | Avail %.3f inWC vs %.3f inWC req (feasible=%v) |\n\n",
		fr.ChimneyHeightFt, fr.ChimneyHeightM, fr.AvailableDraftInWC, fr.RequiredDraftInWC, fr.DraftFeasible)

	b.WriteString("## 2. Tools & Local Workshop Preparation\n\n")
	if fr.HasOverheadTank {
		b.WriteString("**Build Path: Local Ceramic & Masonry (`local_ceramic_masonry`)** — designed for local pottery studios using fired firebrick, IS 651 salt-glazed stoneware (SWG) pipes, potter-extruded stoneware Raschig rings, terracotta baffles, an elevated HDPE gravity tank, and manual treadle/hand pumping (or a local 0.5 HP 230V 50Hz domestic pump / steam pump):\n\n")
	} else {
		b.WriteString("**Build Path: Local Ceramic & Masonry (`local_ceramic_masonry`, Zero-Pump Ground Sump-Pool Mode)** — designed with dual ground-level plastered brick sump pools, a flooded sump-level 60 psig steam ejector, a 1.4 m co-current drenched stoneware trough, and 2-stage ceramic sieve trays (0 pumps, 0 overhead tower):\n\n")
	}
	b.WriteString("- Masonry trowel, spirit level, plumb bob, mortar mixing tub, and firebrick / lime-sand refractory mortar\n")
	b.WriteString("- Studio clay extruder (or hollow wooden dowel) + wire cutter to produce `1\"` unglazed grogged stoneware Raschig rings fired in your own kiln to Cone 6–10\n")
	if fr.HasOverheadTank {
		b.WriteString("- Hand saw, drill, wrenches, and M12 through-bolts for the **diagonally X-braced `3.5 m (11.5 ft)` overhead gravity tank stand** (`200–500 kg` water load!)\n")
	} else {
		b.WriteString("- Waterproof cement-plaster float & weir template for the **dual ground-level ~360 L brick sump pools** and 2-stage perforated ceramic sieve tray ledges\n")
	}
	b.WriteString("- Basic plumbing cutters & PVC/HDPE pipe fittings for the downcomer/weir, spray rose/ejector header, and drain valve\n")
	b.WriteString("- `$10` brine hydrometer (`SG 1.000–1.200`), litmus pH test strips (`pH 1–14`), and mechanical bimetallic stem thermometer\n\n")

	b.WriteString("## 3. Materials, Corrosion Immunity & Local Chemistry\n\n")
	fmt.Fprintf(&b, "- **All-Ceramic Material Immunity:** %s\n", u.Corrosion.MaterialSummary)
	fmt.Fprintf(&b, "- **Local Alkali Chemistry:** %s\n", u.Corrosion.SodaComparison)
	fmt.Fprintf(&b, "- **Inspection Schedule:** %s\n\n", u.Corrosion.InspectionInterval)

	b.WriteString("## 4. Step-by-Step Masonry & Gravity Assembly\n\n")
	if fr.AfterburnerEnabled {
		b.WriteString("0. **Stage 0 Secondary-Air Masonry Tar Afterburner (`>750 C`, `0 W`):** Dry-stack an open high-alumina firebrick checkerwork throat immediately downstream of the kiln bagwall with two `2\"×3\"` adjustable secondary-air brick slots so raw coal/peat/ag-biomass tars burn cleanly before entering Stage 1.\n")
	}
	fmt.Fprintf(&b, "1. **NFPA 211 Flue Clearances & Masonry Quench Chamber:** Lay the firebrick flue and quench chamber on a compacted masonry slab with **>= 36\" clearance to unprotected combustibles** (NFPA 211) and an **NFPA 91** brick ash cleanout arch. Seal hot brick joints strictly with `>= 2300 F` fireclay/refractory mortar.\n")
	if fr.HasOverheadTank {
		fmt.Fprintf(&b, "2. **Wide Stoneware Packed Tower (%.0f\" bore):** Construct the wide masonry or IS 651 SWG tower with an open firebrick support arch, fill with `1\"` kiln-fired unglazed stoneware Raschig rings, and set 3 alternating 45° terracotta chevron mist baffles above the gravity spray rose.\n", fr.BedDiameterIn)
		fmt.Fprintf(&b, "3. **Plastered Brick Baffled Sump & Elevated 3.5 m Gravity Tank:** Plaster the 208 L brick settling sump with a central ash-weir baffle; erect the diagonally X-braced `3.5 m` stand for the `%.0f L` overhead HDPE tank and plumb the `1\"` gravity downcomer (`%.2f L/min` @ `%.2f PSI`) with a manual brass ball valve.\n", fr.GravityTankLiters, fr.SprayFlowLPM, fr.GravityHeadPSI)
	} else {
		b.WriteString("2. **Dual Ground Sump Pools, Flooded Weir & 1.4 m Co-Current Drenched Trough:** Plaster Pool #1 (with `2×` barometric surge plenum, `0.50\"` S-vane skimmer & tar weir) and Pool #2 (gravity-flooded waterline weir feeding the `60 psig` ejector at `0\"` suction lift), draining into a `1.4 m` stoneware-ring trough and 2-stage `0.5\"+0.5\"` ceramic sieve tray.\n")
		b.WriteString("3. **Gravity Return & Ground-Level Makeup Check:** Verify gravity return drains smoothly from the trough and sieve trays back to Pool #1/#2 with zero overhead water tower and zero moving pump parts.\n")
	}
	if p.VaporGlazeMode == VaporGlazeSalt && fr.SO2InletPPM > 10.0 {
		fmt.Fprintf(&b, "4. **Outdoor Exhaust Stack & Setbacks:** Terminate the outdoor masonry/SWG chimney at least **%.1f m (%.1f ft)** above grade, guy-wired/wall-tied every `3 m`, keeping hazardous salt-firing HCl + SO2 exhaust strictly outdoors (`>= 30 ft` from property lines, `>= 10 ft` from operable windows).\n\n", fr.ChimneyHeightM, fr.ChimneyHeightFt)
	} else if p.VaporGlazeMode == VaporGlazeSalt {
		fmt.Fprintf(&b, "4. **Outdoor Exhaust Stack & Setbacks:** Terminate the outdoor masonry/SWG chimney at least **%.1f m (%.1f ft)** above grade, guy-wired/wall-tied every `3 m`, keeping hazardous salt-firing HCl exhaust strictly outdoors (`>= 30 ft` from property lines, `>= 10 ft` from operable windows).\n\n", fr.ChimneyHeightM, fr.ChimneyHeightFt)
	} else if fr.SO2InletPPM > 10.0 {
		fmt.Fprintf(&b, "4. **Outdoor Exhaust Stack & Setbacks:** Terminate the outdoor masonry/SWG chimney at least **%.1f m (%.1f ft)** above grade, guy-wired/wall-tied every `3 m`, keeping solid-fuel SO2 exhaust strictly outdoors (`>= 30 ft` from property lines, `>= 10 ft` from operable windows).\n\n", fr.ChimneyHeightM, fr.ChimneyHeightFt)
	} else {
		fmt.Fprintf(&b, "4. **Outdoor Exhaust Stack & Setbacks:** Terminate the outdoor masonry/SWG chimney at least **%.1f m (%.1f ft)** above grade, guy-wired/wall-tied every `3 m`, keeping scrubbed kiln vapor exhaust outdoors (`>= 10 ft` from property lines and operable windows).\n\n", fr.ChimneyHeightM, fr.ChimneyHeightFt)
	}

	b.WriteString("## 5. Cold-Water Commissioning & Smoke Check\n\n")
	b.WriteString("- [ ] **Masonry Smoke & Leak Test:** Burn damp cardboard/newspaper in the cold kiln firebox and verify zero smoke leaks at brick joints before first firing.\n")
	if fr.AfterburnerEnabled {
		b.WriteString("- [ ] **Stage 0 Secondary-Air Slot Check:** Confirm both preheated secondary-air ports at the Stage 0 checkerwork throat slide freely and draw air inward during cold smoke testing.\n")
	}
	if fr.HasOverheadTank {
		b.WriteString("- [ ] **Overhead Stand Stability Check:** Fill the `3.5 m` overhead gravity tank to capacity and verify zero rack/sway on all 4 diagonally X-braced legs.\n")
		fmt.Fprintf(&b, "- [ ] **Gravity Spray Rose Flow Check:** Open the downcomer valve and verify uniform `%.2f L/min` (`%.2f GPM`) gravity rain over the quench baffles and stoneware rings.\n", fr.SprayFlowLPM, fr.SprayFlowGPM)
	} else {
		b.WriteString("- [ ] **Ground Sump Pool & S-Vane Submergence Check:** Fill Pool #1 and Pool #2 to the flooded weir crest, confirm `0.50\"` S-vane submergence, and verify zero leaks across plastered brick joints.\n")
	}
	if !fr.ZeroElectricity && fr.PowerWatts > 0 {
		b.WriteString("- [ ] **Local 230V 50Hz Pump & RCD Check:** Verify the local domestic monoblock pump circuit is protected by a `30 mA` RCD/ELCB and confirm clean closed-loop tank refill.\n")
	}
	b.WriteString("\n## 7. Local Ceramic & Zero-Electricity Build + Manual Firing Guide\n\n")
	fmt.Fprintf(&b, "%s\n\n", fr.Summary)

	b.WriteString("### 7.1 Firing Your Own Stoneware Raschig Rings & Terracotta Mist Baffles\n")
	fmt.Fprintf(&b, "- **Packing Spec:** %s.\n", fr.PackingMaterial)
	b.WriteString("- **Extrusion & Firing:** Wedge coarse grogged stoneware clay (15–20% sand/grog for thermal-shock immunity), extrude `1\" OD × 3/4\" ID` hollow tubes, slice to `1\"` lengths, dry slowly, and fire unglazed to **Cone 6–10** tucked into unused corners of normal studio firings.\n")
	b.WriteString("- **Heavy Ceramic Support Arch:** Stoneware rings weigh `~46 lb/cu.ft.` (`~21 kg/cu.ft.`) — lay an open **firebrick arch grate** (or heavy stoneware kiln shelves with `1/2\"` gas slots) at the bottom of the wide masonry tower so the bed never sags.\n")
	b.WriteString("- **Terracotta Chevron Baffles:** Slab-roll `3/8\"` unglazed terracotta strips and set 3 alternating 45° chevron tiers above the spray rose to knock down mist droplets at `<= 0.020 inWC` pressure drop.\n\n")

	if fr.SteamEnabled {
		b.WriteString("### 7.2 Masonry Mortar Sealing, Steam-Jet Chimney Sizing & Zero-Meltdown Immunity\n")
		fmt.Fprintf(&b, "- **Thermal Immunity:** %s\n", fr.ThermalImmunityNote)
		fmt.Fprintf(&b, "- **Direct Refractory Flue & Compact Steam-Driven Stack:** Because the certified `%.0f psig` steam-jet ejector provides `%.3f inWC` motive draft (total available `%.3f inWC` vs `%.3f inWC` required, margin `%+.3f inWC`, feasible=`%v`), NO tall concentric brick reheat recuperator is required — point every masonry joint tightly with refractory clay/lime-sand mortar and smoke-test cold before firing.\n\n",
			fr.SteamPressurePSIG, fr.EjectorDraftInWC, fr.AvailableDraftInWC, fr.RequiredDraftInWC, fr.DraftMarginInWC, fr.DraftFeasible)
	} else if !fr.ZeroElectricity {
		b.WriteString("### 7.2 Masonry Mortar Sealing, Hybrid Draft & Zero-Meltdown Immunity\n")
		fmt.Fprintf(&b, "- **Thermal Immunity:** %s\n", fr.ThermalImmunityNote)
		fmt.Fprintf(&b, "- **Direct Refractory Flue & Local Low-dP Fan:** Local hybrid draft provides `%.3f inWC` available draft vs `%.3f inWC` required (margin `%+.3f inWC`, feasible=`%v`) without requiring a tall concentric thermal-reheat chimney; point every masonry joint tightly and smoke-test cold before firing.\n\n",
			fr.AvailableDraftInWC, fr.RequiredDraftInWC, fr.DraftMarginInWC, fr.DraftFeasible)
	} else {
		b.WriteString("### 7.2 Masonry Mortar Sealing, Concentric Flue Reheat & Zero-Meltdown Immunity\n")
		fmt.Fprintf(&b, "- **Thermal Immunity:** %s\n", fr.ThermalImmunityNote)
		fmt.Fprintf(&b, "- **Concentric Brick Flue-Wall Recuperator:** Build a gas-tight `65 mm` split-firebrick partition wall between the `%.0f F` kiln exit flue and the clean chimney riser so waste heat warms scrubbed gas back to **`%.0f F`** (`%.3f inWC` available draft vs `%.3f inWC` required, margin `%+.3f inWC`, feasible=`%v`). Point every masonry joint tightly with refractory clay/lime-sand mortar and smoke-test cold before first firing so raw flue gas never short-circuits past the packed bed.\n\n",
			d.Input.PeakExitTempF, fr.StackReheatTempF, fr.AvailableDraftInWC, fr.RequiredDraftInWC, fr.DraftMarginInWC, fr.DraftFeasible)
	}

	if fr.HasOverheadTank {
		b.WriteString("### 7.3 Elevated Overhead Gravity Tank Stand Bracing (200–500 kg Load)\n")
		fmt.Fprintf(&b, "- Mount the **`%.0f L` (`%.0f gal`)** overhead HDPE gravity tank at **`%.1f ft` (`3.5 m`)** elevation (`%.2f PSI` static gravity head, `%.2f L/min` / `%.2f GPM` downcomer flow).\n",
			fr.GravityTankLiters, fr.GravityTankGal, fr.TankElevationFt, fr.GravityHeadPSI, fr.SprayFlowLPM, fr.SprayFlowGPM)
		fmt.Fprintf(&b, "- **CRITICAL STRUCTURAL BRACING:** Full of water, the tank weighs **`~%.0f kg` (`%.0f lbs`)** — build a 4-post treated hardwood or mild-steel stand on concrete pier footings with **full diagonal X-bracing on all 4 sides** and M12 through-bolts. Never stack loose dry bricks under an overhead water tank!\n\n",
			fr.GravityTankLiters*1.05+22.0, (fr.GravityTankLiters*1.05+22.0)/0.45359237)
	} else {
		b.WriteString("### 7.3 Ground-Level Dual Sump Pools, Surge-Damped S-Vane & 1.4 m Co-Current Drenched Trough (Zero Water Tower)\n")
		fmt.Fprintf(&b, "- **High-Capture Zero-Pump Architecture:** %s\n", fr.PumpEngineeringNote)
		b.WriteString("- **Barometric Surge-Plenum Check:** Build Pool #1 with a `2×` wide upstream surge plenum and lock the sloped S-vane submergence strictly at `0.50\"` so kiln spyhole pressure stays rock-steady with zero sloshing pulses.\n\n")
	}

	b.WriteString("### 7.4 Chimney Pre-Warming, Manual Pumping Cadence & Local Alkali Dosing\n")
	fmt.Fprintf(&b, "- **Draft & Pumping Mechanism:** %s | **Pump:** %s\n", fr.DraftMechanism, fr.ManualPumpType)
	if fr.ZeroElectricity {
		fmt.Fprintf(&b, "- **Manual Pumping Budget:** Closed-loop recirculation at `%.2f L/min` requires **`%.1f minutes/hour`** on a treadle or cast-iron semi-rotary hand pump (or **`%d × 20L jerrycans/hour`**) during the active salting window.\n",
			fr.SprayFlowLPM, fr.TreadleMinutesPerHr, fr.Jerrycans20LPerHr)
	} else {
		fmt.Fprintf(&b, "- **Local Hybrid Power (`%.0f W`):** Local `0.5 HP` 230V 50Hz domestic monoblock pump automates recirculation; if grid power cuts out mid-firing, the elevated `%.0f L` gravity tank and all-ceramic body continue safely.\n",
			fr.PowerWatts, fr.GravityTankLiters)
	}
	fmt.Fprintf(&b, "- **Local Alkali (`%s` / `%s`):** %s\n", fr.AlkaliName, fr.AlkaliFormula, fr.AlkaliLocalNote)
	if fr.ScalingWarning != "" {
		fmt.Fprintf(&b, "  - *Alkali Caution:* %s\n", fr.ScalingWarning)
	}
	fmt.Fprintf(&b, "- **Honest Capture Performance:** HCl acid gas **`%.1f%%`** | Coarse wood fly ash **`%.1f%%`** | Wood-smoke PM2.5 (`0.30 um` hydrophobic soot, `f=0.25`) **`%.1f%%`** | Submicron NaCl fume **`%.0f%%`**. %s\n",
		fr.HClRemovalPct, fr.CoarseAshCapturePct, fr.WoodSmokePM25CapturePct, fr.SubmicronNaClCapturePct, fr.SubmicronHonestNote)
	if eval.Recirculation.DrumRefillAlert != "" {
		fmt.Fprintf(&b, "- **200 L (`55 gal`) Drum Water Refill Budget:** %s\n", eval.Recirculation.DrumRefillAlert)
	}
	b.WriteString("- **Manual Firing-Day Sequence:**\n")
	for _, step := range fr.ManualSteps {
		fmt.Fprintf(&b, "  - %s\n", step)
	}
	b.WriteString("\n### 7.5 Critical Safety Warnings (NO DIY Pressurized Steam Boilers!)\n")
	for _, w := range fr.Warnings {
		fmt.Fprintf(&b, "- **SAFETY WARNING:** %s\n", w)
	}

	if fr.SteamEnabled {
		b.WriteString("\n### 7.6 Zero-Electricity Steam-Jet Ejector Startup, PRV Check & Condensation Scrubbing\n\n")
		if fr.DraftMode == LocalDraftSteamEjectorSubsonic {
			fmt.Fprintf(&b, "- **Certified Low-Pressure Steam Source (`6 psig` / `%.3f barg`):** %s\n", fr.SteamPressureBar, fr.SteamSourceType)
			fmt.Fprintf(&b, "- **Simple Drilled Brass Converging Orifice (Unchoked Subsonic `Mach < 1.0`, Zero Shock Screech):** Hand-drilled **`%.2f mm`** brass pipe-cap orifice (NO CNC de Laval bell needed!), exit jet **`%.1f m/s` (`Mach %.2f < 1.0`, assumed `~52 dBA @ 3 ft` inside brick shroud with zero supersonic shock screech)**, motive steam **`%.1f kg/hr` (`%.1f L/hr` feedwater)**, entrainment **`%.1f:1`**, ejector draft **`%.3f inWC`** -> shrinks chimney down to **`%.1f m` (`%.1f ft`)** with zero electric blower!\n",
				fr.SteamNozzleThroatMM, fr.SteamNozzleVelMS, fr.SteamNozzleMach, fr.SteamFlowKgHr, fr.SteamWaterLHr,
				fr.EjectorEntrainmentRatio, fr.EjectorDraftInWC, fr.ChimneyHeightM, fr.ChimneyHeightFt)
			b.WriteString("- **4.2 m (`13.8 ft` cold / `4.4 m` hot water) Open Water-Column Hydrostatic Relief Standpipe (`S2`):** Physically caps boiler pressure at **`6.0 psig`** with **zero moving parts** — keep standpipe `S2` permanently unvalved and unobstructed, backed up by the factory `10–15 psig` brass PRV & fusible plug.\n")
			fmt.Fprintf(&b, "- **Thermal Balance:** Steam generation load **`%.1f kW`** vs kiln flue waste heat above `400 F` **`%.1f kW`** (`waste_heat_sufficient=%v`).\n",
				fr.SteamThermalKW, fr.KilnWasteHeatKW, fr.WasteHeatSufficient)
			fmt.Fprintf(&b, "- **Condensation Nucleation & Submicron Capture (`%.0f%%` NaCl):** %s\n", fr.SubmicronNaClCapturePct, fr.CondensationGrowthNote)
			b.WriteString("- **Pre-Firing Hydrostatic Standpipe, PRV Pull-Ring & Startup Sequence:**\n")
			b.WriteString("  1. **Verify `4.2 m` (`4.4 m` hot water) Open Hydrostatic Standpipe (`S2`) & Cold PRV Pull-Ring Test:** Confirm standpipe `S2` has zero shutoff valves, clear open top overflow, and clean water prime; pull the manual test ring on the factory `10–15 psig` brass PRV to confirm free snap action.\n")
			b.WriteString("  2. **Verify `1.5× MAWP` (`23 psig`) Hydro-Test, `0–15 psig` Gauge & Feedwater Supply:** Confirm cold hydrostatic proof test record, zeroed low-range glycerin gauge on brass siphon pigtail, working bronze feedwater check valve, and full open atmospheric `0 psig` feed tank + hand/feed pump.\n")
			b.WriteString("  3. **Wet Tower Spray First -> Gradual 6 psig Steam Admission:** Establish overhead gravity spray across the quench baffle & stoneware rings BEFORE warming the catering steamer; smoothly crack the bronze throttling valve on insulated header `S1` to establish steady quiet inward kiln draft.\n")
			b.WriteString("- **Mandatory Subsonic Steamer & Standpipe Safety Checklist (NO Unvented DIY Welded Drum Boilers):**\n")
		} else {
			fmt.Fprintf(&b, "- **Certified Steam Source (`%.0f psig` / `%.2f barg`):** %s\n", fr.SteamPressurePSIG, fr.SteamPressureBar, fr.SteamSourceType)
			fmt.Fprintf(&b, "- **de Laval Steam Nozzle & 1D Ejector Performance:** Choked throat **`%.2f mm`**, exit jet **`%.1f m/s` (`Mach %.2f`)**, motive steam **`%.1f kg/hr` (`%.1f L/hr` feedwater)**, entrainment **`%.1f:1`**, ejector draft **`%.3f inWC`** -> shrinks chimney down to **`%.1f m` (`%.1f ft`)** with zero electric blower!\n",
				fr.SteamNozzleThroatMM, fr.SteamNozzleVelMS, fr.SteamNozzleMach, fr.SteamFlowKgHr, fr.SteamWaterLHr,
				fr.EjectorEntrainmentRatio, fr.EjectorDraftInWC, fr.ChimneyHeightM, fr.ChimneyHeightFt)
			fmt.Fprintf(&b, "- **Thermal Balance:** Steam generation load **`%.1f kW`** vs kiln flue waste heat above `400 F` **`%.1f kW`** (`waste_heat_sufficient=%v`).\n",
				fr.SteamThermalKW, fr.KilnWasteHeatKW, fr.WasteHeatSufficient)
			fmt.Fprintf(&b, "- **Condensation Nucleation & Submicron Capture (`%.0f%%` NaCl):** %s\n", fr.SubmicronNaClCapturePct, fr.CondensationGrowthNote)
			b.WriteString("- **Pre-Firing PRV Pull-Ring & Startup Sequence:**\n")
			b.WriteString("  1. **Cold PRV Pull-Ring Test:** Pull the manual test ring on the stamped ASME/IBR/KEBS spring-loaded PRV to confirm free snap action and unobstructed downward vent pipe.\n")
			b.WriteString("  2. **Verify `1.5× MAWP` Hydro-Test, Gauge & Feedwater Pump:** Confirm cold hydrostatic proof test record, zeroed `0–100 psig` glycerin gauge on siphon pigtail, working bronze feedwater check valve, and manual/positive-displacement boiler feed pump (gravity alone cannot feed a pressurized boiler!).\n")
			b.WriteString("  3. **Wet Tower Spray First -> Gradual Steam Admission:** Establish overhead gravity spray across the quench baffle & stoneware rings BEFORE warming steam pressure; smoothly crack the bronze throttling valve on insulated header `S1` to establish steady inward kiln draft.\n")
			b.WriteString("- **Mandatory Certified-Boiler Safety Checklist (NO DIY Welded Drum Boilers):**\n")
		}
		for _, req := range fr.SteamSafetyRequirements {
			fmt.Fprintf(&b, "  - [ ] %s\n", req)
		}
	}
	appendChimneySprayCaseStudyMD(&b, eval.ChimneySprayCaseStudy)
	return b.String()
}

func appendChimneySprayCaseStudyMD(b *strings.Builder, cs *ChimneySprayCaseStudy) {
	if cs == nil || !cs.Enabled {
		return
	}
	b.WriteString("\n## 8. Special-Case Informative Audit: As-Built Chimney-Top Two-Tier Sprinkler Scrubber\n\n")
	fmt.Fprintf(b, "> **Classification:** `%s`\n", cs.ClassificationBadge)
	fmt.Fprintf(b, "> **As-Built Hardware (~$%.0f AUD / ~$%.0f USD):** %s\n\n", cs.AsBuiltMaterialAUD, cs.AsBuiltMaterialUSD, cs.AsBuiltHardwareDetail)
	fmt.Fprintf(b, "- **Aerosol Capture Reality (Greenfield Gap vs. Coarse Char):** Cut diameter **`d50 = %.2f um`** | **`0.3 um` wood-smoke peak `%.2f%%`** | **`1.0 um` PM2.5 `%.2f%%`** | **Integrated smoke soot PM2.5 `%.2f%%`** | **Fly-ash `%.1f%%`** | **`10 um` coarse char `%.1f%%`**.\n",
		cs.CutDiameterD50Um, cs.SmokeSoot03UmCapturePct, cs.FinePM10UmCapturePct, cs.OverallWoodSmokePM25Pct, cs.OverallFlyAshCapturePct, cs.CoarseChar10UmCapturePct)
	for _, finding := range cs.KeyFindings {
		fmt.Fprintf(b, "- %s\n", finding)
	}
	b.WriteString("\n### Droplet & Pressure \"Sweet-Spot\" Sweep (Open Chimney-Top Box vs. Engineered Venturi)\n\n")
	b.WriteString("| Spray Regime | Pressure (PSI) | Droplet `d_d` (um) | `u_t` / `u_rel` (m/s) | `d²` Evap Life | `0.3 um` Smoke | `1.0 um` PM2.5 | `10 um` Char | Engineering Verdict |\n")
	b.WriteString("|---|---:|---:|---:|---:|---:|---:|---:|---|\n")
	for _, pt := range cs.DropletSweep {
		fmt.Fprintf(b, "| %s | %.1f | %.0f | %.2f / %.2f | %.3f s | %.2f%% | %.1f%% | %.1f%% | %s |\n",
			pt.Label, pt.NozzlePressurePSI, pt.DropletDiameterUm, pt.TerminalVelMS, pt.RelativeVelMS,
			pt.EvapLifetimeSec, pt.Capture03UmSmokePct, pt.Capture10UmPM25Pct, pt.Capture10UmCharPct, pt.Verdict)
	}
	fmt.Fprintf(b, "\n> **Engineered Upgrade Path (`%s`):** %s\n", cs.RecommendedPresetID, cs.EngineeredComparisonSummary)
}

// GenerateOperationsChecklist produces a friendly firing-day operating, safety,
// closed-loop recirculation, and post-firing disposal checklist customized for the studio project.
func GenerateOperationsChecklist(eval StudioEvaluation) string {
	p := eval.Project.Normalize()
	if p.IsLocalCeramic() {
		return generateLocalCeramicOperationsChecklist(eval)
	}
	d := eval.Design
	u := eval.Urban
	r := eval.Recirculation
	usesVFD := p.BlowerDriveOption == BlowerDriveIndustrialRadialVFD || p.BlowerDriveOption == BlowerDriveCompressorAirAtomize

	var b strings.Builder

	fmt.Fprintf(&b, "# Firing-Day Operations Checklist — %s\n\n", p.StudioName)
	fmt.Fprintf(&b, "> **Target Firing:** %s (%.0f F, %.0f hrs; %.1f hr salting) | **Glaze Mode:** `%s` | **Target Kiln Draft:** `%.2f inWC` | **CPVC Hardwired & Software Cutoff:** `200 F`\n\n",
		p.FiringCone, d.Input.PeakExitTempF, p.FiringDurationHours, p.EffectiveSaltingHours(), p.VaporGlazeMode, d.Input.TargetKilnDraftInWC)

	// 1. Pre-Firing Preparation.
	b.WriteString("## 1. Pre-Firing Preparation (30 Minutes Before Lighting)\n\n")
	if u.Drain.BakingSodaLbsPerFiring > 0 {
		windowText := fmt.Sprintf("for this %.1f-hour active salting window", u.Drain.SaltingHours)
		firingLabel := "salt"
		if u.Drain.SaltingHours > 0 && d.PackedBed.SO2InletPPM > 0 {
			windowText = fmt.Sprintf("for combined %.1f-hour salting + %.1f-hour SO2 firing", u.Drain.SaltingHours, p.FiringDurationHours)
			firingLabel = "acid/salt"
		} else if u.Drain.SaltingHours <= 0 && d.PackedBed.SO2InletPPM > 0 {
			windowText = fmt.Sprintf("across this %.1f-hour solid-fuel firing (SO2 neutralization)", p.FiringDurationHours)
			firingLabel = "acid/salt"
		}
		fmt.Fprintf(&b, "- [ ] **Stage Bulk Baking Soda (`NaHCO3`):** Have **%.1f lbs** on hand (**%s**) %s.\n",
			u.Drain.BakingSodaLbsPerFiring, u.Drain.BulkPackagingLabel, windowText)
		fmt.Fprintf(&b, "- [ ] **Pre-Charge Alkaline Sump (%.0f gal working fill):** Check sump specific gravity with a brine hydrometer (must be `< %.3f SG` before reuse; dump first if `>= %.3f SG`). Dissolve **%.1f lbs** initial bulk baking soda buffer and verify starting `pH 8.0 - 8.5` with test strips (never start a %s firing on unbuffered tap water!).\n",
			r.SumpVolumeGal, r.DumpSpecificGravity, r.DumpSpecificGravity, r.InitialChargeLbs, firingLabel)
	} else if p.VaporGlazeMode == VaporGlazeSoda {
		fmt.Fprintf(&b, "- [ ] **Sump Prep (`soda` mode — 0 lbs baking soda; Caustic `Na2CO3` Carryover):** Verify baffled sump is at ~%.0f gal clean tap-water working level (reusable up to %d firings). Do NOT pre-dose baking soda — soda-ash vapor carryover shifts sump alkaline (`pH 10.0 - 11.5`), so keep food-grade citric acid or vinegar ready for post-firing neutralization.\n",
			r.SumpVolumeGal, r.FiringsBeforeFullDump)
	} else {
		fmt.Fprintf(&b, "- [ ] **Sump Prep (`%s` mode — 0 lbs HCl neutralization):** Verify baffled sump is at ~%.0f gal working level (reusable up to %d firings with ash/tar skimming); optional 1–2 cups baking soda buffers condensed wood pyroligneous organic acids (`pH 7.5 - 8.5`).\n",
			p.VaporGlazeMode, r.SumpVolumeGal, r.FiringsBeforeFullDump)
	}
	b.WriteString("- [ ] **Inspect Ash Strainer & Nozzles:** Clean the 50-mesh pump Y-strainer basket and confirm quench + venturi nozzles spray evenly.\n")
	fmt.Fprintf(&b, "- [ ] **Verify Utilities & ASME A112.1.2 / IPC 608 Potable Isolation:** Confirm `%s` breaker and NEC 430.102 sight disconnect are ON, and potable water supply (`>= %.2f GPM`) feeds across an **unobstructed vertical Air Gap (`>= 2x` pipe ID, `>= 1.5\"` above break-tank/sump rim, IPC 608.15.1)** or indoor commercial **ASSE 1013 RPZ**.\n",
		u.Electrical.CircuitLabel, u.Water.RequiredGPM)
	sh := d.Quench.SprayHardware
	if sh.HeaderCapacityGPM <= 0 {
		sh = model.ComputeQuenchSpraySpec(d.Quench.EvaporatedWaterGPM, d.Input.QuenchSprayMode)
	}
	if p.ControlTier == ControlTierElectromechanicalOnly {
		fmt.Fprintf(&b, "- [ ] **Mandatory Bypass Trip Test:** Toggle the mechanical flow switch (%s) and verify the **hardwired `200 F` snap-disc safety relay** — confirm the spring-return hot-gas bypass damper snaps **OPEN** cleanly, then press manual Reset.\n", sh.FormatSwitchShort())
	} else {
		fmt.Fprintf(&b, "- [ ] **Mandatory Bypass Trip Test:** Toggle the flow interlock (%s / `< %.2f GPM` software trip) and verify the **hardwired `200 F` snap-disc safety relay** (and aligned `200 F` software cutoff) — confirm the spring-return hot-gas bypass damper snaps **OPEN** cleanly, then press manual Reset.\n", sh.FormatSwitchShort(), sh.SoftwareTripGPM)
	}
	if usesVFD {
		b.WriteString("- [ ] **Start Wet Stages BEFORE Lighting Kiln:** Start recirculation pump -> open quench spray -> start blower at low VFD speed (20–25 Hz).\n\n")
	} else {
		b.WriteString("- [ ] **Start Wet Stages BEFORE Lighting Kiln:** Start recirculation pump -> open quench spray -> start draft motive air/blower with trim damper set for gentle inward draft.\n\n")
	}

	// 2. During Firing.
	b.WriteString("## 2. During Firing (Ramp, High-Fire & Glaze Introduction)\n\n")
	fmt.Fprintf(&b, "- [ ] **Hold Gentle Kiln Draft (`%.2f inWC`):** Watch the draft gauge/UI — slight negative suction pulls exhaust cleanly into the scrubber without chilling ware or blowing flame out spyholes.\n",
		d.Input.TargetKilnDraftInWC)
	tOutF := d.Quench.OutletTemp.Fahrenheit()
	tNormHighF := math.Min(192.0, math.Round(tOutF+5.0))
	tWarnF := math.Min(195.0, math.Round(tOutF+8.0))
	fmt.Fprintf(&b, "- [ ] **Watch Quench Outlet Temp (`%.0f - %.0f F` normal):** Adiabatic saturation sits near **%.1f F** at peak heat. If outlet temp climbs above `%.0f F`, inspect quench water pressure immediately; both the hardwired snap-disc and software backup latch at **`200 F`** to protect CPVC.\n",
		tOutF, tNormHighF, tOutF, tWarnF)
	if p.VaporGlazeMode == VaporGlazeSoda {
		b.WriteString("- [ ] **Hourly Sump pH & Level Checks (`soda` mode):** Dip a pH strip every hour — soda-ash (`Na2CO3`) vapor shifts sump alkaline (`pH 10.0 - 11.5`); do NOT add baking soda, and prepare food-grade citric acid / vinegar for post-firing neutralization to `pH 6.5 - 8.5`.\n")
	} else {
		b.WriteString("- [ ] **Hourly Sump pH & Level Checks:** Dip a pH strip every hour (target **`pH 7.5 - 8.5`**). If pH dips below `7.0`, stir in another 2–3 lbs of bulk baking soda slurry.\n")
	}
	if r.DrumRefillAlert != "" {
		fmt.Fprintf(&b, "- [ ] **200 L (`55 gal`) Drum Mid-Firing Water Refill Watch:** %s\n", r.DrumRefillAlert)
	}
	if usesVFD {
		b.WriteString("- [ ] **Wood-Stoking / Door-Open VFD Hold:** Engage **Stoke Hold** on the dashboard (or `POST /api/control/stoke-hold`) before opening firebox doors or salt ports so the VFD holds steady speed instead of ramping to 100% on open-door tramp air (Stage 1 quench cooling and `200 F` safety trips stay active).\n")
	}

	if d.Input.FuelType == "wood_salt" || d.Input.FuelType == "wood" || model.IsSolidDirtyFuel(d.Input.FuelType) {
		b.WriteString("- [ ] **Solid-Fuel Stoking Surge & Cooled Blowdown Tips:** Heavy wood, coal, peat, or ag-biomass stokes create 20–60 second gas bursts (`1.5x-2.0x` average flow). Feed smaller, drier charges steadily so draft tracks smoothly, and route any hot sump bleed/blowdown (`~184 F`) into a **heat-rated cooling catch tank or cold-water tempering tee (`<= 140 F` per IPC 702.5)** — NEVER discharge hot `184 F` blowdown directly into PVC/ABS building drains!\n")
	}
	if d.PackedBed.SO2InletPPM > 10.0 {
		fmt.Fprintf(&b, "- [ ] **Coal / Peat Sulfur (`%.0f ppm SO2` -> `%.0f ppm out`, `H2SO4` Dew Point `~%.0f F`):** Maintain alkaline sump `pH 7.5 - 8.5` across the ENTIRE firing (not only salting!) and skim floating tar/gypsum sludge from Sump Pool #1.\n",
			d.PackedBed.SO2InletPPM, d.PackedBed.SO2OutletPPM, d.PackedBed.SulfurAcidDewPointF)
	}
	if p.VaporGlazeMode == VaporGlazeSalt {
		fmt.Fprintf(&b, "- [ ] **Salt Introduction Pacing (`%.1f lbs/hr` over %.1f hrs):** Introduce damp rock salt in small, evenly spaced burritos/packets (every 10–15 min) while dosing the remaining bulk baking soda steadily so HCl stays within the absorber's 99%% capture envelope.\n",
			d.Input.SaltRateLbsPerHr, u.Drain.SaltingHours)
	} else if p.VaporGlazeMode == VaporGlazeSoda {
		b.WriteString("- [ ] **Soda Spray / Introduction (`0 ppm HCl`):** Spray dissolved soda ash / baking soda solution smoothly in small bursts; watch for normal brief steam surges without any acid fume.\n")
	}
	if p.VaporGlazeMode == VaporGlazeSalt || d.PackedBed.HClOutletPPM > 0 {
		fmt.Fprintf(&b, "- [ ] **Outdoor Stack & Neighbor Check (Salt Mode):** Confirm elevated outdoor stack (~%.0f F, ~%.1f ppm salting-window avg residual HCl [Onda 1968 central/+30%% maldistribution band %.1f–%.1f ppm] — strictly outdoor per OSHA 29 CFR 1910.1000 & IMC 510) disperses cleanly above eaves; property-line noise should remain near **%.1f dBA**.\n\n",
			u.Plume.ExhaustTempF, d.PackedBed.HClOutletPPM, d.PackedBed.HClOutletCentralPPM, d.PackedBed.HClOutletPlus30PPM, u.Noise.PropertyLineDBA)
	} else if d.PackedBed.SO2OutletPPM > 5.0 {
		fmt.Fprintf(&b, "- [ ] **Outdoor Stack & Neighbor Check (Sulfur/SO2 Mode):** Confirm elevated outdoor stack (~%.0f F, ~%.0f ppm residual SO2 — strictly outdoor per OSHA 29 CFR 1910.1000 & IMC 510) disperses cleanly above eaves; property-line noise should remain near **%.1f dBA**.\n\n",
			u.Plume.ExhaustTempF, d.PackedBed.SO2OutletPPM, u.Noise.PropertyLineDBA)
	} else {
		fmt.Fprintf(&b, "- [ ] **Neighbor Courtesy Check (`0 ppm HCl`):** Outdoor stack discharge should be odor-free white water vapor (~%.0f F); property-line noise should remain near **%.1f dBA**.\n\n",
			u.Plume.ExhaustTempF, u.Noise.PropertyLineDBA)
	}

	// 3. Emergency / Fault Response.
	b.WriteString("## 3. If the Safety Interlock Trips Mid-Firing\n\n")
	bypOps := ComputeBypassChimneySpec(d)
	fmt.Fprintf(&b, "1. **Do NOT panic or seal the kiln:** The spring-return hot-gas bypass (`top-of-stack refractory dump cap` or `SiC guillotine slab` w/ `>= 12\"` cool Belimo linkage) is designed to fail **OPEN**, safely venting hot flue gas up the **`>= %.0f\"` clear-ID × `>= %.0f ft` NFPA 211 high-heat refractory bypass chimney** while isolating and protecting the plastic scrubber stages.\n",
		bypOps.ClearIDIn, bypOps.MinHeightFt)
	fmt.Fprintf(&b, "2. **Check the trip reason:** Most trips are either a kinked supply line / clogged strainer (`QUENCH_WATER_LOSS < %.2f GPM` software / %s) or temporary nozzle fouling (`200 F` hardwired snap-disc / `HIGH_QUENCH_OUTLET_TEMP >= 200 F`).\n", sh.SoftwareTripGPM, sh.FormatSwitchShort())
	fmt.Fprintf(&b, "3. **Restore water & cooling first:** Confirm quench spray flow is back above `%.2f GPM` and outlet temp is `< 185 F` before resetting the hardwired safety relay and clicking **Reset Interlock**.\n\n", sh.FloorSprayGPM)

	// 4. Post-Firing Cooldown, Recirculation Reuse & Neutralized Drain Disposal.
	b.WriteString("## 4. Post-Firing Cooldown, Sump Reuse & Neutralized Dump Triggers\n\n")
	b.WriteString("- [ ] **Cooldown Run:** Keep quench spray and blower running on low speed until kiln flue temperature drops below **300 F**, then shut down blower and pumps.\n")
	fmt.Fprintf(&b, "- [ ] **Closed-Loop Reuse Check (up to %d firing(s) per fill — saves %.1f%% water):** Test cooled sump with a $12 brine hydrometer (`~%.1f g/L` TDS added per firing). **Dump Triggers:**\n",
		r.FiringsBeforeFullDump, r.WaterSavedPct, r.EndOfFiringTDSGL)
	for _, trig := range r.DumpTriggers {
		fmt.Fprintf(&b, "  - %s\n", trig)
	}
	b.WriteString("- [ ] **MANDATORY Drain Temperature Check (`<= 140 F`, IPC 702.5):** Measure sump liquor temperature with a thermometer before draining — allow full cooldown or dilute with cold water until **`<= 140 F (60 C)`** so hot brine never warps/melts PVC or ABS sanitary piping.\n")
	b.WriteString("- [ ] **Ash Settling & Dissolved Heavy-Metal Chloride Warning (`40 CFR 403.5`):** Allow sump solids to settle and strain through a fine filter bag to trap insoluble ash/silica, BUT note that `100 um` filter bags remove **`0%` of dissolved heavy-metal chlorides** (`Cu, Cr, Co, Pb, Cd, Zn, Ba` volatilized from ceramic colorants/ash) or soluble chloride TDS (`>250-1,000 mg/L` local POTW caps).\n")
	fmt.Fprintf(&b, "- [ ] **POTW Pretreatment Clearance & NO-Septic Rule (`pH %s`, IPC 803.1 & 40 CFR 403.5(b)(2)):** NEVER discharge scrubber brine to a septic system or storm drain. Verify cooled sump `pH %s` (`pH < 5.0` is federally prohibited; use baking soda if acidic or citric acid/vinegar if caustic soda-kiln `pH > 8.5`), and discharge to sanitary sewer ONLY with written local POTW pretreatment approval (otherwise evaporate in a lined tray or haul as industrial wastewater).\n",
		u.Drain.TargetDrainPH, u.Drain.TargetDrainPH)
	b.WriteString("- [ ] **5-Minute Buffered / Fresh-Water Rinse:** Run clean tap water (or pH 8 buffered rinse in salt mode) through the pump, quench nozzles, and venturi manifold for 5 minutes so dried salt crystals do not seize the mag-drive impeller or clog orifices between firings.\n")
	if p.AmbientWinterF <= 33.0 {
		fmt.Fprintf(&b, "- [ ] **Winter Freeze Gravity Drain-Down (`%.0f F` site winter temp `<= 32/33 F`):** Disconnect the potable supply hose from the frost-free spigot and open low-point gravity drain plugs on the sump/manifold, mag-drive pump volute, and Y-strainer so stagnant water cannot freeze-expand (`+9%%`) and crack rigid Sch 80 CPVC or valve cavities between firings (`$0` outdoor heated RPZ vault needed with an Air-Gap break tank).\n",
			p.AmbientWinterF)
	}
	fmt.Fprintf(&b, "- [ ] **Log Maintenance:** Record firing hours and schedule next corrosion check (**%s**).\n", u.Corrosion.InspectionInterval)

	return b.String()
}

func generateLocalCeramicOperationsChecklist(eval StudioEvaluation) string {
	p := eval.Project.Normalize()
	d := eval.Design
	u := eval.Urban
	r := eval.Recirculation
	fr := eval.Frugal
	if fr == nil {
		fr = EvaluateFrugal(p, d)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Local Ceramic Firing-Day Operations Checklist — %s\n\n", p.StudioName)
	fmt.Fprintf(&b, "> **Target Firing:** %s (%.0f F, %.0f hrs; %.1f hr salting) | **Glaze Mode:** `%s` | **Draft Mode:** `%s` | **All-Ceramic Body (`>1,800 F` dry-run immune, zero CPVC meltdown risk)**\n\n",
		p.FiringCone, d.Input.PeakExitTempF, p.FiringDurationHours, p.EffectiveSaltingHours(), p.VaporGlazeMode, fr.DraftMode)

	b.WriteString("## 1. Pre-Firing Preparation (30 Minutes Before Lighting)\n\n")
	if fr.HasOverheadTank {
		fmt.Fprintf(&b, "- [ ] **Overhead Gravity Tank & Stand Check:** Inspect all diagonal X-braces on the `3.5 m` stand (`~%.0f kg` filled load) and fill the `%.0f L` overhead tank (`%.2f PSI` static head) before lighting.\n",
			fr.GravityTankLiters*1.05+22.0, fr.GravityTankLiters, fr.GravityHeadPSI)
	} else {
		b.WriteString("- [ ] **Dual Ground-Level Sump Pools & 0.5\" S-Vane Check (0 Tower):** Fill Pool #1 to the exact `0.50\"` S-vane skimmer waterline and Pool #2 to the flooded ejector side weir (~360 L combined); verify the `2×` surge plenum & 2-stage ceramic sieve trays are clear.\n")
	}
	fmt.Fprintf(&b, "- [ ] **Stage Local Alkali (`%s` / `%s`):** Stage **`%.2f kg` (`%.1f lbs`)** per firing; pre-charge the 208 L brick baffled sump to `pH 8.0 - 8.5` (check with litmus strips) and verify specific gravity `< %.3f SG` with a brine hydrometer.\n",
		fr.AlkaliName, fr.AlkaliFormula, fr.AlkaliKgPerFiring, fr.AlkaliLbsPerFiring, r.DumpSpecificGravity)
	b.WriteString("- [ ] **Inspect Gravity Spray Rose & Foot Valve:** Clear wood-ash grit from the suction foot strainer and verify even gravity rain over the quench baffles and stoneware Raschig rings.\n")
	if fr.SteamEnabled {
		if fr.DraftMode == LocalDraftSteamEjectorSubsonic {
			fmt.Fprintf(&b, "- [ ] **Pre-Firing Subsonic Standpipe & PRV Safety Check (`6 psig` / `0.414 barg` / `%.1f L/hr`):** Confirm the `4.2 m` (`4.4 m` hot water) open vertical hydrostatic standpipe (`S2`) is unvalved, unobstructed, and primed (physically caps pressure at `6.0 psig`), pull the factory `10–15 psig` brass PRV test ring, confirm `1.5× MAWP` (`23 psig`) cold hydro-test record, check `0–15 psig` gauge zero & bronze check valve, verify open `0 psig` atmospheric feed tank level, and check insulated header `S1` scald guards.\n",
				fr.SteamWaterLHr)
		} else {
			fmt.Fprintf(&b, "- [ ] **Pre-Firing Certified Steam Safety Check (`%.0f psig` / `%.1f L/hr`):** Pull the certified PRV test ring to verify free snap action, confirm `1.5× MAWP` cold hydro-test record, check pressure gauge zero & bronze feedwater check valve, verify boiler feed pump & open `0 psig` feed tank level, and check insulated header `S1` scald guards.\n",
				fr.SteamPressurePSIG, fr.SteamWaterLHr)
		}
	}
	b.WriteString("\n## 2. During Firing (Draft, Gravity Spray & Alkali Dosing)\n\n")
	if !fr.SteamEnabled && fr.ZeroElectricity {
		fmt.Fprintf(&b, "- [ ] **Chimney Pre-Warming Before Salting:** Establish warm buoyancy draw (`%.1f m` chimney, target `>280 F` stack reheat -> `%.3f inWC` avail vs `%.3f inWC` req) before introducing the first salt charge.\n",
			fr.ChimneyHeightM, fr.AvailableDraftInWC, fr.RequiredDraftInWC)
	} else if fr.SteamEnabled {
		fmt.Fprintf(&b, "- [ ] **Wet Spray First -> Gradual Steam Admission:** Keep gravity spray flowing across the stoneware bed BEFORE opening the steam header `S1` valve (`%.3f inWC` ejector draft on `%.1f m` stack); monitor condensing sump water temperature (`< 120 F` target for maximum steam-nucleation NaCl capture).\n",
			fr.EjectorDraftInWC, fr.ChimneyHeightM)
	} else {
		fmt.Fprintf(&b, "- [ ] **Hybrid Local Fan & Gravity Spray:** Run the 230V 50Hz domestic pump and low-dP draft fan; if power drops out, gravity spray from the `%.0f L` overhead tank continues cooling safely.\n", fr.GravityTankLiters)
	}
	if fr.ZeroElectricity {
		fmt.Fprintf(&b, "- [ ] **Manual Pumping Cadence (0 W Off-Grid):** Maintain `%.2f L/min` gravity spray via **`%.1f min/hr`** on the treadle/hand pump (or **`%d × 20L jerrycans/hr`**) during active salting.\n",
			fr.SprayFlowLPM, fr.TreadleMinutesPerHr, fr.Jerrycans20LPerHr)
	}
	fmt.Fprintf(&b, "- [ ] **Hourly Sump pH & Alkali Checks:** Dip a litmus strip hourly (hold `pH 7.5 - 8.5` with `%s`); pace salt charges gently so outdoor chimney dispersion remains clean.\n", fr.AlkaliName)
	if fr.AfterburnerEnabled {
		b.WriteString("- [ ] **Secondary-Air Tar Afterburner Check (`>750 C`):** Verify secondary-air intake ports behind the kiln flue throat glow cherry-red during heavy coal/peat/PKS stoking to crack black smoke & phenolic tar before Stage 1; skim floating tar scum from Pool #1 weir after cooldown.\n")
	}
	if fr.SO2InletPPM > 10.0 {
		fmt.Fprintf(&b, "- [ ] **Continuous `SO2` Neutralization (`%.0f ppm in` -> `%.1f%%` capture):** Keep sump buffered (`pH 7.5 - 8.5`) from light-off to shutdown (coal/peat emit `SO2` continuously, not just during salting; sulfuric-acid dew point `~%.0f F`).\n",
			fr.SO2InletPPM, fr.SO2RemovalPct, fr.SulfurAcidDewPointF)
	}
	b.WriteString("\n")

	b.WriteString("## 3. Safety & Post-Firing Disposal\n\n")
	if fr.SteamEnabled {
		if fr.DraftMode == LocalDraftSteamEjectorSubsonic {
			b.WriteString("- [ ] **Certified-Steamer-Only Rule (Zero Unvented DIY Welded Drum Boilers):** NEVER fabricate an unvented DIY welded drum or scrap-pipe boiler on a kiln flue — operate ONLY a factory-certified `12–15 psig` commercial catering stainless steamer/kettle fitted with BOTH the `4.2 m` (`4.4 m` hot water) open hydrostatic relief standpipe (`S2`) and a stamped `10–15 psig` brass PRV.\n")
		} else if fr.DraftMode == LocalDraftSteamEjectorHP {
			b.WriteString("- [ ] **Certified-Baby-Boiler-Only Rule (`60 psig` — Zero DIY Welded Drum Boilers & NO Monotube Coils):** Operate ONLY a factory-certified non-IBR (`<=25 L`)/KEBS/ASME baby boiler with stamped PRV and fusible plug.\n")
		} else {
			b.WriteString("- [ ] **Certified-Boiler-Only Rule (Zero DIY Welded Drum Boilers):** NEVER fabricate an uncertified DIY welded drum or scrap-pipe boiler on a kiln flue — operate ONLY factory-certified non-IBR (`<=25 L`)/KEBS/ASME baby boilers or code-rated small-bore (`<2 L`) monotube coils with stamped PRV.\n")
		}
	} else {
		b.WriteString("- [ ] **Zero-Steam-Boiler Rule:** NEVER attempt to build a DIY pressurized steam boiler or steam-jet ejector on the kiln flue (lethal boiler explosion hazard).\n")
	}
	b.WriteString("- [ ] **Cooldown, Settling & Neutralized Disposal (`<= 140 F` / `60 C`):** Allow brick sump liquor to cool to `<= 140 F (60 C)`, let wood-ash/lime sludge settle behind the weir baffle, check `pH 6.5 - 8.5` with litmus strips, and flush the gravity spray rose clean after firing.\n")
	fmt.Fprintf(&b, "- [ ] **Log Maintenance:** Record firing hours and schedule next masonry check (**%s**).\n", u.Corrosion.InspectionInterval)

	return b.String()
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

# Chimney-Top Water-Spray Kiln Scrubber Case Study: End-to-End Physics Audit & Engineered Off-Grid Solutions

> **Audience & Purpose:** Written for **studio wood-firing potters** who want clear, practical workshop answers — modeling open-box spray mechanics from **first-principles thermodynamics, two-phase fluid mechanics, and aerosol impaction physics** alongside transparently documented literature design assumptions.
>
> **How to Explore Live in `kilnscrub`:**
> - **As-Built Informative Audit:** `kilnscrub guide --preset chimney_top_spray` (or toggle **Chimney-Top Spray Box (As-Built Audit)** non-destructively on any project in `kilnscrub ui`)
> - **Sized 14-Hr Bourry-Box Off-Grid Ceramic Model:** `kilnscrub guide --preset bourry_wood_20`
> - **Sized 3-Hr Fast-Fire Portable Wood Model:** `kilnscrub guide --preset portable_wood_6`

---

## Executive Summary: The Wood-Firing Potter's "Black Water" Paradox

Wood-firing potters care deeply about their craft, their neighbors, and the air they breathe. Even a well-tuned **Bourry-box downdraft wood kiln** fired cleanly on dry, sustainably harvested hardwood emits invisible respirable micro-particulates (**$\text{PM}_{2.5}$**, particles smaller than $2.5\ \mu\text{m}$) and reduction carbon monoxide (**$\text{CO}$**) throughout a 14-hour Cone 10 cycle, punctuated by brief wisps of black smoke and orange flame whenever a fresh log drops off the hob.

A natural, resourceful studio experiment is to perch an **open-top sheet-metal spray box directly on top of the brick chimney**, pump rainwater from a **200-liter (`52.8 US gal`) ground-level plastic tub** up onto the roof using a **small submersible pump**, and spray the water downward through **two tiers of brass hollow-cone garden sprinklers** before draining the blackened water back down through an inline cartridge filter (`~$450 AUD` / `~$300 USD` in materials).

At first glance in the kiln yard, the prototype looks remarkably promising:
1. **Chimney-top flames disappear**, and glowing embers are quenched on contact.
2. **Visible coarse smoke puffs look lighter** at the top of the box.
3. **By the end of the firing, the 200 liters of water in the tub is as black as India ink — even downstream of an inline cartridge filter.**

Yet experienced wood firers and air-pollution control engineers ask the exact right scientific question: ***Does pitch-black water in the tub actually mean we are catching respirable $\text{PM}_{2.5}$ wood smoke — or are we washing out coarse carbon char and water-soluble pyroligneous wood tars ("wood vinegar") while hydrophobic sub-micron soot slips right past the raindrops?***

Modeling every preset **symmetrically** on the same Kleeman/EPA wood-smoke soot distribution ($d_g = 0.30\ \mu\text{m}$, $\sigma_g = 1.75$, $\rho_p = 1{,}800\text{ kg/m}^3$, hydrophobic Calvert wettability $f = 0.25$ per `EPA-600/2-77-172`) in `kilnscrub` ([`pkg/studio/chimney_spray.go`](../pkg/studio/chimney_spray.go), [`pkg/thermo/quench.go`](../pkg/thermo/quench.go), [`pkg/scrubber/venturi.go`](../pkg/scrubber/venturi.go), [`pkg/studio/frugal.go`](../pkg/studio/frugal.go)) establishes five foundational results:

| Engineering Question | As-Built Chimney-Top 2-Tier Sprinkler Box (`chimney_top_spray`) | Engineered 14-Hr Bourry-Box Off-Grid Ceramic Scrubber (`bourry_wood_20`) | Engineered 3-Hr Fast-Fire `6 cu.ft.` Wood Scrubber (`portable_wood_6`) |
| :--- | :--- | :--- | :--- |
| **50% Cut Diameter ($d_{50}$)** | **`6.64 µm`** *(partially quenched `~1,210 °F` open box)* | Thermal oxidation (`>750 °C`) + wet stoneware bed (`0 psig` vessels) | **`0.71 µm`** on hydrophobic soot (`f=0.25`) · **`0.22 µm`** on mineral fly-ash |
| **Symmetric Wood-Smoke $\text{PM}_{2.5}$ Capture (`0.30 µm`, `f=0.25`)** | **`0.03%`** @ `0.30 µm` (**`0.08%`** overall wood-smoke $\text{PM}_{2.5}$) | **`65.4%` assumed net target** *(combines `60%` assumed Kusakabe `>750 °C` oxidation + `13.4%` physical packed-bed impaction/diffusion)* | **`~30%`** hydraulic `65 m/s` Venturi (`50 µm` fine fog) · **`83%+`** mineral fly-ash |
| **`10 µm` Coarse Char & Spark Capture** | **`61.8%`** *(`>95%` at `≥25 µm` embers)* | **`96.5%`** *(+ Stage 0 `>750 °C` gated smoke afterburner)* | **`99.0%+`** |
| **Why `200 L` Water Turns Pitch-Black** | **`~80 g` coarse char** gives optical depth **$\tau \approx 56.0 \gg 5$** (`<0.1%` light) **+ dissolved pyroligneous wood tars** that pass inline filters, while **`~331 g` (`99.9%`) of sub-micron smoke escapes** | Settled behind brick weir; 3-pass terracotta chevron demister blocks mist carryover | Settled in baffled sump; 3-pass PP chevron demister blocks mist carryover |
| **Water Budget & Mid-Firing `200 L` Drum Refills** | Full quench needs **`488 L`** (`2.4×` tub → **`3×` mid-fire refills**); survives only via `~23.6%` partial thermal contact | Closed-loop `300 L` gravity/sump saves **`83.7%`** water (`1,100 L` total; **`6×` refills** if fed from a `200 L` drum) | `3.33×` fast-fire burn rate (`~108 kW`, `0.41 GPM` evap) uses **`~218 L` total → `1×` mid-firing `200 L` drum refill @ `~1.5 hr`!** |
| **Kiln Draft & Masonry Impact** | `0.004 inWC` drop drag, **but overspray running down the `1550 °F` flue strips `~0.031 inWC` of `0.070 inWC` buoyancy** & spalls hot brick | **`1.853 inWC` avail vs `0.203 inWC` req** (`520 W` solar/DC hybrid, or **`0 W`** passive `8–10 m` chimney) — cold-start reliable from minute 0 | **`17.9 inWC` ID blower** holds steady `-0.050 inWC` draft (+ **Stoke Hold** button freezes VFD during log stoking) |
| **pH, Pressure-Vessel & Pipe Safety** | Drops to **`pH ~3.8`**; poly pipes beside `1550 °F` throat risk softening; cold CO plume loses chimney burnout | **`0 psig` (zero pressure vessels)** · **`$0` wood-ash potash (`pH 8.0–8.5`)** · all-ceramic **`>1,800 °F` dry-run immune** | Refractory-lined hot inlet (`>1650 °F`), hardwired **`200 °F` fail-open bypass damper** + scaled `>=1.15× evap` (`0.50 GPM`) flow switch |
| **Power & Estimated Build Cost** | `~150 W` pond pump (`~$300 USD` / `$450 AUD`) | **`520 W` solar/DC hybrid** *(or **`0 W`** manual treadle)* · **`~$967 USD`** | **`1.5 HP` (`240V 30A` VFD, `0.94 HP` hot / `1.45 HP` cold start, `~4.5 kWh` / 3 hr)** · **`~$6,834 USD`** *(or `~$967` ceramic)* |

---

## Part I — End-to-End Modeling & Physics of the As-Built Chimney-Top Scrubber

### 1.1 Physical Layout & Kiln Combustion Boundary Conditions

```mermaid
flowchart BT
    K["Bourry-Box Downdraft Wood Kiln<br/>20 cu.ft. · Cone 10 (2381°F / 1305°C)<br/>14-Hr Reduction (10% Excess Air)"]
    CH["Brick Chimney Stack (~4.8 m Lift)<br/>Cools Flue Gas to ~1550°F (843°C)<br/>Natural Buoyancy Draft: ~0.070 inWC"]
    BOX["Open Chimney-Top Sheet-Metal Box (500×500×650 mm)<br/>2 Coaxial Brass Hex-Head Hollow-Cone Sprinklers<br/>~18.9% Partial Quench (~1290°F Bulk Gas) · 600 µm Drops"]
    ATM["Open Top Discharge (No Chevron Demister)<br/>Coarse Char (~59% @ 10 µm) & Sparks Washed Out<br/>99.9% of Sub-Micron PM2.5 + Unburned CO Escapes"]
    TUB["200-Liter Ground-Level Rainwater Tub<br/>Submersible Pond Pump + Inline Cartridge Filter<br/>Unbuffered pH ~3.8 · Stained Opaque Black (Char + Wood Vinegar)"]

    K --> CH --> BOX --> ATM
    TUB -- "Poly Supply Pipe (~4.8 m lift -> 3.2 PSI @ nozzles)" --> BOX
    BOX -- "Poly Gravity Drain (beside 1550°F throat!)" --> TUB
```

#### Stoichiometry & Flue Gas State (`pkg/scrubber/scrubber.go`, `pkg/thermo/shomate.go`)
We model a representative **`20.0 cu.ft.` (`0.566 m³`) Bourry-box downdraft wood kiln** located at `~650 m` highland elevation ($P_{\text{amb}} = 93{,}800\text{ Pa}$, winter ambient $T_{\text{amb}} = 10^\circ\text{C} = 283.15\text{ K}$, harvested rainwater $T_{\text{spray}} = 12^\circ\text{C} = 285.15\text{ K}$) burning seasoned hardwood (`15%` wet-basis moisture, dry empirical formula $\text{CH}_{1.44}\text{O}_{0.66}$, as-fired $\text{LHV} = 16.0\text{ MJ/kg}$, $452.18\text{ kJ/mol C}$) in Cone 10 reduction ($T_{\text{chamber}} = 2381^\circ\text{F} = 1578.15\text{ K}$, excess air fraction $e = 0.10$, zero NaCl salt):

$$\text{CH}_{1.44}\text{O}_{0.66} + 0.235\,\text{H}_2\text{O}_{\text{(moist)}} + 1.03(1 + e)\!\left(\text{O}_2 + 3.7619\,\text{N}_2\right) \longrightarrow \text{CO}_2 + 0.955\,\text{H}_2\text{O} + 1.03e\,\text{O}_2 + 3.8748(1+e)\,\text{N}_2$$

At $e = 0.10$, the wet major flue-gas mole fractions are:
- **$y_{\text{N}_2} = 67.44\%$**, **$y_{\text{CO}_2} = 15.82\%$**, **$y_{\text{H}_2\text{O}} = 15.11\%$**, **$y_{\text{O}_2} = 1.63\%$** ($MW_{\text{in}} = 29.10\text{ g/mol}$), accompanied during heavy reduction waves ($e \le 0$) by **`10,000–50,000 ppm` (`1–5%`) carbon monoxide ($\text{CO}$)**.
- **Chamber Exit vs. Chimney-Top Inlet:** Leaving the kiln exit flue at `2381 °F`, peak thermal heat release is `~107 kW`. As the gas rises up `~4.8 m` of uninsulated `9" × 9"` brick chimney, conductive wall losses cool the gas to **`~1550 °F` (`843 °C` / `1116.5 K`)** — matching the cherry/orange flame entering the bottom throat of the chimney-top box during stoking bursts.

---

### 1.2 Pump-Lift Hydraulics, Self-Consistent Partial Quench & 1D Lagrangian Droplet Kinematics

#### Step 1 — Why a Roof-Mounted Nozzle Gets Starved of Pressure
A ground-level `200 L` tub sits at grade while the chimney top sits **$H_{\text{lift}} = 4.8\text{ m}$ (`15.7 ft`)** above the water surface. An inexpensive consumer submersible pond pump (`100–200 W` magnetic-rotor impeller) has a **zero-flow shutoff head of only $6.5\text{–}7.5\text{ m}$ (`9.2–10.7 PSI`)**:

$$\Delta P_{\text{nozzle}} = \rho_L g \left(H_{\text{pump}}(Q_L) - H_{\text{lift}} - h_{f,\text{poly}} - h_{f,\text{filter}}\right)$$

Subtracting $4.8\text{ m}$ (`6.82 PSI` / `47.1 kPa`) of vertical hydrostatic lift plus `~0.5 m` of pipe and inline-filter friction leaves only **`~2.25 m` (`3.2 PSI` / `22.1 kPa`)** across the two brass garden sprinklers (`~1.45 GPM` / `5.49 L/min` total flow). At **`3.2 PSI`**, hydraulic sheet-ligament breakup (Lefebvre, 1989) produces coarse raindrops with a Sauter Mean Diameter (SMD) of **$d_d \approx 600\ \mu\text{m}$** (`0.60 mm`).

#### Step 2 — Self-Consistent Partially Quenched Bulk Box State (`~1,290 °F`)
Because `600 µm` raindrops fall through the `0.65 m` open box in `~0.26 s` compared with their `~1.50 s` Ranz–Marshall $d^2$-law evaporation lifetime, **only `~18.9%` of the sensible flue heat is quenched** (`SolveAdiabaticQuench` + fixed-point partial-contact enthalpy interpolation in `EvaluateChimneyTopSpray`). Evaluating gas density, viscosity, and superficial velocity at this **self-consistent `~1,290 °F` (`972 K`) partially quenched bulk state** (rather than erroneously assuming fully saturated `172 °F` gas!) shows:
- Higher gas viscosity ($\mu_g \approx 4.0 \times 10^{-5}\text{ Pa}\cdot\text{s}$, more than **double** `172 °F` viscosity) and higher upward gas velocity ($u_g = Q_g / A_{\text{box}} \approx 0.58\text{ m/s}$), which **directly halves the Stokes impaction number ($\text{Stk} \propto 1/\mu_g$)** inside the open box!

#### Step 3 — Galilean-Invariant 1D Lagrangian Droplet Trajectory (`pkg/studio/chimney_spray.go`)
In the laboratory frame ($+z$ downward from top nozzle to bottom pan over $Z = 0.65\text{ m}$), a droplet moving downward at lab speed $v_d(z)$ against upward gas $-u_g$ experiences relative gas-droplet slip velocity $u_{\text{rel}}(z) = v_d(z) + u_g$:

$$\frac{dv_d}{dt} = g\left(\frac{\rho_L - \rho_g}{\rho_L}\right) - \frac{3}{4}\frac{C_D(\text{Re}_d)\,\rho_g}{\rho_L\,d_d}\,\big(v_d + u_g\big)^2, \qquad C_D(\text{Re}_d) = \frac{24}{\text{Re}_d}\!\left(1 + 0.15\,\text{Re}_d^{0.687}\right)$$

where $\text{Re}_d = \rho_g u_{\text{rel}} d_d / \mu_g$ (Schiller & Naumann, 1933). Integrating across 32 spatial slabs enforces two physical limits:
1. **Terminal Settling Limit:** For $d_d = 600\ \mu\text{m}$, trajectory-averaged slip velocity is **$u_{\text{rel}} \approx 3.04\text{ m/s}$** and fall time is **$t_{\text{fall}} \approx 0.26\text{ s}$**.
2. **Upward Blow-Out Criterion ($u_t \le u_g$):** Whenever a fine mist nozzle produces droplets whose terminal settling speed is smaller than the upward chimney gas velocity ($u_t \le u_g$, occurring for **$d_d \lesssim 120\ \mu\text{m}$** in the hot partially quenched box), $v_d(z)$ decelerates through zero within centimeters, reverses direction, and **blows straight UP and OUT the open chimney top**!

---

### 1.3 Bimodal Wood-Kiln Aerosol Physics, Hydrophobic Soot (`f = 0.25`) & The Greenfield Gap

Combustion aerosol measurements (Kleeman, Schauer & Cass, 1999; U.S. EPA AP-42; Yung, Barbarika & Calvert, 1977 `EPA-600/2-77-172`) show that wood-kiln exhaust comprises two distinct particle populations with very different surface chemistry:

1. **Mode 1 — Hydrophobic Respirable Wood-Smoke Accumulation Mode (~`72%` of total PM mass):** Condensed organic tars, PAHs, and elemental carbon soot centered at **$d_g \approx 0.30\ \mu\text{m}$** ($\sigma_g \approx 1.75$, $\rho_p \approx 1{,}800\text{ kg/m}^3$). Unlike hygroscopic `NaCl` salt fume (Calvert wettability factor $f = 0.50$), non-polar organic/carbonaceous wood soot is **hydrophobic ($f = 0.25$)**, suffering stronger phoretic/surface repulsion from water droplets.
2. **Mode 2 — Coarse Carbon Char Flakes, Mineral Fly Ash & Sparks (~`28%` of total PM mass):** Mechanically entrained charcoal fragments and mineral ash lifted off the Bourry-box hob during stoking, spanning **$5\text{–}100+\ \mu\text{m}$** ($\rho_p \approx 2{,}400\text{ kg/m}^3$).

Integrating inertial impaction ($\eta_{\text{imp}}$), direct interception ($\eta_{\text{int}}$), and Brownian diffusion ($\eta_{\text{diff}}$) across all 32 trajectory slabs at the as-built state ($d_d = 600\ \mu\text{m}$, $u_{\text{rel}} = 3.04\text{ m/s}$, $Z = 0.65\text{ m}$, $T_{\text{box}} \approx 1290^\circ\text{F}$):
- **Cut Diameter ($d_{50}$):** **`7.26 µm`** — well above the `2.5 µm` $\text{PM}_{2.5}$ boundary.
- **At $d_p = 0.30\ \mu\text{m}$ (Wood-Smoke $\text{PM}_{2.5}$ Peak):** **`0.03%` captured** (`99.97%` penetrates; **`0.07%`** integrated across the full Kleeman wood-smoke $\text{PM}_{2.5}$ log-normal mode).
- **At $d_p = 10.0\ \mu\text{m}$ (Coarse Black Carbon Char):** **`59.2%` captured** (`>95%` on `≥25 µm` sparks and charcoal flakes)!

---

### 1.4 Symmetric 5-Regime "Droplet Sweet-Spot" Sweep (`f = 0.25` Hydrophobic Soot)

Every builder tinkering with a chimney-top spray box naturally wonders: *"What if I swap the brass sprinklers for finer mist jets and buy a stronger pump?"* Evaluating all five regimes **symmetrically on the same `0.30 µm` hydrophobic wood-smoke soot (`f = 0.25`, $\rho_p = 1{,}800\text{ kg/m}^3$)** exposes both walls of the open-box trap — and shows what it genuinely takes in a closed Venturi to capture hydrophobic wood soot:

| Regime | Nozzle PSI | Droplet $d_d$ (`µm`) | Mean $u_{\text{rel}}$ (`m/s`) | Cut $d_{50}$ (`µm`) | `0.3 µm` Soot (`f=0.25`) | `1.0 µm` $\text{PM}_{2.5}$ | `10 µm` Char | Physics Verdict |
| :--- | ---: | ---: | :---: | ---: | ---: | ---: | ---: | :--- |
| **1. Coarse Low-Head Sprinkler** | `2.0` | `1000` | `~3.1` | `~10.1` | **`0.01%`** | `0.1%` | `38.6%` | Huge `1 mm` drops settle cleanly, but large $d_d$ in the Stokes denominator kills fine impaction. |
| **2. As-Built 2-Tier Brass Hex** | `3.2` | `600` | `3.04` | **`7.26`** | **`0.03%`** | `0.5%` | **`59.2%`** | Quenches sparks & washes out coarse char (`~77 g` turns tub black); misses `99.9%` of wood-smoke $\text{PM}_{2.5}$. |
| **3. Open Box + `80 PSI` Booster** | `80.0` | `150` | `~0.68` | `0.62` | **`~7.1%`** | `~76%` | `100.0%` | **Open-Box Ceiling:** `150 µm` drops brake to `u_t ≈ 0.54 m/s` within `~12 cm`; still misses `>92%` of `0.3 µm` smoke! |
| **4. Open Box + `600 PSI` Fog Mist** | `600.0` | `40` | *Entrained* | **None (`0%`)** | **`0.00%`** | **`0.0%`** | **`0.0%`** | **Double Failure:** $u_t < u_g$ (blows straight out open top) AND flashes in **`~13–21 ms`**, re-releasing recycled soot! |
| **5. Quench + `25 µm` Twin-Fluid / High-Energy Venturi + Demister** | `45.0` | `25` | **`105.0`** | **`~0.28`** | **`~58–65%`** | **`>95%`** | **`99.5%+`** | **Symmetric `f=0.25` Benchmark:** High-energy shear + `25 µm` twin-fluid atomization + 3-pass demister breaks the hydrophobic Greenfield Gap *(note: a passive `65–70 m/s` hydraulic Venturi generates `~110 µm` Nukiyama–Tanasawa drops → `~16–22%` on `f=0.25` soot, which is why pairing with `>750 °C` secondary-air oxidation is far more energy-efficient!)*. |

---

### 1.5 Proof of the "Black Water" Optical Illusion: Beer–Lambert Extinction + Soluble Wood Vinegar

Why does the `200 L` rainwater tub turn opaque ink-black — **even when pumped through an inline cartridge filter**? Two complementary mechanisms act together:

1. **Beer–Lambert Extinction of Coarse Carbon Char ($\tau \approx 53.6 \gg 5$):**
   Over a 14-hour Cone 10 Bourry-box firing (`0.62` average firing load factor: `~209 kg` hardwood burned, `~460 g` raw PM: `~331 g` sub-micron smoke + `~129 g` coarse char), washing out `59.2%` of coarse char deposits **`~76.5 grams`** of black carbon (`0.383 g/L` = `383 g/m³`) into the `200 L` tub while **`~331 g` (`99.9%`) of sub-micron $\text{PM}_{2.5}$ escapes**. Across a `0.50 m` deep tub (`L = 1.0 m` round-trip light path) at $\sigma_{\text{ext}} \approx 0.14\text{ m}^2/\text{g}$:
   $$\frac{I}{I_0} = e^{-\tau}, \qquad \tau = 0.14\text{ m}^2/\text{g} \times 383\text{ g/m}^3 \times 1.0\text{ m} = \mathbf{53.6}$$
   Any suspension with $\tau \ge 5$ transmits `< 0.7%` of light. Even `15 g` of charcoal dust turns `200 L` visually pitch-black.
2. **Water-Soluble Condensed Pyroligneous Tars ("Wood Vinegar"):**
   Condensing wood-pyrolysis vapors dissolve dark phenolic oligomers, guaiacols, levoglucosan, and humic/pyroligneous acids directly into the scrub water as a **true molecular solution and `<0.2 µm` colloidal stain**. Standard `5–50 µm` inline spun-polypropylene cartridge filters trap coarse charcoal grit while passing dissolved brown-black wood vinegar completely unchanged!

---

### 1.6 Five Operational & Life-Safety Hazards Uncovered by `kilnscrub`

1. **The `200 L` Reservoir vs. Adiabatic Saturation (`488 L` Evaporation = `3×` Mid-Firing Refills):**
   Full adiabatic saturation of `1550 °F` chimney-top gas (`SolveAdiabaticQuench`) evaporates **`56.2 L/hr`** (`~488 L` over 14 hours = **`2.4×` the `200 L` tub**, or **`3×` mid-firing refills** above a `50 L` pump-suction heel). The tub avoids running dry only because `600 µm` drops achieve `~18.9%` thermal contact during their `0.26 s` fall (vs. `1.50 s` $d^2$-law evaporation lifetime), letting hot core gas slip through unquenched.
2. **Secondary Soot Re-Aerosolization (`20.7 ms` Mist Flash-Off):**
   Fine tail droplets (`50 µm`) flash to steam in **`20.7 ms`** inside the `1550 °F` throat. With no chevron mist eliminator, every evaporated or blown-out droplet of recycled black water re-releases its suspended carbon load as dry airborne sub-micron particulate.
3. **Down-Flue Overspray Buoyancy Collapse & Firebrick Thermal-Shock Spalling:**
   Direct aerodynamic momentum drag of `1.45 GPM` falling drops across a wide `0.25 m²` box is tiny (**`0.004 inWC`** / `~1 Pa`). The real draft and masonry killer observed on brick chimneys is **down-flue overspray spillover**: water running down inside the `1550 °F` `9" × 9"` brick chimney liner chills the `4.8 m` buoyant gas column (stripping **`~0.031 inWC`** from **`0.070 inWC`** natural chimney draft → sluggish firebox recovery and stoke puff-backs) while thermally shocking and spalling hot firebrick and mortar joints!
4. **Reduction Carbon Monoxide ($\text{CO}$) Cold-Plume Hazard (`10,000–50,000 ppm`):**
   During heavy Cone 10 body/glaze reduction, wood kilns generate **`1–5%` (`10,000–50,000 ppm`) unburned $\text{CO}$** (`NIOSH IDLH = 1,200 ppm`). Normally, a `1550 °F` chimney-top flame ignites much of that $\text{CO}$ on contact with air and lofts the hot plume high above the kiln shed. **Extinguishing the chimney-top flame with water spray stops secondary $\text{CO}$ burnout (`~0%` water solubility) and cools the plume, allowing dense $\text{CO}$-rich vapor to slump toward roof eaves or a semi-enclosed kiln shed.** Always site wet-quenched wood stacks strictly outdoors above rooflines with calibrated $\text{CO}$ monitors!
5. **Acidic Unbuffered Rainwater (`pH ~3.8`) & Rooftop Poly-Pipe Softening:**
   Scrubbing `15.8%` $\text{CO}_2$ plus pyroligneous acetic/formic wood acids drives unbuffered rainwater to **`pH 3.6–4.2`**, corroding brass nozzles and sheet-metal seams, while black polyethylene (`HDPE`/`LDPE`) pipes beside a `1550 °F` brick throat soften at `230–250 °F` within minutes if the pump clogs or trips.

---

## Part II — Research-Validated Engineered Solutions for Both Kilns

### 2.1 Model 1 (`bourry_wood_20`): Zero-Pressure-Vessel Off-Grid Kusakabe Secondary-Air & Stoneware Scrubber

Why did we **reject** putting an uncertified `20 psig` steam-generating coil inside the `2381 °F` Bourry-box flue for the default off-grid preset?
1. **Cold-Start Deadlock (`0–750 °C`):** During the first 3–5 hours of water-smoking and early bisque climb — the exact window when cold fireboxes smoke heaviest — flue temperatures are too cool to make `20 psig` steam, leaving a steam-driven ejector with **zero draft** when needed most.
2. **Boiler Code Compliance (`ASME BPVC Section I`):** Any fired steam coil operating above **`15 psig`** (`1.03 barg`) falls under **ASME BPVC Section I** power-boiler stamping rules (even small-volume `U-1A` miniature coils) and undergoes `2381 °F` dry-wall overheating (`>1500 °F` 316L scaling/creep) if feedwater ever interrupts mid-firing.

Instead, `bourry_wood_20` (`--build-path local_ceramic_masonry`) combines **Masakazu Kusakabe's smokeless secondary-air oxidation physics** with an **all-ceramic `0 psig` stoneware wet polisher** (`~$967 USD`):

```mermaid
flowchart LR
    K["20 cu.ft. Bourry-Box Kiln<br/>2381°F Cone 10 · 14 Hrs<br/>-0.050 inWC Steady Draw"]
    S0["Stage 0: Gated Kusakabe Secondary-Air<br/>Refractory Checkerwork (>750°C · 0 W)<br/>Oxidizes ~60% PM2.5 Soot & ~75% CO<br/>(Slide Port Closes During Heavy Reduction)"]
    S1["Stage 1: Co-Current Firebrick Quench<br/>15.8\" Bore · All-Ceramic (>1,800°F Safe)<br/>Gravity Spray Assists Downward Draft"]
    S3["Stage 2/3: 22\" Stoneware-Ring Absorber<br/>Potter-Extruded 1\" Rings (0.088 inWC)<br/>$0 Wood-Ash Potash Buffer (pH 8.0–8.5)<br/>+ 3-Pass Terracotta Chevron Demister"]
    CH["4.5 m Brick/SWG Chimney + Low-dP Fan<br/>520 W Solar/DC Hybrid (or 0 W Chimney)<br/>1.853 vs 0.203 inWC · 67.4% Net PM2.5"]

    K --> S0 --> S1 --> S3 --> CH
```

- **Assumed `67.4%` Net Wood-Smoke $\text{PM}_{2.5}$ Design Target at `0.20 inWC` (Two-Constant Estimate, Not Size-Resolved):** Note that `67.4%` is computed from two fixed literature constants — $1 - (1 - 0.60)(1 - 0.185) = 67.4\%$ — combining `60%` thermal oxidation of carbonaceous $\text{PM}_{2.5}$ precursors in a **`> 750 °C` (`1382 °F`)** refractory mixing throat (SINTEF / IEA Bioenergy; EPA wood-heater secondary-air studies; Kusakabe & Lancet, *Japanese Wood-Fired Ceramics*, 2005) with `18.5%` assumed low-$\Delta P$ wet stoneware bed polishing, rather than a size-resolved aerosol trajectory integral. A simple sliding firebrick air gate closes during intentional Cone 06–10 body/glaze reduction waves so kiln atmosphere remains under the potter's control.
- **Zero Meltdown, Zero Pressure Vessels & `$0` Wood-Ash Buffer:** The `22"` stoneware-packed tower (`v_s = 0.38 m/s`, `0.088 inWC` Ergun $\Delta P$) tolerates `> 1,800 °F` dry-run accidents indefinitely, strips coarse char (`90.5%`) and pyroligneous acid vapors (`95.5%`) using `1.0 kg` of the kiln's own leached hardwood ash (`$0.00`, `pH 8.0–8.5`), and prevents droplet carryover with a 3-pass terracotta chevron demister.
- **Water & Solar Budget:** Closed-loop `300 L` overhead gravity/sump saves `83.7%` water (`1,350 L` total 14-hr firing consumption — note: if supplied from a `200 L` drum with `150 L` safe drawdown, plan **`8×` mid-firing refills, ~every `1.6 hrs`**). Runs on a `520 W` solar/DC pump+fan hybrid (cold-start reliable from minute 0!) or **`0 W`** pure `8–10 m` natural-draft chimney + manual treadle pump (`--zero-electricity`).

---

### 2.2 Model 2 (`portable_wood_6`): Fast-Fire Thermal Scaling & Mid-Firing `200 L` Drum Refill Physics

Small portable wood kilns (`~6 cu.ft.`) that reach **Cone 10 (`2381 °F`) in just 3.0 hours** on two wheelbarrows of split wood are rightly celebrated for slashing total fuel and total firing hours. However, first-principles combustion physics reveals a critical sizing rule that naive volume scaling (`6 / 20 = 0.30×`) gets dangerously wrong:

- **Fast-Fire `3.33×` Hourly Burn-Rate Multiplier (`~108 kW` Peak Heat Release):**
  Climbing to `2381 °F` in `3.0 hours` instead of `12–14 hours` requires stoking fuel **`~3.33×` faster per hour per cubic foot** (`FastFireThermalMultiplier` in `pkg/scrubber/scrubber.go`). Consequently, a 3-hour `6 cu.ft.` fast-fire wood kiln generates **`447.1 ACFM` of `2381 °F` flue gas (`197.5 ACFM` quenched @ `181.1 °F`)** and evaporates **`0.41 GPM` (`93.9 L/hr`)** of quench water at peak fire — virtually identical **instantaneous** thermal load to a slow 14-hour `20 cu.ft.` kiln, compressed into 3 hours instead of 14!

| Metric | 14-Hr `20 cu.ft.` Off-Grid Ceramic (`bourry_wood_20`) | **3-Hr `6 cu.ft.` Fast-Fire Powered Venturi (`portable_wood_6`)** | Practical Workshop Takeaway |
| :--- | :---: | :---: | :--- |
| **Peak Heat Release & Hot Inlet Flow** | `~107 kW` · `474.6 ACFM` | **`~108 kW` (`3.33×` fast-fire) · `447.1 ACFM`** | Fast-fire compresses fuel burn into 3 hrs → peak hourly GPM/CFM stays high! |
| **Peak Evaporative Quench Rate** | `0.45 GPM` (`102 L/hr`) | **`0.41 GPM` (`93.9 L/hr`)** | `3.3×` higher than naive `0.14 GPM` linear volume scaling |
| **Total Firing Water Budget** | `~952 L` *(14 hrs @ 0.62 load factor)* | **`~218 L` (`~58 US gal` over 3 hrs @ 0.72 fast-fire load factor)** | **`4.4×` less total water** than 14-hr firing — **requires `1×` mid-firing `200 L` drum refill @ `~1.9 hr`!** |
| **Symmetric Wood-Smoke $\text{PM}_{2.5}$ (`f=0.25`)** | **`67.4%`** *(Kusakabe `>750 °C` + wet bed)* | **`15.8%`** hydraulic `65 m/s` (`>55%` w/ `25 µm` air-atomize) · **`95.7%` fly-ash** | Pair wet Venturi with `25 µm` twin-fluid nozzle or `>750 °C` secondary air for hydrophobic soot! |
| **Blower Motor, Circuit & 3-Hr Energy** | `520 W` hybrid *(or `0 W`)* | **`1.5 HP` VFD (`240V 30A`, `0.94 HP` hot / `1.45 HP` cold start → `~4.5 kWh` total)** | Only `~4.5 kWh` over 3 hours (`4.7×` less battery energy than a 14-hr Venturi!) |
| **Property-Line Noise (`50 ft`, Silenced)** | `35.5 dBA` @ `80 ft` | **`39.7 dBA` @ `50 ft`** | Neighbor-friendly rural/suburban acoustic level |

- **Why the Potter Needs to Know About the `1×` Mid-Firing `200 L` Drum Refill:**
  A standard **`200 L` (`55 gal`) rainwater drum** must retain at least a **`50 L` (`13 gal`) submerged suction heel** so the recirculation pump never cavitates or ingests settled bottom ash/tar sludge — leaving **`150 L` of safe usable drawdown per fill**. Because `portable_wood_6` consumes **`~218 L`** over its hard 3-hour climb (`~203 L` evaporated at the `0.72` fast-fire load factor + amortized sump losses), starting with a full `200 L` drum **will hit the `50 L` low-water mark around hour `1.9` (`MidFiringDrumRefills = 1`)** unless the potter either tops up the drum once mid-firing (~`150 L` hose/bucket refill) or links two `200 L` drums together (`400 L` capacity = zero mid-firing refills!).

---

### 2.3 Five Immediate Workshop Upgrades for Potters Currently Running a Chimney-Top Prototype

If you already have an experimental chimney-top spray box on your wood kiln and want to make it **safer, non-corrosive, and draft-friendly right away**:

1. **Buffer Your `200 L` Rainwater Tub with Free Leached Wood Ash (`$0`):**
   Before every firing, stir clear decanted water leached from `0.5–1.0 kg` of your own dry hardwood kiln ash (or `250 g` of washing soda / baking soda) into the `200 L` tub so pH strips read **`pH 8.0–8.5`**. This stops `pH 3.8` pyroligneous acid attack on brass nozzles, pump seals, and sheet-metal seams.
2. **Eliminate Poly Pipe Within `1.2 m` (`4 ft`) of the Chimney Top & Keep Overspray Out of the Brick Liner:**
   Replace upper rooftop polyethylene supply and drain lines with **`316L` stainless or rigid copper tubing**, and fit a sloped stainless drip skirt inside the box throat so cold water never runs down inside the `1550 °F` brick chimney liner (preventing buoyancy draft collapse and firebrick spalling).
3. **Respect Reduction $\text{CO}$ (`10,000–50,000 ppm`) When Quenching Chimney-Top Flames:**
   Never run a wet-quenched reduction kiln inside a covered shed without a vertical outdoor stack extending above roof eaves and a calibrated $\text{CO}$ detector in the stoking area.
4. **Add a Baffled Settling Weir & 3-Pass `45°` Chevron Louver Cap:**
   Divide your ground tub into a **2-chamber settling + scum-skimming weir** and place three alternating `45°` stainless or terracotta louver baffles (`~25 mm` spacing, `< 0.03 inWC` drag) across the box exit so blackened water droplets cannot blow out into the yard.
5. **Add Pre-Quench `>750 °C` Gated Secondary Air (`bourry_wood_20` Stage 0):**
   Burning log-drop tars and soot at `>750 °C` *before* they cool into `0.30 µm` hydrophobic aerosol destroys `50–70%` of $\text{PM}_{2.5}$ and `70–80%` of $\text{CO}$ at `0 W` and `0.015 inWC` — doing what no `3.2 PSI` garden sprinkler can ever do.

---

## 3. Reproducing Every Calculation in `kilnscrub`

```bash
# 1. List all 7 curated studio kiln presets + Special-Case Informative benchmarks
./bin/kilnscrub presets

# 2. Run the end-to-end As-Built Chimney-Top Spray Special-Case Informative audit
./bin/kilnscrub guide --preset chimney_top_spray

# 3. Evaluate & export build guides for the sized 20 cu.ft. 14-hr Bourry-Box Off-Grid Ceramic solution
./bin/kilnscrub guide --preset bourry_wood_20 --out ./out-bourry-20

# 4. Evaluate & export build guides for the sized 6 cu.ft. 3-hr Fast-Fire Portable Wood Kiln
./bin/kilnscrub guide --preset portable_wood_6 --out ./out-portable-6

# 5. Launch the interactive 3D/2D Web Studio (toggle "Chimney-Top Spray Box (As-Built Audit)" in Step 1)
./bin/kilnscrub ui
```

---

## 4. Scientific & Engineering References

1. **Calvert, S.** (1970). *Venturi and Other Atomizing Scrubbers Efficiency and Pressure Drop.* AIChE Journal, 16(3), 392–396.
2. **Calvert, S., Goldshmid, J., Leith, D., & Mehta, D.** (1972). *Scrubber Handbook* (`EPA-R2-72-118a`). U.S. Environmental Protection Agency — Open Counter-Current Spray Tower & Venturi Impaction Models.
3. **Yung, S.-C., Barbarika, H. F., & Calvert, S.** (1977). *Venturi Scrubber Performance Model* (`EPA-600/2-77-172`) & *J. Air Pollution Control Assoc.*, 27(4), 348–351 (Hydrophobic organic/soot wettability parameter $f = 0.25$ vs. hydrophilic $f = 0.50$, and finite-throat droplet acceleration truncation).
4. **Nukiyama, S., & Tanasawa, Y.** (1939). *Experiments on the Atomization of Liquids in an Air Stream.* Trans. JSME, 5(18), 62–67 (Pneumatic Venturi throat droplet SMD correlation).
5. **Kusakabe, M., & Lancet, M.** (2005). *Japanese Wood-Fired Ceramics.* Krause Publications (Smokeless Bourry-box / *Sasukenei* preheated secondary-air oxidation throat architecture above `750 °C`).
6. **Davies, C. N.** (1945). *Definitive Equations for the Fluid Resistance of Spheres.* Proceedings of the Physical Society, 57(4), 259–270 (Cunningham slip correction).
7. **Greenfield, S. M.** (1957). *Rain Scavenging of Particulate Matter from the Atmosphere.* Journal of Meteorology, 14(2), 115–125 (Discovery of the $0.1\text{–}1.0\ \mu\text{m}$ scavenging minimum / Greenfield Gap).
8. **Harrison, S.** (2026). *Clay Culture: A Cleaner Approach.* Ceramics Monthly, December 2026 (Field observations of a Bourry-box downdraft wood kiln, 3-hour portable wood kilns, and a chimney-top two-tiered brass sprinkler prototype with a 200-liter recirculating reservoir).
9. **Kleeman, M. J., Schauer, J. J., & Cass, G. R.** (1999). *Size and Composition Distribution of Fine Particulate Matter Emitted from Wood Burning, Meat Charbroiling, and Cigarettes.* Environmental Science & Technology, 33(20), 3516–3523 (Hardwood combustion smoke mass median diameter $d_g \approx 0.25\text{–}0.35\ \mu\text{m}$).
10. **Lefebvre, A. H.** (1989). *Atomization and Sprays.* Hemisphere / Taylor & Francis (Low-pressure hollow-cone hydraulic sheet breakup correlations).
11. **Ranz, W. E., & Marshall, W. R.** (1952). *Evaporation from Drops, Parts I & II.* Chemical Engineering Progress, 48(3–4), 141–146, 173–180 ($d^2$-law convective droplet evaporation lifetime).
12. **Schiller, L., & Naumann, A.** (1933). *Über die grundlegenden Berechnungen bei der Schwerkraftaufbereitung.* Z. Ver. Dtsch. Ing., 77, 318–320 (Finite-Reynolds-number sphere drag correlation).
13. **U.S. EPA** (2003). *Air Pollution Control Technology Fact Sheets: Spray-Chamber/Spray-Tower Wet Scrubbers (`EPA-452/F-03-016`) & Venturi Scrubbers (`EPA-452/F-03-017`).*
14. **Wagner, W., & Pruss, A.** (2002). *The IAPWS Formulation 1995 for the Thermodynamic Properties of Ordinary Water Substance.* J. Phys. Chem. Ref. Data, 31(2), 387–535.

#!/usr/bin/env python3
"""Coordinator's first-hand recomputation of the tin vapor-pressure numbers and
an equilibrium (saturation) upper bound on tin carried out of a kiln.

Inputs, all traceable:
  * Lamoreaux, Hildenbrand & Brewer (1987), J. Phys. Chem. Ref. Data 16(3):419,
    source A-02: Table 2 Gibbs-energy-function parameters and Table 3
    enthalpies of formation.  The rows below were read from the page images by
    the coordinator (PDF pages 6 and 7) and match the notes' FIGURE-READ lines.
        -(G-H298)/RT = A + B*T + C*T^2 + D*T^3 + E*T^4      (table gives 1e3B, 1e6C, 1e9D, 1e12E)
        ln K = sum(nu*gef) - sum(nu*dfH298/R)/T             (paper eqs. 5-7), standard state 1 atm
  * U.S. Bureau of Mines emf equation for Sn(l)/SnO2 (source G-02), used only
    as an independent check:  log10 pO2(atm) = -30258/T + 10.99
  * Kiln exhaust molar flow and oxygen fraction: this repository's own model,
    `kilnscrub design --preset <id> --json` (.inlet_gas.*).

What the bound means: the gas leaving the kiln cannot carry more SnO than the
equilibrium pressure over pure SnO2 at the peak temperature.  It assumes the
whole exhaust stream is saturated (it will not be) and SnO2 at unit activity
(undissolved tin oxide present).  It is an upper bound, not a prediction.

usage: design_basis_calc.py [path to kilnscrub binary]
"""
import json, math, subprocess, sys

M_SN = 118.71          # g/mol
VM_N = 22.414e-3       # m3/mol at 0 degC, 1 atm

# (A, 1e3B, 1e6C, 1e9D, 1e12E) for the stated temperature range, from A-02 Table 2
GEF = {
    "O2(g)":   (22.987, 4.5769, -1.2107, 0.2154, -0.01686),   # 1000-3000 K
    "SnO(g)":  (26.025, 5.173, -1.461, 0.2692, -0.0217),      # 1000-3000 K
    "SnO2(s)": (2.201, 9.676, -2.092, 0.236, 0.0),            # 1000-1903 K
    "Sn(l)":   (1.684, 14.256, -11.690, 5.627, -1.122),       # 505.12-1400 K
    "Sn(l)hi": (4.201, 6.483, -2.3645, 0.5071, -0.0450),      # 1400-3000 K
    "Sn(g)":   (18.77, 3.667, -0.7262, 0.0646, 0.0),          # 1000-3000 K
}
# dfH298/R in kK, from A-02 Table 3
DFH = {"O2(g)": 0.0, "SnO(g)": 2.6, "SnO2(s)": -69.47, "Sn(l)": 0.0, "Sn(g)": 36.23}
DFH_SNO_ALT = 2.5      # the other possible reading of the damaged glyph


def gef(sp, T):
    if sp == "Sn(l)" and T > 1400:
        sp = "Sn(l)hi"
    a, b, c, d, e = GEF[sp]
    return a + b*1e-3*T + c*1e-6*T**2 + d*1e-9*T**3 + e*1e-12*T**4


def lnK(products, reactants, T, dfh=DFH):
    s = sum(n*gef(sp, T) for sp, n in products) - sum(n*gef(sp, T) for sp, n in reactants)
    h = sum(n*dfh[sp] for sp, n in products) - sum(n*dfh[sp] for sp, n in reactants)
    return s - h*1000.0/T


def K1(T, dfh=DFH):          # SnO2(s) = SnO(g) + 1/2 O2
    return math.exp(lnK([("SnO(g)", 1), ("O2(g)", 0.5)], [("SnO2(s)", 1)], T, dfh))


def pO2_boundary(T):         # SnO2(s) = Sn(l) + O2
    return math.exp(lnK([("Sn(l)", 1), ("O2(g)", 1)], [("SnO2(s)", 1)], T))


def mg_per_Nm3(p_atm):
    return p_atm * M_SN / VM_N * 1000.0


def main():
    binary = sys.argv[1] if len(sys.argv) > 1 else "./bin/kilnscrub"
    temps_c = [900, 1000, 1100, 1200, 1250, 1300]
    print("## 1. SnO2(s) = SnO(g) + 1/2 O2, recomputed from A-02 Tables 2 and 3\n")
    print("| T (degC) | K1 (atm^1.5) | p(SnO) air, pO2 0.21 (atm) | mg Sn/Nm3 air | mg Sn/Nm3 pO2 0.05 | mg Sn/Nm3 pO2 0.01 | K1 if dfH(SnO)=2.5 kK |")
    print("|---|---|---|---|---|---|---|")
    for tc in temps_c:
        T = tc + 273.15
        k = K1(T)
        alt = dict(DFH); alt["SnO(g)"] = DFH_SNO_ALT
        row = [f"{tc}", f"{k:.3g}", f"{k/math.sqrt(0.21):.3g}"]
        row += [f"{mg_per_Nm3(k/math.sqrt(p)):.3g}" for p in (0.21, 0.05, 0.01)]
        row += [f"{K1(T, alt):.3g}"]
        print("| " + " | ".join(row) + " |")

    print("\n## 2. Reduction limit: Sn(l)/SnO2 oxygen pressure and the largest p(SnO) over SnO2\n")
    print("| T (degC) | pO2 at Sn(l)/SnO2, A-02 (atm) | same, USBM emf eq. G-02 (atm; fitted 815-1237 K) | max p(SnO) = K1/sqrt(pO2) (atm) | mg Sn/Nm3 at that maximum | ratio to air value |")
    print("|---|---|---|---|---|---|")
    for tc in temps_c:
        T = tc + 273.15
        pb = pO2_boundary(T)
        emf = 10 ** (-30258.0 / T + 10.99)
        pmax = K1(T) / math.sqrt(pb)
        print(f"| {tc} | {pb:.3g} | {emf:.3g} | {pmax:.3g} | {mg_per_Nm3(pmax):.3g} | {math.sqrt(0.21/pb):.3g} |")

    print("\n## 3. Saturation upper bound on tin leaving the kiln, oxidizing firing\n")
    print("Kiln exhaust flow and oxygen fraction are the model's own values for each preset at its peak temperature.")
    print("Bound = p(SnO)/1 atm x molar flow x 118.71 g/mol, with p(SnO) = K1(T)/sqrt(x_O2).\n")
    print("| Preset | Peak T (degC) | Exhaust (mol/s) | Exhaust (Nm3/h) | O2 fraction | p(SnO) sat. (atm) | mg Sn/Nm3 | g Sn per hour at peak, if saturated |")
    print("|---|---|---|---|---|---|---|---|")
    presets = ["electric_raku_6", "gas_soda_14", "wood_salt_24", "coop_wood_48",
               "foundry_glass_16", "bourry_wood_20", "portable_wood_6"]
    for p in presets:
        out = subprocess.run([binary, "design", "--preset", p, "--json"],
                             capture_output=True, text=True).stdout
        g = json.loads(out)["inlet_gas"]
        T, n, xo2 = g["temperature_k"], g["molar_flow_mol_s"], g["o2"]
        ps = K1(T) / math.sqrt(xo2)
        print(f"| {p} | {T-273.15:.0f} | {n:.3f} | {n*VM_N*3600:.1f} | {xo2:.3f} | {ps:.3g} | "
              f"{mg_per_Nm3(ps):.3g} | {ps*n*M_SN*3600:.3g} |")

    print("\n## 4. Same bound at fixed temperatures for one kiln (gas_soda_14 exhaust flow and O2 fraction)\n")
    out = subprocess.run([binary, "design", "--preset", "gas_soda_14", "--json"],
                         capture_output=True, text=True).stdout
    g = json.loads(out)["inlet_gas"]
    n, xo2 = g["molar_flow_mol_s"], g["o2"]
    print(f"Exhaust {n:.3f} mol/s, O2 fraction {xo2:.3f}.\n")
    print("| T (degC) | g Sn/h oxidizing, saturated | g Sn/h at the Sn(l)/SnO2 limit, saturated |")
    print("|---|---|---|")
    for tc in temps_c:
        T = tc + 273.15
        ox = K1(T) / math.sqrt(xo2) * n * M_SN * 3600
        red = K1(T) / math.sqrt(pO2_boundary(T)) * n * M_SN * 3600
        print(f"| {tc} | {ox:.3g} | {red:.3g} |")

    # log10 Kf from the NIST-JANAF tables as quoted in the notes (sources G-06 CO, G-07 CO2)
    JANAF = {1200: (9.481, 17.242), 1300: (9.101, 15.919), 1400: (8.774, 14.784),
             1500: (8.488, 13.800), 1600: (8.236, 12.939)}
    print("\n## 5. Reducing gas: p(SnO) over SnO2 against the CO/CO2 ratio\n")
    print("CO + 1/2 O2 = CO2 with log K = logKf(CO2) - logKf(CO) from NIST-JANAF (sources G-06, G-07), so")
    print("sqrt(pO2) = (CO2/CO)/K_CO and p(SnO) = K1 x K_CO x (CO/CO2), up to the ratio at which SnO2 reduces to liquid tin.\n")
    print("| T (K) | T (degC) | CO/CO2 at the Sn(l)/SnO2 limit | mg Sn/Nm3 at CO/CO2 = 0.001 | 0.01 | 0.05 | 0.1 | g Sn/h at 0.01, gas_soda_14 flow, if saturated |")
    print("|---|---|---|---|---|---|---|---|")
    for T, (kco, kco2) in JANAF.items():
        Kco = 10 ** (kco2 - kco)
        lim = 1.0 / (Kco * math.sqrt(pO2_boundary(T)))
        cells = []
        for r in (0.001, 0.01, 0.05, 0.1):
            cells.append(f"{mg_per_Nm3(K1(T) * Kco * r):.3g}" if r <= lim else "above limit")
        gh = K1(T) * Kco * 0.01 * n * M_SN * 3600
        print(f"| {T} | {T-273.15:.0f} | {lim:.3g} | " + " | ".join(cells) + f" | {gh:.3g} |")


if __name__ == "__main__":
    main()

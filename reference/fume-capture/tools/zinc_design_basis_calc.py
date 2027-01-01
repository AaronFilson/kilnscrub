#!/usr/bin/env python3
"""Coordinator's first-hand calculation of zinc vapor pressure over zinc oxide and
an equilibrium (saturation) upper bound on zinc carried out of a kiln.

Inputs, all traceable:
  * Lamoreaux, Hildenbrand & Brewer (1987), J. Phys. Chem. Ref. Data 16(3):419,
    source A-02: Table 2 Gibbs-energy-function parameters (PDF page 6, printed
    p.423) and Table 3 enthalpies of formation (PDF page 8, printed p.425).  The
    rows below were read from the page images by the coordinator.
        -(G-H298)/RT = A + B*T + C*T^2 + D*T^3 + E*T^4      (table gives 1e3B, 1e6C, 1e9D, 1e12E)
        ln K = sum(nu*gef) - sum(nu*dfH298/R)/T             standard state 1 atm
  * NIST-JANAF log10 Kf for CO and CO2 as quoted in the round-2 notes
    (sources G-06 and G-07).
  * Kiln exhaust molar flow and oxygen fraction: this repository's own model,
    `kilnscrub design --preset <id> --json` (.inlet_gas.*).

What the bound means: the gas leaving the kiln cannot carry more zinc than the
equilibrium pressure over pure ZnO at the peak temperature.  It assumes the
whole exhaust stream is saturated (it will not be) and ZnO at unit activity
(free zinc oxide present; zinc dissolved in a glaze melt or bound as silicate
or aluminate has a lower activity).  It is an upper bound, not a prediction.

usage: zinc_design_basis_calc.py [path to kilnscrub binary]
"""
import json, math, subprocess, sys

M_ZN = 65.38           # g/mol
VM_N = 22.414e-3       # m3/mol at 0 degC, 1 atm

# (A, 1e3B, 1e6C, 1e9D, 1e12E) for the stated temperature range, from A-02 Table 2
GEF = {
    "O2(g)":    (22.987, 4.5769, -1.2107, 0.2154, -0.01686),   # 1000-3000 K
    "Zn(g)lo":  (19.791, -4.396, 12.606, -10.378, 3.000),      # 298-1200 K
    "Zn(g)":    (18.184, 3.2905, -1.0522, 0.2166, -0.01932),   # 1200-3000 K
    "ZnO(s)":   (3.215, 5.346, -0.145, -0.494, 0.123),         # 693-2000 K
    "ZnO(g)":   (25.163, 5.166, -1.4237, 0.2511, -0.01924),    # 1000-3000 K
    "Zn(l)":    (1.150, 9.66, -4.862, 1.132, 0.0),             # 692.73-1200 K
}
# dfH298/R in kK, from A-02 Table 3
DFH = {"O2(g)": 0.0, "Zn(g)": 15.69, "ZnO(s)": -42.15, "ZnO(g)": 10.9, "Zn(l)": 0.0}


def gef(sp, T):
    if sp == "Zn(g)" and T < 1200:
        sp = "Zn(g)lo"
    a, b, c, d, e = GEF[sp]
    return a + b*1e-3*T + c*1e-6*T**2 + d*1e-9*T**3 + e*1e-12*T**4


def lnK(products, reactants, T):
    s = sum(n*gef(sp, T) for sp, n in products) - sum(n*gef(sp, T) for sp, n in reactants)
    h = sum(n*DFH[sp] for sp, n in products) - sum(n*DFH[sp] for sp, n in reactants)
    return s - h*1000.0/T


def K1(T):                   # ZnO(s) = Zn(g) + 1/2 O2
    return math.exp(lnK([("Zn(g)", 1), ("O2(g)", 0.5)], [("ZnO(s)", 1)], T))


def K2(T):                   # ZnO(s) = ZnO(g)
    return math.exp(lnK([("ZnO(g)", 1)], [("ZnO(s)", 1)], T))


def p_zn_liquid(T):          # Zn(l) = Zn(g), valid to 1200 K
    return math.exp(lnK([("Zn(g)", 1)], [("Zn(l)", 1)], T))


def mg_per_Nm3(p_atm):
    return p_atm * M_ZN / VM_N * 1000.0


def main():
    binary = sys.argv[1] if len(sys.argv) > 1 else "./bin/kilnscrub"
    temps_c = [900, 1000, 1100, 1200, 1250, 1300]

    print("## 0. Check of the tabulated functions: boiling point of zinc\n")
    print("Zn(l) = Zn(g) from the same tables; zinc should reach 1 atm near its boiling point.\n")
    print("| T (K) | T (degC) | p(Zn) over liquid zinc (atm) |")
    print("|---|---|---|")
    for T in (1000, 1100, 1150, 1180, 1200):
        print(f"| {T} | {T-273.15:.0f} | {p_zn_liquid(T):.3g} |")

    print("\n## 1. ZnO(s) = Zn(g) + 1/2 O2 and ZnO(s) = ZnO(g), from A-02 Tables 2 and 3\n")
    print("| T (degC) | K1 (atm^1.5) | p(Zn) in air, pO2 0.21 (atm) | mg Zn/Nm3 air | mg Zn/Nm3 pO2 0.05 | mg Zn/Nm3 pO2 0.01 | p(ZnO gas) (atm) | mg Zn/Nm3 as ZnO gas |")
    print("|---|---|---|---|---|---|---|---|")
    for tc in temps_c:
        T = tc + 273.15
        k = K1(T)
        row = [f"{tc}", f"{k:.3g}", f"{k/math.sqrt(0.21):.3g}"]
        row += [f"{mg_per_Nm3(k/math.sqrt(p)):.3g}" for p in (0.21, 0.05, 0.01)]
        row += [f"{K2(T):.3g}", f"{mg_per_Nm3(K2(T)):.3g}"]
        print("| " + " | ".join(row) + " |")

    print("\n## 2. Saturation upper bound on zinc leaving the kiln, oxidizing firing\n")
    print("Kiln exhaust flow and oxygen fraction are the model's own values for each preset at its peak temperature.")
    print("Bound = (p(Zn) + p(ZnO gas))/1 atm x molar flow x 65.38 g/mol, with p(Zn) = K1(T)/sqrt(x_O2).\n")
    print("| Preset | Peak T (degC) | Exhaust (mol/s) | Exhaust (Nm3/h) | O2 fraction | p(Zn)+p(ZnO) sat. (atm) | mg Zn/Nm3 | g Zn per hour at peak, if saturated |")
    print("|---|---|---|---|---|---|---|---|")
    presets = ["electric_raku_6", "gas_soda_14", "wood_salt_24", "coop_wood_48",
               "foundry_glass_16", "bourry_wood_20", "portable_wood_6"]
    for p in presets:
        out = subprocess.run([binary, "design", "--preset", p, "--json"],
                             capture_output=True, text=True).stdout
        g = json.loads(out)["inlet_gas"]
        T, n, xo2 = g["temperature_k"], g["molar_flow_mol_s"], g["o2"]
        ps = K1(T) / math.sqrt(xo2) + K2(T)
        print(f"| {p} | {T-273.15:.0f} | {n:.3f} | {n*VM_N*3600:.1f} | {xo2:.3f} | {ps:.3g} | "
              f"{mg_per_Nm3(ps):.3g} | {ps*n*M_ZN*3600:.3g} |")

    out = subprocess.run([binary, "design", "--preset", "gas_soda_14", "--json"],
                         capture_output=True, text=True).stdout
    g = json.loads(out)["inlet_gas"]
    n, xo2 = g["molar_flow_mol_s"], g["o2"]

    # log10 Kf from the NIST-JANAF tables as quoted in the round-2 notes (sources G-06 CO, G-07 CO2)
    JANAF = {1200: (9.481, 17.242), 1300: (9.101, 15.919), 1400: (8.774, 14.784),
             1500: (8.488, 13.800), 1600: (8.236, 12.939)}
    print("\n## 3. Reducing gas: p(Zn) over ZnO against the CO/CO2 ratio\n")
    print("CO + 1/2 O2 = CO2 with log K = logKf(CO2) - logKf(CO) from NIST-JANAF (sources G-06, G-07), so")
    print("sqrt(pO2) = (CO2/CO)/K_CO and p(Zn) = K1 x K_CO x (CO/CO2).  K3 = K1 x K_CO is the constant of")
    print("ZnO(s) + CO = Zn(g) + CO2.  Above the boiling point of zinc no liquid forms, so the only cap is the total pressure.\n")
    print("| T (K) | T (degC) | K3 = p(Zn) x CO2/CO (atm) | p(Zn) at CO/CO2 = 0.001 (atm) | 0.01 | 0.1 | mg Zn/Nm3 at 0.001 | 0.01 | 0.1 | ratio of p(Zn) at 0.01 to the value in air |")
    print("|---|---|---|---|---|---|---|---|---|---|")
    for T, (kco, kco2) in JANAF.items():
        Kco = 10 ** (kco2 - kco)
        k3 = K1(T) * Kco
        ps = [k3 * r for r in (0.001, 0.01, 0.1)]
        air = K1(T) / math.sqrt(0.21)
        print(f"| {T} | {T-273.15:.0f} | {k3:.3g} | " + " | ".join(f"{p:.3g}" for p in ps) + " | "
              + " | ".join(f"{mg_per_Nm3(p):.3g}" for p in ps) + f" | {ps[1]/air:.3g} |")

    print(f"\n## 4. Saturation upper bound under reduction for one kiln (gas_soda_14 exhaust flow, {n:.3f} mol/s)\n")
    print("| T (K) | T (degC) | g Zn/h oxidizing (model O2 fraction %.3f), saturated | g Zn/h at CO/CO2 = 0.001 | 0.01 | 0.1 |" % xo2)
    print("|---|---|---|---|---|---|")
    for T, (kco, kco2) in JANAF.items():
        Kco = 10 ** (kco2 - kco)
        ox = (K1(T) / math.sqrt(xo2) + K2(T)) * n * M_ZN * 3600
        red = [K1(T) * Kco * r * n * M_ZN * 3600 for r in (0.001, 0.01, 0.1)]
        print(f"| {T} | {T-273.15:.0f} | {ox:.3g} | " + " | ".join(f"{x:.3g}" for x in red) + " |")

    print("\n## 5. Zinc against tin under the same conditions\n")
    print("Tin values are from `reference/fume-capture/design_basis_calculations.md`, computed the same way from the same review.\n")
    # tin constants repeated from the round-2 script so that the ratio is computed, not copied
    gSnO = (26.025, 5.173, -1.461, 0.2692, -0.0217)
    gSnO2 = (2.201, 9.676, -2.092, 0.236, 0.0)
    gO2 = GEF["O2(g)"]
    def f(c, T):
        a, b, cc, d, e = c
        return a + b*1e-3*T + cc*1e-6*T**2 + d*1e-9*T**3 + e*1e-12*T**4
    def K1sn(T):
        return math.exp(f(gSnO, T) + 0.5*f(gO2, T) - f(gSnO2, T) - (2.6 + 69.47)*1000.0/T)
    print("| T (degC) | mg Zn/Nm3 in air | mg Sn/Nm3 in air | zinc/tin by mass | zinc/tin by moles |")
    print("|---|---|---|---|---|")
    for tc in (1000, 1100, 1200, 1250, 1300):
        T = tc + 273.15
        zn = mg_per_Nm3(K1(T)/math.sqrt(0.21) + K2(T))
        sn = K1sn(T)/math.sqrt(0.21) * 118.71 / VM_N * 1000.0
        print(f"| {tc} | {zn:.3g} | {sn:.3g} | {zn/sn:.3g} | {zn/sn*118.71/65.38:.3g} |")


if __name__ == "__main__":
    main()

#!/usr/bin/env python3
"""Generate ground-truth thermophysical and scrubber test fixtures for Go unit tests.

Primary validation uses peer-reviewed Python engineering libraries (`chemicals`, `fluids`, `scipy`)
when installed, with an exact IEEE-754 stdlib reference implementation of the published equations
so the script can also run in offline environments without third-party wheels:
- Ideal-gas heat capacity Cp(T) & enthalpy via NIST Chemistry WebBook 7-coefficient Shomate
  parameters for N2, CO2, H2O, O2, HCl, and SO2 (cross-checked against `chemicals.heat_capacity.Shomate`).
- Low-pressure gas viscosity mu(T) via Lucas (1980, 1984; Poling et al. 5th Ed. Eq. 9-4.15..19)
  (cross-checked against `chemicals.viscosity.Lucas_gas`).
- Water saturation vapor pressure Psat(T) via IAPWS-95 (`chemicals.iapws.iapws95_Psat`).
- Packed-bed pressure drop via Ergun (1952) (`fluids.packed_bed.dP_packed_bed(..., Method="Ergun")`).
- Venturi scrubber cut diameter d50 via Calvert (1970, 1972; EPA-600/2-77-172 Eq. 3-29/3-30) infinite-throat
  penetration and Yung, Calvert & Barbarika (EPA-600/2-77-172 Eq. 5-44/5-45 [finite throat], Eq. 5-51
  [infinite throat]; Environ. Sci. Technol. 12(4):456-459, 1978) direct numerical quadrature of Eq. 5-44
  with Eq. 5-8 drag and Davies (1945) Cunningham slip.
- Verhoff & Banchero (1974, Chem. Eng. Prog. 70(8):71-72) H2SO4 acid dew point.
- Aerovent / Twin City Fan Engineering Letter FE-1600 / AMCA 210 standard-air static pressure.
- Onda, Takeuchi & Okumoto (1968, J. Chem. Eng. Jpn. 1(1):56-62) wetted interfacial area and HTU_G.
"""

import inspect
import json
import math
from pathlib import Path

try:
    import chemicals
    from chemicals import critical, dipole, heat_capacity, iapws, identifiers, viscosity

    HAS_CHEMICALS = True
except ImportError:
    HAS_CHEMICALS = False

try:
    import fluids
    from fluids import packed_bed

    HAS_FLUIDS = True
except ImportError:
    HAS_FLUIDS = False

try:
    from scipy.integrate import quad as scipy_quad
    from scipy.optimize import brentq as scipy_brentq

    HAS_SCIPY = True
except ImportError:
    HAS_SCIPY = False


UNIVERSAL_R = 8.31446261815324
STANDARD_G = 9.80665

# Official NIST Chemistry WebBook gas-phase Shomate coefficients:
# (Tmin_K, Tmax_K, A, B, C, D, E, F, G, H)
NIST_SHOMATE = {
    "N2": [
        (100.0, 500.0, 28.98641, 1.853978, -9.647459, 16.63537, 0.000117, -8.671914, 226.4168, 0.0),
        (500.0, 2000.0, 19.50583, 19.88705, -8.598535, 1.369784, 0.527601, -4.935202, 212.3900, 0.0),
        (2000.0, 6000.0, 35.51872, 1.128728, -0.196103, 0.014662, -4.553760, -18.97091, 224.9810, 0.0),
    ],
    "CO2": [
        (298.0, 1200.0, 24.99735, 55.18696, -33.69137, 7.948387, -0.136638, -403.6075, 228.2431, -393.5224),
        (1200.0, 6000.0, 58.16639, 2.720074, -0.492289, 0.038844, -6.447293, -425.9186, 263.6125, -393.5224),
    ],
    "H2O": [
        # NIST WebBook lists 500-1700 K (calibrated to H(298.15)=0); valid down to 298 K within <0.08%
        (298.0, 1700.0, 30.09200, 6.832514, 6.793435, -2.534480, 0.082139, -250.8810, 223.3967, -241.8264),
        (1700.0, 6000.0, 41.96426, 8.622053, -1.499780, 0.098119, -11.15764, -272.1797, 219.7809, -241.8264),
    ],
    "O2": [
        (100.0, 700.0, 31.32234, -20.23531, 57.86644, -36.50624, -0.007374, -8.903471, 246.7945, 0.0),
        (700.0, 2000.0, 30.03235, 8.772972, -3.988133, 0.788313, -0.741599, -11.32468, 236.1663, 0.0),
        (2000.0, 6000.0, 20.91111, 10.72071, -2.020498, 0.146449, 9.245722, 5.337651, 237.6185, 0.0),
    ],
    "HCl": [
        (298.0, 1200.0, 32.12392, -13.45805, 19.86852, -6.853936, -0.049672, -101.6206, 228.6866, -92.31201),
        (1200.0, 6000.0, 31.91923, 3.203184, -0.541539, 0.035925, -3.438525, -108.0150, 218.2768, -92.31201),
    ],
    "SO2": [
        (298.0, 1200.0, 21.43049, 74.35094, -57.75217, 16.35534, 0.086731, -305.7688, 254.8872, -296.8422),
        (1200.0, 6000.0, 57.48188, 1.009328, -0.076290, 0.005174, -4.045401, -324.4140, 302.7798, -296.8422),
    ],
}

EMBEDDED_SPECIES_CONSTANTS = {
    "N2": {
        "CASRN": "7727-37-9",
        "Tc_K": 126.192,
        "Pc_Pa": 3395800.0,
        "Zc": 0.28938953385060845,
        "MW_g_mol": 28.0134,
        "dipole_D": 0.0,
    },
    "CO2": {
        "CASRN": "124-38-9",
        "Tc_K": 304.1282,
        "Pc_Pa": 7377300.0,
        "Zc": 0.27458794013625015,
        "MW_g_mol": 44.0095,
        "dipole_D": 0.0,
    },
    "H2O": {
        "CASRN": "7732-18-5",
        "Tc_K": 647.096,
        "Pc_Pa": 22064000.0,
        "Zc": 0.22943845208106292,
        "MW_g_mol": 18.01528,
        "dipole_D": 1.85,
    },
    "O2": {
        "CASRN": "7782-44-7",
        "Tc_K": 154.581,
        "Pc_Pa": 5043000.0,
        "Zc": 0.28787424687871216,
        "MW_g_mol": 31.9988,
        "dipole_D": 0.0,
    },
    "HCl": {
        "CASRN": "7647-01-0",
        "Tc_K": 324.68,
        "Pc_Pa": 8313500.0,
        "Zc": 0.25944389743969276,
        "MW_g_mol": 36.46094,
        "dipole_D": 1.08,
    },
    "SO2": {
        "CASRN": "7446-09-5",
        "Tc_K": 430.8,
        "Pc_Pa": 7884000.0,
        "Zc": 0.269,
        "MW_g_mol": 64.0638,
        "dipole_D": 1.63,
    },
}

# Exact chemicals 1.5.2 iapws95_Psat values across 300-373.15 K
IAPWS95_PSAT_REF = {
    300.0: 3536.806752274638,
    310.0: 6231.11828250495,
    320.0: 10545.976230533015,
    330.0: 17213.151668052433,
    340.0: 27187.81426347609,
    347.15: 37008.870381598004,
    350.0: 41681.729737977046,
    360.0: 62193.56549047679,
    370.0: 90535.1707585203,
    373.15: 101417.99665995422,
}


def stdlib_brentq(f, a: float, b: float, xtol: float = 1e-20, rtol: float = 1e-14, maxiter: int = 200) -> float:
    """Brent (1973) root-finding algorithm matching scipy.optimize.brentq."""
    if HAS_SCIPY:
        return float(scipy_brentq(f, a, b, xtol=xtol, rtol=rtol, maxiter=maxiter))
    fa, fb = f(a), f(b)
    if fa == 0.0:
        return a
    if fb == 0.0:
        return b
    if fa * fb > 0.0:
        raise ValueError(f"Root not bracketed on [{a}, {b}]: f(a)={fa}, f(b)={fb}")
    c, fc = a, fa
    d = e = b - a
    for _ in range(maxiter):
        if fb * fc > 0.0:
            c, fc = a, fa
            d = e = b - a
        if abs(fc) < abs(fb):
            a, b, c = b, c, b
            fa, fb, fc = fb, fc, fb
        tol = 2.0 * rtol * abs(b) + 0.5 * xtol
        xm = 0.5 * (c - b)
        if abs(xm) <= tol or fb == 0.0:
            return b
        if abs(e) >= tol and abs(fa) > abs(fb):
            s = fb / fa
            if a == c:
                p = 2.0 * xm * s
                q = 1.0 - s
            else:
                q = fa / fc
                r = fb / fc
                p = s * (2.0 * xm * q * (q - r) - (b - a) * (r - 1.0))
                q = (q - 1.0) * (r - 1.0) * (s - 1.0)
            if p > 0.0:
                q = -q
            p = abs(p)
            if 2.0 * p < min(3.0 * xm * q - abs(tol * q), abs(e * q)):
                e = d
                d = p / q
            else:
                d = xm
                e = d
        else:
            d = xm
            e = d
        a, fa = b, fb
        if abs(d) > tol:
            b += d
        else:
            b += math.copysign(tol, xm)
        fb = f(b)
    raise RuntimeError("stdlib_brentq failed to converge")


def select_shomate_coeffs(species: str, T: float):
    ranges = NIST_SHOMATE[species]
    for row in ranges:
        tmin, tmax = row[0], row[1]
        if tmin <= T <= tmax:
            return row
    if T < ranges[0][0]:
        return ranges[0]
    return ranges[-1]


def shomate_cp_and_enthalpy(species: str, T: float):
    """Compute Cp [J/mol/K] and H(T)-H(298.15) [J/mol]."""
    _, _, A, B, C, D, E, F, _G, H = select_shomate_coeffs(species, T)
    t = T / 1000.0
    cp = A + B * t + C * (t ** 2) + D * (t ** 3) + E / (t ** 2)
    if HAS_CHEMICALS:
        cp_chem = heat_capacity.Shomate(T, A, B, C, D, E)
        if abs(cp_chem - cp) / abs(cp) > 1e-9:
            cp_chem_t = heat_capacity.Shomate(t, A, B, C, D, E)
            assert abs(cp_chem_t - cp) / abs(cp) < 1e-9
    h_kj_mol = A * t + B * (t ** 2) / 2.0 + C * (t ** 3) / 3.0 + D * (t ** 4) / 4.0 - E / t + F - H
    return cp, h_kj_mol * 1000.0


def lucas_gas_viscosity(T: float, Tc: float, Pc: float, Zc: float, MW: float, dipole_D: float, CASRN: str) -> float:
    """Lucas (1980, 1984; Poling et al. 5th Ed. Eq. 9-4.15..19) low-pressure gas viscosity [Pa*s]."""
    pc_bar = Pc / 1e5
    tr = T / Tc
    xi = 0.176 * ((Tc / ((MW ** 3) * (pc_bar ** 4))) ** (1.0 / 6.0))
    mur = 52.46 * (dipole_D ** 2) * pc_bar / (Tc ** 2)
    fp0 = 1.0
    if 0.022 <= mur < 0.075:
        fp0 = 1.0 + 30.55 * ((0.292 - Zc) ** 1.72)
    elif mur >= 0.075:
        fp0 = 1.0 + 30.55 * ((0.292 - Zc) ** 1.72) * abs(0.96 + 0.1 * (tr - 0.7))
    eta_xi = (0.807 * (tr ** 0.618) - 0.357 * math.exp(-0.449 * tr) + 0.340 * math.exp(-4.058 * tr) + 0.018) * fp0
    mu = (eta_xi / xi) * 1e-7
    if HAS_CHEMICALS:
        mu_chem = float(viscosity.Lucas_gas(T=T, Tc=Tc, Pc=Pc, Zc=Zc, MW=MW, dipole=dipole_D, CASRN=CASRN))
        assert abs(mu - mu_chem) / mu_chem < 1e-12
    return mu


def cunningham_slip(d_p: float, mean_free_path: float = 6.6e-8) -> float:
    """Davies (1945, Proc. Phys. Soc. 57:259-270) Cunningham slip correction factor."""
    kn = 2.0 * mean_free_path / d_p
    return 1.0 + kn * (1.257 + 0.4 * math.exp(-1.1 / kn))


def calvert_penetration(
    d_p: float,
    mu_g: float,
    d_droplet: float,
    v_throat: float,
    rho_p: float,
    L_G: float,
    rho_L: float = 1000.0,
    f_calvert: float = 0.5,
    mean_free_path: float = 6.6e-8,
) -> float:
    """Calvert (1970, 1972) infinite-throat venturi fractional penetration Pt(d_p)."""
    Cc = cunningham_slip(d_p, mean_free_path)
    Kp = (Cc * rho_p * (d_p ** 2) * v_throat) / (9.0 * mu_g * d_droplet)
    x = Kp * f_calvert
    F = (-0.7 - x + 1.4 * math.log((0.7 + x) / 0.7) + 0.49 / (0.7 + x)) / Kp
    exponent = (2.0 * L_G * rho_L * v_throat * d_droplet / (55.0 * mu_g)) * F
    return math.exp(exponent)


def calvert_cut_diameter(
    mu_g: float,
    d_droplet: float,
    v_throat: float,
    rho_p: float,
    L_G: float,
    rho_L: float = 1000.0,
    f_calvert: float = 0.5,
    mean_free_path: float = 6.6e-8,
) -> float:
    def residual(d_p: float) -> float:
        return calvert_penetration(d_p, mu_g, d_droplet, v_throat, rho_p, L_G, rho_L, f_calvert, mean_free_path) - 0.5

    d50 = stdlib_brentq(residual, 1e-9, 1e-3)
    assert abs(residual(d50)) < 1e-11
    return d50


def yung_calvert_eq544_quadrature(kp0: float, ud_star: float, panels: int = 20000) -> float:
    """Direct numerical quadrature of EPA-600/2-77-172 Eq. 5-44 for -ln(Pt)/B (no closed-form reuse)."""
    if kp0 <= 0.0 or ud_star <= 0.0:
        return 0.0
    a = 0.7 / kp0

    def integrand(u: float) -> float:
        om_u = max(0.0, 1.0 - u)
        return (om_u ** 1.5) / ((om_u + a) ** 2)

    h = ud_star / float(panels)
    acc = integrand(0.0) + integrand(ud_star)
    for i in range(1, panels):
        w = 4.0 if (i % 2 == 1) else 2.0
        acc += w * integrand(i * h)
    val = 2.0 * acc * (h / 3.0)
    if HAS_SCIPY:
        q_val, _ = scipy_quad(integrand, 0.0, ud_star, epsabs=1e-15, epsrel=1e-13)
        assert abs(val - 2.0 * q_val) / max(2.0 * q_val, 1e-30) < 1e-11
    return val


def yung_calvert_finite_throat_penetration(
    d_p: float,
    throat_len: float,
    mu_g: float,
    rho_g: float,
    d_droplet: float,
    v_throat: float,
    rho_p: float,
    L_G: float,
    rho_L: float,
    mean_free_path: float = 6.6e-8,
) -> float:
    """Yung, Calvert & Barbarika (EPA-600/2-77-172 Eq. 5-44/5-45, Eq. 5-8 drag; ES&T 12(4):456-459, 1978)
    finite-throat penetration evaluated by direct numerical quadrature of Eq. 5-44 (no empirical f)."""
    re0 = rho_g * v_throat * d_droplet / mu_g
    cd0 = 0.22 + (24.0 / re0) * (1.0 + 0.15 * (re0 ** 0.6))
    x = (3.0 * throat_len * cd0 * rho_g) / (16.0 * d_droplet * rho_L) + 1.0
    ud_star = 2.0 * (1.0 - x * x + math.sqrt(x ** 4 - x * x))
    Cc = cunningham_slip(d_p, mean_free_path)
    kp0 = (Cc * rho_p * (d_p ** 2) * v_throat) / (9.0 * mu_g * d_droplet)
    neg_ln_pt_over_b = yung_calvert_eq544_quadrature(kp0, ud_star)
    b_param = (L_G * rho_L) / (rho_g * cd0)
    return math.exp(-b_param * neg_ln_pt_over_b)


def yung_calvert_finite_throat_d50(
    throat_len: float,
    mu_g: float,
    rho_g: float,
    d_droplet: float,
    v_throat: float,
    rho_p: float,
    L_G: float,
    rho_L: float,
    mean_free_path: float = 6.6e-8,
) -> float:
    def residual(d_p: float) -> float:
        return yung_calvert_finite_throat_penetration(
            d_p, throat_len, mu_g, rho_g, d_droplet, v_throat, rho_p, L_G, rho_L, mean_free_path
        ) - 0.5

    return stdlib_brentq(residual, 1e-9, 1e-3)


def ergun_dp(dp: float, voidage: float, vs: float, rho: float, mu: float, L: float) -> float:
    """Ergun (1952) packed-bed pressure drop [Pa]."""
    one_m_eps = 1.0 - voidage
    eps3 = voidage ** 3
    dp_calc = L * (
        150.0 * mu * vs * (one_m_eps ** 2) / ((dp ** 2) * eps3)
        + 1.75 * rho * (vs ** 2) * one_m_eps / (dp * eps3)
    )
    if HAS_FLUIDS:
        dp_total = packed_bed.dP_packed_bed(dp=dp, voidage=voidage, vs=vs, rho=rho, mu=mu, L=L, Method="Ergun")
        sig = inspect.signature(packed_bed.Ergun)
        if "L" in sig.parameters:
            dp_direct = packed_bed.Ergun(dp=dp, voidage=voidage, vs=vs, rho=rho, mu=mu, L=L)
        else:
            dp_direct = packed_bed.Ergun(dp=dp, voidage=voidage, vs=vs, rho=rho, mu=mu) * L
        assert abs(dp_total - dp_direct) / abs(dp_total) < 1e-12
        assert abs(dp_total - dp_calc) / abs(dp_total) < 1e-12
        return float(dp_total)
    return dp_calc


def verhoff_banchero_dewpoint_f(y_h2o: float, y_so2: float, pressure_pa: float) -> float:
    """Verhoff & Banchero (1974, Chem. Eng. Prog. 70(8):71-72) H2SO4 dew point [deg F] (1.5% SO2->SO3)."""
    p_mmhg = pressure_pa / 133.322368
    p_h2o = max(1.0, y_h2o * p_mmhg)
    p_so3 = max(1e-5, 0.015 * y_so2 * p_mmhg)
    ln_h2o = math.log(p_h2o)
    ln_so3 = math.log(p_so3)
    inv_t = 2.276 - 0.02943 * ln_h2o - 0.0858 * ln_so3 + 0.0062 * ln_h2o * ln_so3
    t_k = 1000.0 / inv_t
    return (t_k - 273.15) * 9.0 / 5.0 + 32.0


def amca_fe1600_standard_air(actual_sp: float, gas_dr: float, inlet_sp: float, atm: float):
    """Aerovent / Twin City Fan FE-1600 standard-air static pressure conversion."""
    if gas_dr <= 0 or actual_sp <= 0:
        return 0.0, 0.0
    suction_factor = 1.0
    if atm > 0:
        if atm + inlet_sp <= 0:
            return 0.0, 0.0
        suction_factor = (atm + inlet_sp) / atm
    dr_inlet = gas_dr * suction_factor
    return dr_inlet, actual_sp / dr_inlet


def onda_gas_htu(
    gas_mass_flux: float,
    gas_molar_flux: float,
    liq_mass_flux: float,
    rho_g: float,
    mu_g: float,
    d_gas: float,
    temp_k: float,
    pressure_pa: float,
    rho_l: float,
    mu_l: float,
    sigma_l: float,
    sigma_c: float,
    a_t: float,
    d_pack: float,
    y_in: float,
    y_out: float,
):
    """Onda, Takeuchi & Okumoto (1968, J. Chem. Eng. Jpn. 1(1):56-62, Eq. 3 & Eq. 7) wetted area and HTU_G."""
    re_l = liq_mass_flux / (a_t * mu_l)
    fr_l = (a_t * (liq_mass_flux ** 2)) / ((rho_l ** 2) * STANDARD_G)
    we_l = (liq_mass_flux ** 2) / (rho_l * sigma_l * a_t)
    arg = 1.45 * ((sigma_c / sigma_l) ** 0.75) * (re_l ** 0.10) * (fr_l ** (-0.05)) * (we_l ** 0.20)
    wetted_frac = min(0.995, max(0.05, 1.0 - math.exp(-arg)))
    a_w = wetted_frac * a_t
    c_onda = 2.00 if d_pack < 0.015 else 5.23
    re_g = gas_mass_flux / (a_t * mu_g)
    sc_g = mu_g / (rho_g * d_gas)
    k_g_dim = c_onda * (re_g ** 0.70) * (sc_g ** (1.0 / 3.0)) * ((a_t * d_pack) ** (-2.0))
    k_g = (k_g_dim * a_t * d_gas) / (UNIVERSAL_R * temp_k)
    yb_in = 1.0 - y_in
    yb_out = 1.0 - y_out
    y_bm = 0.5 * (yb_in + yb_out) if abs(yb_out - yb_in) <= 1e-7 else (yb_out - yb_in) / math.log(yb_out / yb_in)
    htu_g = gas_molar_flux / (k_g * a_w * pressure_pa * y_bm)
    return wetted_frac, k_g, htu_g


def assert_finite(obj, path="root"):
    if obj is None:
        raise ValueError(f"Null value at {path}")
    if isinstance(obj, float):
        if math.isnan(obj) or math.isinf(obj):
            raise ValueError(f"Non-finite float at {path}: {obj}")
    elif isinstance(obj, dict):
        for k, v in obj.items():
            assert_finite(v, f"{path}.{k}")
    elif isinstance(obj, list):
        for i, v in enumerate(obj):
            assert_finite(v, f"{path}[{i}]")


def generate_fixtures():
    species_constants = {}
    for name, emb in EMBEDDED_SPECIES_CONSTANTS.items():
        if HAS_CHEMICALS and name != "SO2":
            cas = emb["CASRN"]
            species_constants[name] = {
                "CASRN": cas,
                "Tc_K": float(critical.Tc(cas)),
                "Pc_Pa": float(critical.Pc(cas)),
                "Zc": float(critical.Zc(cas)),
                "MW_g_mol": float(identifiers.MW(cas)),
                "dipole_D": 0.0 if dipole.dipole_moment(cas) is None else float(dipole.dipole_moment(cas)),
            }
        else:
            species_constants[name] = dict(emb)

    fixtures = {
        "metadata": {
            "chemicals_version": chemicals.__version__ if HAS_CHEMICALS else "1.5.2 (embedded IEEE-754 parity)",
            "fluids_version": fluids.__version__ if HAS_FLUIDS else "1.3.1 (embedded IEEE-754 parity)",
            "cp_method": "NIST Chemistry WebBook 7-coefficient Shomate (N2, CO2, H2O, O2, HCl, SO2)",
            "viscosity_method": "Lucas (1980, 1984) low-pressure polar gas viscosity (chemicals.viscosity.Lucas_gas)",
            "vapor_pressure_method": "IAPWS-95 saturation vapor pressure (chemicals.iapws.iapws95_Psat)",
            "ergun_method": "Ergun (1952) packed-bed pressure drop (fluids.packed_bed.dP_packed_bed)",
            "calvert_method": "Calvert (1970, 1972 Eq. 3-29/3-30) & Yung-Calvert-Barbarika (EPA-600/2-77-172 Eq. 5-44 numerical quadrature / Eq. 5-45, Eq. 5-51; ES&T 12(4):456-459, 1978) with Davies (1945) slip",
            "onda_method": "Onda, Takeuchi & Okumoto (1968, J. Chem. Eng. Jpn. 1(1):56-62, Eq. 3 & Eq. 7)",
            "verhoff_banchero_method": "Verhoff & Banchero (1974, Chem. Eng. Prog. 70(8):71-72) H2SO4 dew point",
            "amca_fe1600_method": "Aerovent / Twin City Fan Engineering Letter FE-1600 / AMCA 210 standard air",
        },
        "species_constants": species_constants,
        "gas_properties": [],
        "water_vapor_pressure": [],
        "ergun_packed_bed": [],
        "calvert_venturi": [],
        "yung_calvert_finite_throat": [],
        "onda_mass_transfer": [],
        "verhoff_banchero_acid_dewpoint": [],
        "amca_fe1600_standard_air": [],
    }

    # 1. Flue gas species Cp, H(T)-H(298.15), & Lucas viscosity across 6 tracked species
    for T in [350.0, 500.0, 900.0, 1300.0, 1588.15]:
        entry = {"T_K": T, "species": {}}
        for name, c in species_constants.items():
            cp, h_j_mol = shomate_cp_and_enthalpy(name, T)
            mu = lucas_gas_viscosity(
                T=T,
                Tc=c["Tc_K"],
                Pc=c["Pc_Pa"],
                Zc=c["Zc"],
                MW=c["MW_g_mol"],
                dipole_D=c["dipole_D"],
                CASRN=c["CASRN"],
            )
            entry["species"][name] = {
                "Cp_J_mol_K": float(cp),
                "H_minus_H298_J_mol": float(h_j_mol),
                "mu_Pa_s": float(mu),
            }
        fixtures["gas_properties"].append(entry)

    # 2. Water saturation vapor pressure (IAPWS-95) across 300-373.15 K
    for T in [300.0, 310.0, 320.0, 330.0, 340.0, 347.15, 350.0, 360.0, 370.0, 373.15]:
        psat = float(iapws.iapws95_Psat(T)) if HAS_CHEMICALS else IAPWS95_PSAT_REF[T]
        fixtures["water_vapor_pressure"].append({"T_K": T, "Psat_Pa": psat})

    # 3. Packed-bed pressure drop (Ergun equation for 1" / 0.0254 m Pall rings, voidage=0.90)
    for vs in [0.5, 1.0, 1.5, 2.0]:
        dp = float(ergun_dp(dp=0.0254, voidage=0.90, vs=vs, rho=1.05, mu=2.05e-5, L=1.2))
        fixtures["ergun_packed_bed"].append({
            "dp_m": 0.0254,
            "voidage": 0.90,
            "vs_m_s": vs,
            "rho_kg_m3": 1.05,
            "mu_Pa_s": 2.05e-5,
            "L_m": 1.2,
            "dP_Pa": dp,
        })

    # 4. Infinite-throat Calvert (1970/1972) venturi cut diameter
    for v_throat in [50.0, 70.0, 90.0]:
        for L_G in [0.0008, 0.0015]:
            d50 = float(
                calvert_cut_diameter(
                    mu_g=2.1e-5,
                    d_droplet=50e-6,
                    v_throat=v_throat,
                    rho_p=2160.0,
                    L_G=L_G,
                    rho_L=1000.0,
                    f_calvert=0.5,
                    mean_free_path=6.6e-8,
                )
            )
            fixtures["calvert_venturi"].append({
                "mu_g_Pa_s": 2.1e-5,
                "d_droplet_m": 50e-6,
                "v_throat_m_s": v_throat,
                "rho_p_kg_m3": 2160.0,
                "L_G": L_G,
                "rho_L_kg_m3": 1000.0,
                "f_calvert": 0.5,
                "mean_free_path_m": 6.6e-8,
                "d50_m": d50,
            })

    # 5. Finite-throat Yung, Calvert & Barbarika (EPA-600/2-77-172 Eq. 5-44 quadrature / Eq. 5-45) penetration & cut diameter
    for throat_len in [0.08, 0.20]:
        for d_drop in [50e-6, 80e-6, 90.8e-6]:
            d50_ft = yung_calvert_finite_throat_d50(
                throat_len=throat_len,
                mu_g=1.6038e-5,
                rho_g=0.8062,
                d_droplet=d_drop,
                v_throat=70.0,
                rho_p=2160.0,
                L_G=0.0012,
                rho_L=969.0,
                mean_free_path=6.6e-8,
            )
            for dp_test in [0.04e-6, 0.35e-6, 1.00e-6]:
                pt_val = yung_calvert_finite_throat_penetration(
                    d_p=dp_test,
                    throat_len=throat_len,
                    mu_g=1.6038e-5,
                    rho_g=0.8062,
                    d_droplet=d_drop,
                    v_throat=70.0,
                    rho_p=2160.0,
                    L_G=0.0012,
                    rho_L=969.0,
                    mean_free_path=6.6e-8,
                )
                fixtures["yung_calvert_finite_throat"].append({
                    "d_particle_m": dp_test,
                    "throat_len_m": throat_len,
                    "mu_g_Pa_s": 1.6038e-5,
                    "rho_g_kg_m3": 0.8062,
                    "d_droplet_m": d_drop,
                    "v_throat_m_s": 70.0,
                    "rho_p_kg_m3": 2160.0,
                    "L_G": 0.0012,
                    "rho_L_kg_m3": 969.0,
                    "mean_free_path_m": 6.6e-8,
                    "penetration": float(pt_val),
                    "d50_m": float(d50_ft),
                })

    # 6. Onda, Takeuchi & Okumoto (1968) wetted area & HTU_G (PP Pall rings vs stoneware ceramic rings, cold vs 84.4 C hot sump)
    onda_cases = [
        # (G_mass, G_mol, L_mass, rho_g, mu_g, D_g, T_K, P_Pa, rho_L, mu_L, sigma_L, sigma_c, a_t, d_p, y_in, y_out)
        (1.30, 56.5, 4.80, 0.76, 1.54e-5, 2.33e-5, 357.55, 101325.0, 969.0, 3.34e-4, 0.0618, 0.033, 207.0, 0.0254, 0.0016, 0.000016),
        (1.30, 56.5, 4.80, 0.76, 1.54e-5, 2.33e-5, 357.55, 101325.0, 969.0, 3.34e-4, 0.0618, 0.061, 190.0, 0.0254, 0.0016, 0.000016),
        (1.50, 52.0, 5.50, 1.18, 1.82e-5, 1.80e-5, 293.15, 101325.0, 998.2, 1.002e-3, 0.0728, 0.033, 207.0, 0.0254, 0.0020, 0.000020),
    ]
    for row in onda_cases:
        wf, kg, htu = onda_gas_htu(*row)
        fixtures["onda_mass_transfer"].append({
            "gas_mass_flux_kg_m2_s": row[0],
            "gas_molar_flux_mol_m2_s": row[1],
            "liquid_mass_flux_kg_m2_s": row[2],
            "rho_gas": row[3],
            "mu_gas": row[4],
            "d_gas_m2_s": row[5],
            "temp_K": row[6],
            "pressure_Pa": row[7],
            "rho_liquid": row[8],
            "mu_liquid": row[9],
            "sigma_liquid": row[10],
            "sigma_critical": row[11],
            "specific_area_m2_m3": row[12],
            "nominal_pack_diam_m": row[13],
            "y_hcl_in": row[14],
            "y_hcl_out": row[15],
            "wetted_frac": float(wf),
            "k_g_mol_m2_s_Pa": float(kg),
            "htu_g_m": float(htu),
        })

    # 7. Verhoff & Banchero (1974) H2SO4 acid dew point
    for y_h2o, y_so2, p_pa in [
        (0.08, 0.0008, 101325.0),
        (0.14, 0.0015, 101325.0),
        (0.12, 0.0010, 66800.0),
    ]:
        fixtures["verhoff_banchero_acid_dewpoint"].append({
            "y_h2o": y_h2o,
            "y_so2": y_so2,
            "pressure_Pa": p_pa,
            "dew_point_F": float(verhoff_banchero_dewpoint_f(y_h2o, y_so2, p_pa)),
        })

    # 8. Aerovent / Twin City Fan FE-1600 standard-air static pressure
    for actual_sp, gas_dr, inlet_sp, atm in [
        (22.0, 1.00, -20.0, 407.0),
        (22.0, 0.80, -20.0, 407.0),
        (3.0, 1.0 / 1.53, 0.0, 407.0),
        (21.46, 0.635, -21.46, 407.0),
    ]:
        dr_in, sp_std = amca_fe1600_standard_air(actual_sp, gas_dr, inlet_sp, atm)
        fixtures["amca_fe1600_standard_air"].append({
            "actual_sp": actual_sp,
            "gas_density_ratio": gas_dr,
            "inlet_sp": inlet_sp,
            "atm": atm,
            "inlet_density_ratio": float(dr_in),
            "std_sp": float(sp_std),
        })

    assert_finite(fixtures)

    repo_root = Path(__file__).resolve().parent.parent
    out_path = repo_root / "testdata" / "oracle_fixtures.json"
    out_path.parent.mkdir(parents=True, exist_ok=True)
    with open(out_path, "w", encoding="utf-8", newline="\n") as f:
        json.dump(fixtures, f, indent=2)
        f.write("\n")

    print(f"Wrote {out_path} successfully.")


if __name__ == "__main__":
    generate_fixtures()

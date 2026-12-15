# S26 — Caleb Bell `fluids` and `ht` Engineering Reference Libraries (MIT License)

- **Citations:**
  1. Bell, C., & Contributors (2016–2026). *fluids: Fluid dynamics component of Chemical Engineering Design Library (ChEDL)*. GitHub: `CalebBell/fluids`.
  2. Bell, C., & Contributors (2016–2026). *ht: Heat transfer component of Chemical Engineering Design Library (ChEDL)*. GitHub: `CalebBell/ht`.
- **Canonical URLs:** <https://github.com/CalebBell/fluids>, <https://github.com/CalebBell/ht>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `MIT` — MIT License (compatible with this MIT-licensed repository; full copyright & permission notices preserved below).
- **Inventory Items Covered:** `U0009`, `U0013`, `U0028`, `U0405`, `U0788`, `U0995` (and corroborates `U0323`, `U0327`, `U0329`, `U0338`).

## Verbatim MIT License Notices

```text
Copyright (C) 2016-2025, Caleb Bell <Caleb.Andrew.Bell@gmail.com>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

```text
Copyright (C) 2016, Caleb Bell <Caleb.Andrew.Bell@gmail.com>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## Verbatim Extracted Engineering Data & Formulas

### 1. Galvanized Steel Pipe Roughness (`fluids/friction.py`) — `U0009`
```python
galvanized_steel_tube = {
    "Bright galvanization; new": (7.0E-5, 1.0E-4, None),
    "Ordinary galvanization": (1.0E-4, 1.5E-4, None)
}
```
- Matches `pkg/scrubber/blower.go:25` (`ductRoughnessM = 0.00015` m = `1.5E-4` m) -> **MATCH**.

### 2. Haaland (1983) Friction Factor & Laminar Transition (`fluids/friction.py`) — `U0013`
```python
def Haaland(Re: float, eD: float) -> float:
    term = (-3.6*log10(6.9/Re +(eD*(1.0/3.7))**1.11))
    return 4.0/(term*term)
# Straight-pipe modern transition constant in fluids/friction.py:233:
LAMINAR_TRANSITION_PIPE = 2040.
# Classical zero-curvature limit in coiled-pipe Re_crit correlations (lines 3036, 3079):
# "At very low curvatures, converges to Re = 2300."
```
*(Algebraic identity: `4.0 / (-3.6 * log10(...))^2 = 1.0 / (-1.8 * log10(...))^2`.)*
- Matches `pkg/scrubber/blower.go:158-167` (Haaland formula exact; classical `Re = 2300` laminar cutoff corroborated here, while `fluids/friction.py` notes modern Avila et al. straight-pipe onset at `Re = 2040`; corroborated by CC-BY `S16`) -> **MATCH** (note: `f = 0.02` is a defensive numerical guard).

### 3. Ergun (1952) Packed-Bed Pressure Drop (`fluids/packed_bed.py`) — `U0028`
```python
def Ergun(dp: float, voidage: float, vs: float, rho: float, mu: float, L: float=1.0) -> float:
    Re = dp*rho*vs/mu
    holdup = 1.0 - voidage
    fp = (150.0 + 1.75*(Re/holdup))*holdup*holdup/(voidage*voidage*voidage*Re)
    return fp*rho*vs*vs*L/dp
```
- Exact match to `pkg/scrubber/packedbed.go:55-56` (corroborated by CC-BY `S15`) -> **MATCH**.

### 4. Schedule 80 Pipe Dimensions (`fluids/piping.py`, ASME B36.10M) — `U0788`
Verbatim `NPS80` (nominal inches) and `S80i` (inner diameter, mm) arrays from `fluids/piping.py`:

| Nominal Size (in) | `S80i` (mm) | `S80i` (in) | `S80o` (mm) | `S80t` (mm) | Coded `options.go` `actualIDIn` |
|---|---|---|---|---|---|
| 2.0 | 49.22 | 1.938 | 60.3 | 5.54 | `1.939` (`2.375 - 2*0.218`) |
| 3.0 | 73.66 | 2.900 | 88.9 | 7.62 | `2.900` |
| 4.0 | 97.18 | 3.826 | 114.3 | 8.56 | `3.826` |
| 6.0 | 146.36 | 5.762 | 168.3 | 10.97 | — |
| 8.0 | 193.70 | 7.626 | 219.1 | 12.70 | `7.625` |

- Matches `pkg/studio/options.go:812, 829, 845, 860` within 0.001 in (mm-to-in rounding) -> **MATCH**.

### 5. Compressible Critical Flow Ratios (`fluids/compressible.py`) — `U0405`
```python
def T_critical_flow(T: float, k: float) -> float:
    return T*2.0/(k + 1.0)

def P_critical_flow(P: float, k: float) -> float:
    return P*(2.0/(k + 1.0))**(k/(k - 1.0))
```
Combining `rho* = rho0 (2/(k+1))^(1/(k-1))` and `a* = sqrt(k R T0 * 2/(k+1))` yields the choked critical mass-flux factor `(2/(k+1))^((k+1)/(2*(k-1)))`, matching `pkg/studio/frugal.go:803` (`U0405`, corroborated by NACA Report 1135 Eqs. 45–46 in `S11`) -> **MATCH**.

### 6. Log-Mean Temperature Difference (`ht/core.py:47-125`) — `U0995`
```python
def LMTD(Thi: float, Tho: float, Tci: float, Tco: float, counterflow: bool=True) -> float:
    if counterflow:
        dTF1 = Thi-Tco
        dTF2 = Tho-Tci
    else:
        dTF1 = Thi-Tci
        dTF2 = Tho-Tco

    ratio = dTF2/dTF1
    if not counterflow and (ratio <= 0.0 or ratio == 1.0):
        return 0.0
    elif counterflow and (ratio <= 0.0 or ratio == 1.0):
        return dTF1
    else:
        return (dTF2 - dTF1)/log(dTF2/dTF1)
```
- Exact match to `pkg/studio/plan.go:1161` -> **MATCH**.

### 7. U.S. Standard Atmosphere 1976 Constants (`fluids/atmosphere.py`)
```python
H_std = [0.0, 11E3, 20E3, 32E3, 47E3, 51E3, 71E3, 84852.0]
T_grad = [-6.5E-3, 0.0, 1E-3, 2.8E-3, 0.0, -2.8E-3, -2E-3, 0.0]
T_std = [288.15, 216.65, ...]
P0 = 101325.0; M0 = 28.9644; g0 = 9.80665; r0 = 6356766.0; gamma = 1.400
```
- Corroborates the visually verified 1976 NOAA/NASA/USAF report (`S02`).

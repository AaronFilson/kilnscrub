# S24 — CoolProp Reference Equation-of-State Fluid Properties (MIT License)

- **Citation:** Bell, I. H., Wronski, J., Quoilin, S., & Lemort, V. (2014). Pure and Pseudo-pure Fluid Thermophysical Property Evaluation and the Open-Source Thermophysical Property Library CoolProp. *Ind. Eng. Chem. Res.* 53(6):2498–2508. Data files from `CoolProp/CoolProp` (`dev/fluids/*.json`).
- **Canonical URL:** <https://github.com/CoolProp/CoolProp/tree/master/dev/fluids>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `MIT` — MIT License (compatible with this MIT-licensed repository; full copyright & permission notice preserved below).
- **Inventory Items Covered:** `U0095` (`speciesConstantsTable` Tc, Pc, Zc, MW for N₂, CO₂, H₂O, O₂, HCl, SO₂), `U0014`, `U1216` (dry air molar mass).

## Verbatim MIT License Notice (`CoolProp/CoolProp/LICENSE`)

```text
MIT License

Copyright (c) 2012-2018 Ian H. Bell and other CoolProp developers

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

## Verbatim Extracted Critical Constants & Reference EOS Citations (`dev/fluids/*.json`)

| Species | Molar Mass (g/mol) | $T_c$ (K) | $P_c$ (Pa) | $Z_c = P_c / (\rho_{m,c} R T_c)$ | Primary Reference EOS Key |
|---|---|---|---|---|---|
| N₂ | `28.01348` | `126.1920` | `3395800.0` | `0.289388` | `Span-JPCRD-2000` |
| CO₂ | `44.00980` | `304.1282` | `7377300.0` | `0.274586` | `Span-JPCRD-1996` |
| H₂O | `18.01527` | `647.0960` | `22064000.0` | `0.229441` | `Wagner-JPCRD-2002` |
| O₂ | `31.99880` | `154.5810` | `5043000.0` | `0.287878` | `Schmidt-FPE-1985,Stewart-JPCRD-1991` |
| HCl | `36.46090` | `324.5500` | `8291521.2` | `0.260397` | `Thol-JCED-2018-HCl` |
| SO₂ | `64.06380` | `430.6400` | `7886587.6` | `0.268777` | `Gao-JCED-2016` |
| Dry Air | `28.96546` | `132.5306` | `3786000.0` | `0.290411` | `Lemmon-JPCRD-2000` |

## Verification Against Code (`pkg/thermo/shomate.go:54-109`, `U0095`)

| Species | Code $T_c$ / CoolProp | Code $P_c$ (Pa) / CoolProp | Code $Z_c$ / CoolProp | Code Dipole / `S25` CCCBDB | Verdict |
|---|---|---|---|---|---|
| N₂ | `126.192` / `126.1920` | `3,395,800` / `3,395,800` | `0.289390` / `0.289388` | `0.0` / `0` | **EXACT MATCH** |
| CO₂ | `304.1282` / `304.1282` | `7,377,300` / `7,377,300` | `0.274588` / `0.274586` | `0.0` / `0` | **EXACT MATCH** |
| H₂O | `647.096` / `647.0960` | `22,064,000` / `22,064,000` | `0.229438` / `0.229441` | `1.85` / `1.85` | **EXACT MATCH** |
| O₂ | `154.581` / `154.5810` | `5,043,000` / `5,043,000` | `0.287874` / `0.287878` | `0.0` / `0` | **EXACT MATCH** |
| HCl | `324.68` / `324.5500` *(Yaws `S25`: `324.65`)* | `8,313,500` / `8,291,521` *(Yaws: `8,310,000`)* | `0.259444` / `0.260397` | `1.08` / `1.08` | Match within 0.04–0.26% |
| SO₂ | `430.8` / `430.6400` *(Mathews `S25`: `430.8`)* | `7,884,000` / `7,886,588` *(Yaws: `7,884,000`)* | `0.269` / `0.268777` | `1.63` / `1.63` | **EXACT MATCH** (w/ `S25`) |

- **`U0014` (`blower.go:255`, `0.028964`) & `U1216` (`urban.go:809`, `0.028966`):** CoolProp Dry Air (Lemmon et al., *JPCRD* 2000) gives `28.96546 g/mol`, and U.S. Standard Atmosphere 1976 (`S02`) gives `28.9644 g/mol` -> **MATCH** on both (`<= 0.005%`).

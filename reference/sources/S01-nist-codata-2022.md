# S01 — NIST CODATA 2022 Recommended Values of the Fundamental Physical Constants

- **Citation:** Tiesinga, E., Mohr, P. J., Newell, D. B., & Taylor, B. N. (NIST / CODATA). *The 2022 CODATA Recommended Values of the Fundamental Physical Constants* (Web Version 9.0, NIST Physical Measurement Laboratory).
- **Canonical URLs:**
  - <https://physics.nist.gov/cuu/Constants/Table/allascii.txt>
  - <https://physics.nist.gov/cgi-bin/cuu/Value?r> (`?gn`, `?stdatm`, `?k`, `?na`)
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `US-PD` — U.S. Federal Government work in the public domain under 17 U.S.C. § 105 (NIST Physical Measurement Laboratory, general scientific publication / SI defined constants, not copyrighted SRD).
- **Inventory Items Covered:** `U0052`, `U0115`, `U0116`, `U0117`, `U1353` (sea-level part), `U1364` (101.325 kPa part).

## Verbatim Excerpt from `allascii.txt`

```text

             Fundamental Physical Constants --- Complete Listing
             2022 CODATA adjustment


  From:  http://physics.nist.gov/constants



  Quantity                                                       Value                 Uncertainty           Unit
-----------------------------------------------------------------------------------------------------------------------------

Avogadro constant                                           6.022 140 76 e23         (exact)                  mol^-1
Boltzmann constant                                          1.380 649 e-23           (exact)                  J K^-1
Boltzmann constant in eV/K                                  8.617 333 262... e-5     (exact)                  eV K^-1
Boltzmann constant in Hz/K                                  2.083 661 912... e10     (exact)                  Hz K^-1
Boltzmann constant in inverse meter per kelvin              69.503 480 04...         (exact)                  m^-1 K^-1
molar gas constant                                          8.314 462 618...         (exact)                  J mol^-1 K^-1
standard acceleration of gravity                            9.806 65                 (exact)                  m s^-2
standard atmosphere                                         101 325                  (exact)                  Pa
```

## Comparison to Code

| Inventory ID | Code Location | Code Value | Verbatim CODATA 2022 Value | Verdict |
|---|---|---|---|---|
| `U0052` | `pkg/scrubber/packedbed.go:1224` (`kBoltzmann`) | `1.380649e-23` J/K | `1.380 649 e-23` J K⁻¹ (exact) | **MATCH** |
| `U0115` | `pkg/model/units.go:61` (`StandardPressurePa`) | `101325.0` Pa | `101 325` Pa (exact) | **MATCH** |
| `U0116` | `pkg/model/units.go:63` (`StandardGravity`) | `9.80665` m/s² | `9.806 65` m s⁻² (exact) | **MATCH** |
| `U0117` | `pkg/model/units.go:65` (`UniversalGasConst`) | `8.314462618` J/(mol·K) | `8.314 462 618...` J mol⁻¹ K⁻¹ (exact) | **MATCH** |
| `U1364` | `cmd/kilnscrub/main.go:446` (`101.325 kPa`) | `101.325 kPa` | `101 325 Pa = 101.325 kPa` (exact) | **MATCH** |

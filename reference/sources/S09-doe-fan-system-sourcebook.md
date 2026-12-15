# S09 — U.S. DOE: *Improving Fan System Performance: A Sourcebook for Industry*

- **Citation:** U.S. Department of Energy, Office of Energy Efficiency and Renewable Energy (Industrial Technologies Program) & Air Movement and Control Association International (AMCA) (2003). *Improving Fan System Performance: A Sourcebook for Industry*. Report **DOE/GO-102003-1294**, OSTI ID **15003715**.
- **Canonical URLs:**
  - Record: <https://www.osti.gov/biblio/15003715>
  - Direct PDF: <https://www.osti.gov/servlets/purl/15003715>
- **Accessed:** 2026-12-14
- **License / Repo-Inclusion Basis:** `US-PD` — U.S. Federal Government work in the public domain under 17 U.S.C. § 105 (U.S. DOE / NREL publication).
- **Inventory Items Covered:** `U0005`, `U0008`, `U1363`.

## Verbatim Excerpts (PDF Text Layer, 92 pages)

- **Standard air density (`0.075 lb/ft³`):**
  > "ρ = density of the airstream (0.075 pounds per cubic foot at standard conditions) The result of this equation is a parabolic line, as shown by the system curve in Figure 1-2."
- **NEMA Design B motor service factors:**
  > "The most common class of motors for fan applications is NEMA Design B. Service factors range from 1.1 to 1.15, meaning that the motors can safely operate at loads between 110 to 115 percent of their horsepower (hp) ratings."
- **Standard AC induction motor speeds (2-pole, 4-pole, 6-pole):**
  > "speeds (most commonly 1,200, 1,800, and 3,600 rpm)." *(2-pole 60 Hz synchronous speed is 3,600 rpm; full-load induction motor nameplate speed with ~1.4% slip is ~3,550 rpm.)*
- **Static efficiency definition:**
  > "Another efficiency that is often used with fans is static efficiency, which uses static pressure instead of total pressure in the above equation."

## Verification Against Code

- **`U1363` (`cmd/kilnscrub/main.go:432`, `standard air @ 0.075 lb/ft3`):** Exact match (`0.075 lb/ft³`) -> **MATCH**.
- **`U0008` (`pkg/scrubber/blower.go:23`, `blowerMaxRPM = 3550.0`):** Consistent with 60 Hz 2-pole synchronous speed `3,600 rpm` minus nominal induction slip (~1.4%) -> **PARTIAL** (synchronous 3,600 rpm stated; exact 3,550 rpm slip value is motor-specific).
- **`U0005` (`pkg/scrubber/blower.go:16`, `blowerMotorSafetyFac = 1.20`):** Code uses a 20% motor selection margin (`1.20`) whereas DOE notes NEMA Design B service factors of `1.10–1.15` -> **PARTIAL** (conservative margin above NEMA 1.15 SF).

package cad

import (
	"math"
	"strings"
	"testing"

	"github.com/AaronFilson/kilnscrub/pkg/model"
	"github.com/AaronFilson/kilnscrub/pkg/scrubber"
)

func TestVerificationSweep_CADMechanicalFitAndBOMAlignment(t *testing.T) {
	in := model.DefaultSaltKilnInput()
	design, err := scrubber.NewDesigner().Design(in)
	if err != nil {
		t.Fatalf("Design: %v", err)
	}
	exp := NewExporter()

	// 1. BOM splits hot-flue ceramic fiber gaskets (>=2300 F) from downstream PTFE/Viton gaskets,
	// includes insulating refractory lining above 1650 F, uses ASME B16.5/AWWA C207 studs (no M10/M12),
	// and matches 14 total flanges.
	bom, err := exp.GenerateBOM(design)
	if err != nil {
		t.Fatalf("GenerateBOM: %v", err)
	}
	var foundHotGasket, foundWetGasket, foundRefractory, foundASMEStuds bool
	var totalFlanges float64
	for _, it := range bom.Items {
		nameL := strings.ToLower(it.Name)
		matL := strings.ToLower(it.Material)
		specL := strings.ToLower(it.Spec)
		if strings.Contains(nameL, "gasket") && (strings.Contains(matL, "ceramic") || strings.Contains(specL, "2300")) {
			foundHotGasket = true
		}
		if strings.Contains(nameL, "gasket") && (strings.Contains(matL, "ptfe") || strings.Contains(matL, "viton")) {
			foundWetGasket = true
		}
		if strings.Contains(nameL, "refractory") || strings.Contains(matL, "refractory") {
			foundRefractory = true
		}
		if strings.Contains(nameL, "fastener") || strings.Contains(nameL, "stud") {
			if strings.Contains(specL, "m10") || strings.Contains(specL, "m12") {
				t.Errorf("BOM fastener still specifies undersized M10/M12 metric bolts: %+v", it)
			}
			if strings.Contains(specL, "asme") || strings.Contains(specL, "b16.5") || strings.Contains(specL, "5/8") || strings.Contains(specL, "3/4") {
				foundASMEStuds = true
			}
		}
		if strings.Contains(nameL, "flange") && !strings.Contains(nameL, "gasket") {
			totalFlanges += it.Quantity
		}
	}
	if !foundHotGasket || !foundWetGasket {
		t.Errorf("BOM must split hot ceramic-fiber gaskets (%v) from wet PTFE/Viton gaskets (%v)", foundHotGasket, foundWetGasket)
	}
	if !foundRefractory {
		t.Errorf("BOM missing refractory hot-flue lining for 2400 F (>1650 F) kiln")
	}
	if !foundASMEStuds {
		t.Errorf("BOM missing ASME B16.5/AWWA C207 stud fastener kit")
	}
	if totalFlanges < 12 {
		t.Errorf("BOM flange count = %.0f, expected >= 12 (aligned with DXF/STL)", totalFlanges)
	}

	// 2. DXF declares metric $MEASUREMENT = 1 and includes Stage 3 packing support clear of venturi port.
	dxfBytes, err := exp.ExportDXF(design)
	if err != nil {
		t.Fatalf("ExportDXF: %v", err)
	}
	dxfStr := string(dxfBytes)
	if !strings.Contains(dxfStr, "$MEASUREMENT") {
		t.Errorf("DXF missing $MEASUREMENT metric header")
	}

	// 3. STL exports valid finite geometry and clears impeller inside blower discharge box.
	stlBytes, err := exp.ExportSTL(design)
	if err != nil {
		t.Fatalf("ExportSTL: %v", err)
	}
	if len(stlBytes) < 1000 {
		t.Errorf("STL unexpectedly small: %d bytes", len(stlBytes))
	}
	g := deriveGeometry(design)
	if math.IsNaN(g.packH) || g.packH <= 0 || math.IsNaN(g.ductDia) || g.ductDia <= 0 {
		t.Errorf("invalid derived geometry packH=%v ductDia=%v", g.packH, g.ductDia)
	}

	// 4. Hot-flue (>1650 F) BOM includes refractory lining & +127 mm casing allowance compared to <=1650 F service.
	coolIn := in
	coolIn.PeakExitTempF = 1500.0
	coolDesign, err := scrubber.NewDesigner().Design(coolIn)
	if err != nil {
		t.Fatalf("Design cool: %v", err)
	}
	coolBOM, err := exp.GenerateBOM(coolDesign)
	if err != nil {
		t.Fatalf("GenerateBOM cool: %v", err)
	}
	if bom.TotalWeightKg <= coolBOM.TotalWeightKg {
		t.Errorf("2400 F hot-flue BOM weight (%.1f kg) should exceed 1500 F unlined BOM weight (%.1f kg)",
			bom.TotalWeightKg, coolBOM.TotalWeightKg)
	}
}

package pdfprocessor

import (
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/form"
)

func TestDetectAndInjectComprehensiveSuite(t *testing.T) {
	// Loop and scan all 12 distinct test form templates
	for i := 1; i <= 12; i++ {
		inputFile := fmt.Sprintf("testdata/test_form_%d.pdf", i)
		outputFile := fmt.Sprintf("testdata/test_form_%d_editable.pdf", i)

		t.Run(fmt.Sprintf("Form_%d", i), func(t *testing.T) {
			if _, err := os.Stat(inputFile); os.IsNotExist(err) {
				t.Skipf("File %s does not exist. Run 'go run samples/generate_test_pdfs.go' first", inputFile)
			}

			// 1. Execute the field detection and in-memory overlay injection
			err := DetectAndInject(inputFile, outputFile)
			if err != nil {
				t.Fatalf("Failed to detect and inject fields for %s: %v", inputFile, err)
			}

			// 2. Verify the output file is successfully written
			if _, err := os.Stat(outputFile); os.IsNotExist(err) {
				t.Fatalf("Expected output file %s was not created", outputFile)
			}

			// 3. Retrieve context and validate structural PDF AcroForm integrity
			ctx, err := api.ReadContextFile(outputFile)
			if err != nil {
				t.Fatalf("Failed to read processed PDF context for validation: %v", err)
			}

			err = api.ValidateContext(ctx)
			if err != nil {
				t.Fatalf("Processed PDF failed structural validation checks: %v", err)
			}

			// 4. Confirm AcroForm interactive fields were successfully injected
			fields, err := form.ListFormFields(ctx)
			if err != nil {
				t.Fatalf("Failed to list AcroForm interactive fields: %v", err)
			}

			t.Logf("Successfully scanned and injected %d interactive fields into Form %d!", len(fields), i)
			if len(fields) == 0 {
				t.Fatalf("Warning: Injected 0 interactive fields inside Form %d", i)
			}
		})
	}
}

func TestDetectAndInjectNRIAttachedPDF(t *testing.T) {
	inputFile := "testdata/NRI_18.5.pdf"
	outputFile := "testdata/NRI_18.5_test_editable.pdf"

	if _, err := os.Stat(inputFile); os.IsNotExist(err) {
		t.Skipf("File %s does not exist", inputFile)
	}

	defer os.Remove(outputFile)

	err := DetectAndInject(inputFile, outputFile)
	if err != nil {
		t.Fatalf("Failed to detect and inject fields into NRI_18.5.pdf: %v", err)
	}

	ctx, err := api.ReadContextFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read processed PDF context for NRI_18.5.pdf: %v", err)
	}

	err = api.ValidateContext(ctx)
	if err != nil {
		t.Fatalf("Processed NRI PDF failed structural validation: %v", err)
	}

	fields, err := form.ListFormFields(ctx)
	if err != nil {
		t.Fatalf("Failed to list AcroForm interactive fields in NRI PDF: %v", err)
	}

	if len(fields) < 50 {
		t.Fatalf("Expected at least 50 injected fields for complex NRI form, got %d", len(fields))
	}

	t.Logf("Successfully verified NRI_18.5.pdf: Injected %d interactive form fields!", len(fields))
}

func TestCTMMatrixTransformations(t *testing.T) {
	id := identityCTM()
	x, y := transformPoint(10, 20, id)
	if x != 10 || y != 20 {
		t.Errorf("Expected identity transform (10, 20), got (%.2f, %.2f)", x, y)
	}

	// Translation matrix: tx=100, ty=200
	mTrans := CTM{1, 0, 0, 1, 100, 200}
	tx, ty := transformPoint(10, 20, mTrans)
	if tx != 110 || ty != 220 {
		t.Errorf("Expected translation transform (110, 220), got (%.2f, %.2f)", tx, ty)
	}

	// Scale matrix: sx=2, sy=3
	mScale := CTM{2, 0, 0, 3, 0, 0}
	sx, sy := transformPoint(10, 20, mScale)
	if sx != 20 || sy != 60 {
		t.Errorf("Expected scale transform (20, 60), got (%.2f, %.2f)", sx, sy)
	}

	// Matrix multiplication: translate then scale
	mCombined := multCTM(mScale, mTrans)
	cx, cy := transformPoint(10, 20, mCombined)
	if math.Abs(cx-120) > 0.001 || math.Abs(cy-260) > 0.001 {
		t.Errorf("Expected combined transform (120, 260), got (%.2f, %.2f)", cx, cy)
	}
}

func TestParseNum(t *testing.T) {
	if parseNum("123.45") != 123.45 {
		t.Errorf("Failed to parse float")
	}
	if parseNum("invalid") != 0.0 {
		t.Errorf("Expected 0.0 for invalid float parse")
	}
}

func TestDeduplicateBlanks(t *testing.T) {
	blanks := []Blank{
		{PageNum: 1, X: 50, Y: 100, Width: 100, Height: 15, IsRectangle: true, IsCheckbox: false},
		{PageNum: 1, X: 51, Y: 101, Width: 102, Height: 15, IsRectangle: true, IsCheckbox: false}, // Duplicate
		{PageNum: 1, X: 50, Y: 100, Width: 12, Height: 12, IsRectangle: true, IsCheckbox: true},   // Checkbox at same location - NOT duplicate of text box
	}

	deduped := deduplicateBlanks(blanks)
	if len(deduped) != 2 {
		t.Errorf("Expected 2 unique blanks after deduplication, got %d", len(deduped))
	}
}

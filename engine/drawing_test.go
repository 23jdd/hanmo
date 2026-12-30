package engine_test

import (
	"bytes"
	"image/color"
	"strings"
	"testing"

	"github.com/23jdd/Hanmo/engine"
	"github.com/23jdd/Hanmo/gg"
	"github.com/23jdd/Hanmo/paint"
	"github.com/23jdd/Hanmo/pdf"
	"github.com/23jdd/Hanmo/svg"
)

func TestDrawingAndChartExports(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.CompileString(`return Document {
		page={width=400,height=550,margin=10},font_family="Go",
		Canvas {height=100,
			Shape {width=50,height=50,fill="#FF0000",z_index=2},
			Shape {width=50,height=50,fill="#0000FF",z_index=1},
			Shape {left=60,width=50,height=50,type=ShapeType.STAR,scale=2,rotate=30,clip=true,fill="#008000"},
			Shape {left=120,width=50,height=50,type=ShapeType.ROUNDED_RECT,radius=8,
				fill={type="radial",from="#FFFFFF",to="#3267A0"},stroke="#111111",stroke_width=2,
				stroke_dash={4,2},line_cap="square",line_join="bevel"},
			Shape {left=180,width=50,height=50,type=ShapeType.RING,fill="#F59E0B"}
		},
		Chart {type=ChartType.BAR,title="Bar chart",height=130,labels={"A","B","C"},
			series={{name="Plan",values={-10,20,15}},{name="Actual",values={5,12,22}}}},
		Chart {type=ChartType.LINE,height=100,labels={"A","B"},values={-5,7}},
		Row {gap=5,Chart {type=ChartType.PIE,width=fr(1),height=140,labels={"A","B"},values={3,7}},
			Chart {type=ChartType.DONUT,width=fr(1),height=140,labels={"A","B"},values={5,5}}}
	}`, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Display.Pages) != 1 {
		t.Fatalf("expected one page, got %d", len(r.Display.Pages))
	}
	p := r.Display.Pages[0]
	foundClip, foundRadial, foundDash, foundText := false, false, false, false
	for _, cmd := range p.Commands {
		if cmd.Brush.Clip != nil {
			foundClip = true
		}
		if cmd.Brush.Gradient != nil && cmd.Brush.Gradient.Radius > 0 {
			foundRadial = true
		}
		if len(cmd.Brush.Dash) > 0 {
			foundDash = true
		}
		if cmd.Native != nil {
			for _, cluster := range cmd.Native.Clusters {
				if cluster.Text == "B" {
					foundText = true
				}
			}
		}
	}
	if !foundClip || !foundRadial || !foundDash || !foundText {
		t.Fatal("drawing features missing from display list")
	}
	img, err := gg.Render(p, 72)
	if err != nil {
		t.Fatal(err)
	}
	if c := color.NRGBAModel.Convert(img.At(25, 25)).(color.NRGBA); c.R < 240 || c.B > 10 {
		t.Fatalf("z_index not respected: %v", c)
	}
	// Clipping must not leak into following commands.
	if c := color.NRGBAModel.Convert(img.At(170, 35)).(color.NRGBA); c.R == 255 && c.G == 255 && c.B == 255 {
		t.Fatal("clip leaked to following shape")
	}
	var out bytes.Buffer
	if err = svg.Write(&out, p); err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{"<radialGradient", "stroke-dasharray=", "clip-path=", "stroke-linecap=\"square\""} {
		if !strings.Contains(out.String(), token) {
			t.Errorf("SVG missing %q", token)
		}
	}
	out.Reset()
	if err = pdf.WriteNative(&out, r.Display); err != nil {
		t.Fatal(err)
	}
	for _, token := range []string{"/ShadingType 3", "/ToUnicode", "/FontDescriptor"} {
		if !bytes.Contains(out.Bytes(), []byte(token)) {
			t.Errorf("PDF missing %q", token)
		}
	}
}

func TestDrawingValidation(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{
		`Shape {type="unsupported"}`,
		`Shape {type="arc",sweep_angle=361}`,
		`Shape {stroke_dash={1,0}}`,
		`Shape {fill={type="radial",from="invalid",to="blue"}}`,
		`Shape {type="polygon",points={{1,2},{3,4}}}`,
		`Shape {scale=0}`,
		`Chart {labels={"A","B"},values={1}}`,
		`Chart {type="pie",labels={"A","B"},values={1,-1}}`,
		`Chart {type="donut",labels={"A"},values={0}}`,
		`Chart {labels={"A"},values={1},series={{values={2}}}}`,
	} {
		if _, err = e.CompileString("return Document {"+source+"}", t.TempDir()); err == nil {
			t.Errorf("accepted invalid %s", source)
		}
	}
}

func TestRingHasOppositeWinding(t *testing.T) {
	// The public cubic arc helper produces an explicit reverse sweep.
	var p paint.Path
	paint.Arc(&p, paint.Rect{W: 40, H: 40}, 0, 360, true)
	p.Close()
	paint.Arc(&p, paint.Rect{X: 10, Y: 10, W: 20, H: 20}, 360, -360, true)
	p.Close()
	r := paint.NewRecorder(50, 50)
	r.DrawPath(p, paint.Brush{Fill: color.NRGBA{R: 255, A: 255}})
	img, err := gg.Render(r.Page, 72)
	if err != nil {
		t.Fatal(err)
	}
	if c := color.NRGBAModel.Convert(img.At(20, 20)).(color.NRGBA); c.G < 250 {
		t.Fatalf("ring center filled: %v", c)
	}
}

package fui

import (
	"bytes"
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
)

func chartTestData() ChartData {
	return ChartData{
		Labels: []string{"Q1", "Q2", "Q3", "Q4"},
		Series: []ChartSeries{
			{Name: "Revenue", Values: []float64{12, 18, 9, 24}},
			{Name: "Costs", Values: []float64{8, 10, 7, 14}},
		},
	}
}

// frameInk counts the pixels of img that differ from the one at its top
// left corner, to tell a drawn frame from an empty box.
func frameInk(img *image.RGBA) int {
	if img == nil {
		return 0
	}
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	ground := img.RGBAAt(0, 0)
	n := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if img.RGBAAt(x, y) != ground {
				n++
			}
		}
	}
	return n
}

func TestChartRendersEachKind(t *testing.T) {
	for _, tc := range []struct {
		name string
		kind ChartKind
		want string
	}{
		{"line", ChartLine, "Line chart: Revenue, Costs"},
		{"bar", ChartBar, "Bar chart: Revenue, Costs"},
		{"pie", ChartPie, "Pie chart: Revenue"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := chartTestData()
			if tc.kind == ChartPie {
				data.Series = data.Series[:1]
			}
			tt := ui.NewTester(func(c *ui.Context) {
				fc := New(c, Light())
				Chart(fc, tc.kind, data, ChartProps{ShowGrid: true, Legend: true})
			}, 340, 220)
			if tt.Image() == nil {
				t.Fatal("no frame")
			}
			if !tt.HasText(tc.want) {
				t.Fatalf("no %q among %v", tc.want, tt.Texts())
			}
			if ink := frameInk(tt.Image()); ink < 200 {
				t.Fatalf("the chart drew %d pixels", ink)
			}
			if img, ok := tt.AccessByRole(ui.RoleImage, tc.want); !ok || img.Name != tc.want {
				t.Errorf("no image named %q: %+v, found %v", tc.want, img, ok)
			}
		})
	}
}

func TestChartLegendIsDrawnOnlyWhenAsked(t *testing.T) {
	render := func(legend bool) *image.RGBA {
		tt := ui.NewTester(func(c *ui.Context) {
			fc := New(c, Light())
			Chart(fc, ChartLine, chartTestData(), ChartProps{Legend: legend})
		}, 340, 220)
		return tt.Image()
	}
	plain, legend := render(false), render(true)
	if frameInk(plain) == 0 || frameInk(legend) == 0 {
		t.Fatal("a chart drew nothing")
	}
	if bytes.Equal(plain.Pix, legend.Pix) {
		t.Fatal("the legend changed nothing: it is not hidden when the chart does not ask for it")
	}
}

func TestChartEmptyDataDrawsTheGrid(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		Chart(fc, ChartLine, ChartData{}, ChartProps{ShowGrid: true})
	}, 340, 220)
	if tt.Image() == nil {
		t.Fatal("no frame")
	}
	if ink := frameInk(tt.Image()); ink < 50 {
		t.Fatalf("empty data drew %d pixels, want the grid", ink)
	}
}

func TestChartDefaultSize(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		fc := New(c, Light())
		dir := ui.Column(fc.Context).Padding(20)
		dir.Children(func() {
			Chart(fc, ChartBar, chartTestData())
		})
	}, 480, 320)
	r, ok := tt.Find("Bar chart: Revenue, Costs")
	if !ok {
		t.Fatalf("no chart, texts %v", tt.Texts())
	}
	if r.W != 320 || r.H != 200 {
		t.Fatalf("chart is %v by %v, want 320 by 200", r.W, r.H)
	}
}

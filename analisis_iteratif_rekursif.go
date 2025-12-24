package main

import (
	"fmt"
	"time"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

// ================= FUNGSI ITERATIF =================
func jumlahIteratif(n int) int {
	total := 0
	for i := 1; i <= n; i++ {
		total += i
	}
	return total
}

// ================= FUNGSI REKURSIF =================
func jumlahRekursif(n int) int {
	if n == 0 {
		return 0
	}
	return n + jumlahRekursif(n-1)
}

// ================= UKUR WAKTU EKSEKUSI =================
func ukurWaktu(f func(int) int, n int, ulang int) int64 {
	start := time.Now()
	for i := 0; i < ulang; i++ {
		f(n)
	}
	return time.Since(start).Nanoseconds() / int64(ulang)
}

// ================= ESTIMASI MEMORI =================
func memoriIteratif() int {
	return 32
}

func memoriRekursif(n int) int {
	return n * 32
}

// ================= CUSTOM TICKS UNTUK NILAI n =================
type customTicks struct {
	values []float64
}

func (t customTicks) Ticks(min, max float64) []plot.Tick {
	ticks := []plot.Tick{}
	for _, v := range t.values {
		ticks = append(ticks, plot.Tick{
			Value: v,
			Label: fmt.Sprintf("%.0f", v),
		})
	}
	return ticks
}

func main() {

	nilaiN := []int{10, 100, 200, 300, 400, 500, 1000, 5000}
	pengulangan := 100000

	iterPoints := make(plotter.XYs, len(nilaiN))
	recurPoints := make(plotter.XYs, len(nilaiN))

	fmt.Println("PERBANDINGAN METODE ITERATIF DAN REKURSIF")
	fmt.Println("-----------------------------------------------------------------------")
	fmt.Printf("%-6s%-20s%-20s%-20s%-20s\n",
		"n",
		"Waktu Iteratif(ns)",
		"Waktu Rekursif(ns)",
		"Memori Iteratif(B)",
		"Memori Rekursif(B)",
	)

	for i, n := range nilaiN {
		wIter := ukurWaktu(jumlahIteratif, n, pengulangan)
		wRekur := ukurWaktu(jumlahRekursif, n, pengulangan)

		fmt.Printf("%-6d%-20d%-20d%-20d%-20d\n",
			n,
			wIter,
			wRekur,
			memoriIteratif(),
			memoriRekursif(n),
		)

		iterPoints[i].X = float64(n)
		iterPoints[i].Y = float64(wIter)

		recurPoints[i].X = float64(n)
		recurPoints[i].Y = float64(wRekur)
	}

	// ================= BUAT GRAFIK =================
	p := plot.New()
	p.Title.Text = "Perbandingan Waktu Eksekusi Iteratif vs Rekursif"
	p.X.Label.Text = "Nilai n"
	p.Y.Label.Text = "Rata-rata Waktu Eksekusi (ns)"

	// Log scale + custom tick supaya semua n muncul
	p.X.Scale = plot.LogScale{}
	p.X.Tick.Marker = customTicks{
		values: []float64{10, 100, 200, 300, 400, 500, 1000, 5000},
	}

	// Grid (kotak-kotak)
	grid := plotter.NewGrid()
	p.Add(grid)

	iterLine, _ := plotter.NewLine(iterPoints)
	recurLine, _ := plotter.NewLine(recurPoints)

	p.Add(iterLine, recurLine)
	p.Legend.Add("Iteratif", iterLine)
	p.Legend.Add("Rekursif", recurLine)

	p.Save(8*vg.Inch, 5*vg.Inch, "perbandingan_iteratif_rekursif.png")

	fmt.Println("\nGrafik berhasil dibuat: perbandingan_iteratif_rekursif.png")
}

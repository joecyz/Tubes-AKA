package main

import (
	"bytes"
	"encoding/base64"
	"encoding/csv"
	"fmt"
	"html/template"
	"math"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type Matriks [][]int

const batasUji = 64

var dataset Matriks

func matriksBaru(n int) Matriks {
	A := make(Matriks, n)
	for i := range A {
		A[i] = make([]int, n)
	}
	return A
}

func bacaDataset(path string) (Matriks, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, err
	}
	n := len(records)
	if n < batasUji {
		return nil, fmt.Errorf("dataset harus memiliki minimal %d simpul", batasUji)
	}
	A := matriksBaru(n)
	for i, row := range records {
		if len(row) != n {
			return nil, fmt.Errorf("dataset harus matriks persegi")
		}
		for j, field := range row {
			v, err := strconv.Atoi(field)
			if err != nil || (v != 0 && v != 1) {
				return nil, fmt.Errorf("nilai tidak valid di baris %d kolom %d", i+1, j+1)
			}
			A[i][j] = v
		}
	}
	return A, nil
}

func ambilSubgraf(A Matriks, n int) Matriks {
	B := matriksBaru(n)
	for i := 0; i < n; i++ {
		copy(B[i], A[i][:n])
	}
	return B
}

func samaMatriks(A, B Matriks, n int) bool {
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if A[i][j] != B[i][j] {
				return false
			}
		}
	}
	return true
}

func hitungTidakLangsung(A, C Matriks, n int) int {
	jumlah := 0
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if i != j && A[i][j] == 0 && C[i][j] > 0 {
				jumlah++
			}
		}
	}
	return jumlah
}

func tambahMatriks(A Matriks, B Matriks, n int) Matriks {
	C := matriksBaru(n)
	var i int
	var j int
	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			C[i][j] = A[i][j] + B[i][j]
		}
	}
	return C
}

func kurangMatriks(A Matriks, B Matriks, n int) Matriks {
	C := matriksBaru(n)
	var i int
	var j int
	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			C[i][j] = A[i][j] - B[i][j]
		}
	}
	return C
}

func perkalianIteratif(A Matriks, B Matriks, n int) Matriks {
	C := matriksBaru(n)
	var i int
	var j int
	var k int
	for i = 0; i < n; i++ {
		for j = 0; j < n; j++ {
			C[i][j] = 0
			for k = 0; k < n; k++ {
				C[i][j] = C[i][j] + (A[i][k] * B[k][j])
			}
		}
	}
	return C
}

func perkalianStrassen(A Matriks, B Matriks, n int) Matriks {
	C := matriksBaru(n)
	if n == 1 {
		C[0][0] = A[0][0] * B[0][0]
		return C
	}

	var h int
	var i int
	var j int

	h = n / 2
	A11 := matriksBaru(h)
	A12 := matriksBaru(h)
	A21 := matriksBaru(h)
	A22 := matriksBaru(h)
	B11 := matriksBaru(h)
	B12 := matriksBaru(h)
	B21 := matriksBaru(h)
	B22 := matriksBaru(h)

	for i = 0; i < h; i++ {
		for j = 0; j < h; j++ {
			A11[i][j] = A[i][j]
			A12[i][j] = A[i][j+h]
			A21[i][j] = A[i+h][j]
			A22[i][j] = A[i+h][j+h]

			B11[i][j] = B[i][j]
			B12[i][j] = B[i][j+h]
			B21[i][j] = B[i+h][j]
			B22[i][j] = B[i+h][j+h]
		}
	}

	var M1 Matriks
	var M2 Matriks
	var M3 Matriks
	var M4 Matriks
	var M5 Matriks
	var M6 Matriks
	var M7 Matriks

	M1 = perkalianStrassen(tambahMatriks(A11, A22, h), tambahMatriks(B11, B22, h), h)
	M2 = perkalianStrassen(tambahMatriks(A21, A22, h), B11, h)
	M3 = perkalianStrassen(A11, kurangMatriks(B12, B22, h), h)
	M4 = perkalianStrassen(A22, kurangMatriks(B21, B11, h), h)
	M5 = perkalianStrassen(tambahMatriks(A11, A12, h), B22, h)
	M6 = perkalianStrassen(kurangMatriks(A21, A11, h), tambahMatriks(B11, B12, h), h)
	M7 = perkalianStrassen(kurangMatriks(A12, A22, h), tambahMatriks(B21, B22, h), h)

	var C11 Matriks
	var C12 Matriks
	var C21 Matriks
	var C22 Matriks

	C11 = tambahMatriks(kurangMatriks(tambahMatriks(M1, M4, h), M5, h), M7, h)
	C12 = tambahMatriks(M3, M5, h)
	C21 = tambahMatriks(M2, M4, h)
	C22 = tambahMatriks(tambahMatriks(kurangMatriks(M1, M2, h), M3, h), M6, h)

	for i = 0; i < h; i++ {
		for j = 0; j < h; j++ {
			C[i][j] = C11[i][j]
			C[i][j+h] = C12[i][j]
			C[i+h][j] = C21[i][j]
			C[i+h][j+h] = C22[i][j]
		}
	}

	return C
}

type Algoritma func(Matriks, Matriks, int) Matriks

// Setiap sampel adalah satu batch agar timer tidak membaca 0 untuk matriks kecil.
const targetBatch = 20 * time.Millisecond
const maxBatch = 1 << 20

type Statistik struct {
	Batch, Sampel      int
	Mean, Min, Max, SD float64 // ms per perkalian
}

type Baris struct {
	N, Pasangan       int
	Iter, Rek         *Statistik
	Validasi          string
	KaliIter, KaliRek int
}

type Halaman struct {
	Mode, Batas, Sampel, JumlahNode, JumlahEdge int
	Baris                                       []Baris
	GrafikBest, GrafikWorst                     template.HTML
	CSV                                         template.URL
	Waktu, Sistem, Validasi, Error              string
	Selesai                                     bool
}

// Hasil dihitung sekali saat program dijalankan; seluruh permintaan memakai hasil yang sama.
const jumlahSampelTetap = 10

var hasilTetap Halaman

func ukurBatch(f Algoritma, A Matriks, n, batch int) (time.Duration, Matriks) {
	var C Matriks
	mulai := time.Now()
	for i := 0; i < batch; i++ {
		C = f(A, A, n)
	}
	durasi := time.Since(mulai)
	runtime.KeepAlive(C)
	return durasi, C
}

func kalibrasi(f Algoritma, A Matriks, n int) (int, error) {
	// Warm-up and calibration are excluded from the reported timings.
	runtime.KeepAlive(f(A, A, n))
	for batch := 1; ; batch *= 2 {
		durasi, _ := ukurBatch(f, A, n, batch)
		if durasi >= targetBatch || batch >= maxBatch {
			if durasi <= 0 {
				return 0, fmt.Errorf("timer tidak dapat mengukur n=%d", n)
			}
			return batch, nil
		}
	}
}

func sampelBatch(f Algoritma, A Matriks, n, batch int) (float64, error) {
	durasi, _ := ukurBatch(f, A, n, batch)
	if durasi <= 0 {
		return 0, fmt.Errorf("durasi timer nol, ulangi pengujian n=%d", n)
	}
	return float64(durasi.Nanoseconds()) / float64(batch) / 1e6, nil
}

func statistik(nilai []float64, batch int) Statistik {
	s := Statistik{Batch: batch, Sampel: len(nilai), Min: nilai[0], Max: nilai[0]}
	for _, v := range nilai {
		s.Mean += v
		if v < s.Min {
			s.Min = v
		}
		if v > s.Max {
			s.Max = v
		}
	}
	s.Mean /= float64(len(nilai))
	if len(nilai) > 1 {
		for _, v := range nilai {
			d := v - s.Mean
			s.SD += d * d
		}
		s.SD = math.Sqrt(s.SD / float64(len(nilai)-1))
	}
	return s
}

func jumlahPerkalianStrassen(n int) int {
	total := 1
	for n > 1 {
		total *= 7
		n /= 2
	}
	return total
}

func ujiUkuran(A Matriks, n, mode, sampel int) (Baris, error) {
	b := Baris{N: n, Validasi: "Tidak dibandingkan", KaliIter: n * n * n, KaliRek: jumlahPerkalianStrassen(n)}
	var C, D Matriks
	var batchI, batchR int
	var err error
	var vi, vr []float64
	// Validation and indirect pair counts are outside the timed region.
	if mode != 2 {
		C = perkalianIteratif(A, A, n)
		batchI, err = kalibrasi(perkalianIteratif, A, n)
		if err != nil {
			return b, err
		}
		b.Pasangan = hitungTidakLangsung(A, C, n)
	}
	if mode != 1 {
		D = perkalianStrassen(A, A, n)
		batchR, err = kalibrasi(perkalianStrassen, A, n)
		if err != nil {
			return b, err
		}
		if mode == 2 {
			b.Pasangan = hitungTidakLangsung(A, D, n)
		}
	}
	if mode == 3 {
		if !samaMatriks(C, D, n) {
			return b, fmt.Errorf("hasil A² berbeda pada n=%d", n)
		}
		b.Validasi = "Identik"
	}
	ambil := func(iter bool) error {
		if iter && mode != 2 {
			v, e := sampelBatch(perkalianIteratif, A, n, batchI)
			if e != nil {
				return e
			}
			vi = append(vi, v)
		} else if !iter && mode != 1 {
			v, e := sampelBatch(perkalianStrassen, A, n, batchR)
			if e != nil {
				return e
			}
			vr = append(vr, v)
		}
		return nil
	}
	// Alternate the order in paired benchmark samples.
	for i := 0; i < sampel; i++ {
		if err = ambil(i%2 == 0); err != nil {
			return b, err
		}
		if err = ambil(i%2 != 0); err != nil {
			return b, err
		}
	}
	if len(vi) > 0 {
		v := statistik(vi, batchI)
		b.Iter = &v
	}
	if len(vr) > 0 {
		v := statistik(vr, batchR)
		b.Rek = &v
	}
	return b, nil
}

func angka(v float64) string { return strconv.FormatFloat(v, 'f', 9, 64) }
func buatCSV(h Halaman) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	header := []string{"n", "sampel", "iteratif_per_batch", "iteratif_mean_ms", "iteratif_min_batch_mean_ms", "iteratif_max_batch_mean_ms", "iteratif_sd_ms", "strassen_per_batch", "strassen_mean_ms", "strassen_min_batch_mean_ms", "strassen_max_batch_mean_ms", "strassen_sd_ms", "pasangan_tidak_langsung", "validasi_A2", "perkalian_skalar_iteratif", "perkalian_skalar_strassen", "waktu_pengujian", "sistem"}
	if err := w.Write(header); err != nil {
		return nil, err
	}
	fields := func(s *Statistik) []string {
		if s == nil {
			return []string{"", "", "", "", ""}
		}
		return []string{strconv.Itoa(s.Batch), angka(s.Mean), angka(s.Min), angka(s.Max), angka(s.SD)}
	}
	for _, b := range h.Baris {
		r := []string{strconv.Itoa(b.N), strconv.Itoa(h.Sampel)}
		r = append(r, fields(b.Iter)...)
		r = append(r, fields(b.Rek)...)
		r = append(r, strconv.Itoa(b.Pasangan), b.Validasi, strconv.Itoa(b.KaliIter), strconv.Itoa(b.KaliRek), h.Waktu, h.Sistem)
		if err := w.Write(r); err != nil {
			return nil, err
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

// Chart data are exclusively numerical values generated by the program.
func grafikSVG(rows []Baris, worst bool) template.HTML {
	if len(rows) == 0 {
		return ""
	}
	const left, right, top, bottom = 86.0, 730.0, 28.0, 262.0
	type titik struct {
		n int
		v float64
	}
	var iter, rek []titik
	maks := 0.0
	// Kedua grafik memakai batas Y yang sama agar perbandingan visual adil.
	pilih := func(st *Statistik) float64 {
		if st.Max > maks {
			maks = st.Max
		}
		if worst {
			return st.Max
		}
		return st.Min
	}
	for _, b := range rows {
		if b.Iter != nil {
			iter = append(iter, titik{b.N, pilih(b.Iter)})
		}
		if b.Rek != nil {
			rek = append(rek, titik{b.N, pilih(b.Rek)})
		}
	}
	if maks <= 0 {
		return ""
	}
	maks *= 1.12
	x := func(n int) float64 {
		if len(rows) == 1 {
			return (left + right) / 2
		}
		return left + (math.Log2(float64(n))-math.Log2(float64(rows[0].N)))/(math.Log2(float64(rows[len(rows)-1].N))-math.Log2(float64(rows[0].N)))*(right-left)
	}
	y := func(v float64) float64 { return bottom - v/maks*(bottom-top) }
	var s strings.Builder
	fmt.Fprint(&s, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 304" role="img" aria-label="Grafik perbandingan waktu eksekusi algoritma" class="chart">`)
	for i := 0; i <= 4; i++ {
		v := maks * float64(i) / 4
		yy := bottom - (bottom-top)*float64(i)/4
		fmt.Fprintf(&s, `<line x1="%.0f" y1="%.2f" x2="%.0f" y2="%.2f" stroke="#304158"/><text x="%.0f" y="%.2f" text-anchor="end" fill="#b9c7da" font-size="11">%.3g</text>`, left, yy, right, yy, left-8, yy+4, v)
	}
	fmt.Fprintf(&s, `<text x="%.0f" y="14" font-size="12" fill="#b9c7da">Waktu (ms)</text>`, left)
	for _, b := range rows {
		fmt.Fprintf(&s, `<text x="%.2f" y="282" text-anchor="middle" font-size="12" fill="#dbe7f3">%d</text>`, x(b.N), b.N)
	}
	fmt.Fprint(&s, `<text x="408" y="300" text-anchor="middle" font-size="11" fill="#b9c7da">Ukuran matriks n (log₂)</text>`)
	seri := func(pts []titik, color, name string) {
		if len(pts) == 0 {
			return
		}
		var coords []string
		for _, p := range pts {
			coords = append(coords, fmt.Sprintf("%.2f,%.2f", x(p.n), y(p.v)))
		}
		fmt.Fprintf(&s, `<polyline fill="none" stroke="%s" stroke-width="2.5" points="%s"/>`, color, strings.Join(coords, " "))
		kondisi := "Minimum"
		if worst {
			kondisi = "Maksimum"
		}
		for _, p := range pts {
			fmt.Fprintf(&s, `<circle cx="%.2f" cy="%.2f" r="4" fill="%s"><title>%s %s n=%d: %.9g ms</title></circle>`, x(p.n), y(p.v), color, name, kondisi, p.n, p.v)
		}
	}
	seri(iter, "#38bdf8", "Iteratif")
	seri(rek, "#fb928d", "Strassen")
	fmt.Fprint(&s, "</svg>")
	return template.HTML(s.String())
}

var halamanTemplate = template.Must(template.New("halaman").Funcs(template.FuncMap{
	"fmtms": func(v float64) string { return fmt.Sprintf("%.9f", v) },
}).Parse(pageHTML))

func jalankanPengujianTetap() Halaman {
	h := Halaman{Mode: 3, Batas: batasUji, Sampel: jumlahSampelTetap, JumlahNode: len(dataset)}
	for _, row := range dataset {
		for _, v := range row {
			h.JumlahEdge += v
		}
	}
	h.Waktu = time.Now().Format(time.RFC3339)
	h.Sistem = fmt.Sprintf("%s/%s, %s, %d logical CPUs", runtime.GOOS, runtime.GOARCH, runtime.Version(), runtime.NumCPU())
	for n := 2; n <= h.Batas; n *= 2 {
		b, err := ujiUkuran(ambilSubgraf(dataset, n), n, h.Mode, h.Sampel)
		if err != nil {
			h.Error = err.Error()
			return h
		}
		h.Baris = append(h.Baris, b)
		fmt.Printf("Pengujian n=%d selesai (%d sampel per algoritma)\n", n, h.Sampel)
	}
	h.Validasi = "Identik pada seluruh ukuran uji"
	h.GrafikBest = grafikSVG(h.Baris, false)
	h.GrafikWorst = grafikSVG(h.Baris, true)
	data, err := buatCSV(h)
	if err != nil {
		h.Error = err.Error()
		return h
	}
	h.CSV = template.URL("data:text/csv;charset=utf-8;base64," + base64.StdEncoding.EncodeToString(data))
	h.Selesai = true
	return h
}

func halamanUtama(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != "GET" {
		w.Header().Set("Allow", "GET")
		http.Error(w, "Method not allowed", 405)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := halamanTemplate.Execute(w, hasilTetap); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

func main() {
	var err error
	dataset, err = bacaDataset("adjacency.csv")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Gagal membaca dataset:", err)
		os.Exit(1)
	}
	fmt.Printf("Dataset OpenStreetMap dimuat: %d simpul\n", len(dataset))
	fmt.Println("Menjalankan pengujian otomatis: Iteratif dan Strassen, 10 sampel per ukuran.")
	hasilTetap = jalankanPengujianTetap()
	if !hasilTetap.Selesai {
		fmt.Fprintln(os.Stderr, "Pengujian gagal:", hasilTetap.Error)
		os.Exit(1)
	}
	http.HandleFunc("/", halamanUtama)
	fmt.Println("Server jalan di http://localhost:8080")
	if err := http.ListenAndServe("127.0.0.1:8080", nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

const pageHTML = `<!doctype html>
<html lang="id">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Analisis Keterhubungan 2 Langkah | AKA 160</title>
<style>
:root{color-scheme:dark;--bg:#08111d;--surface:#101d2e;--line:#2a3b50;--text:#edf3fa;--muted:#afc0d3;--blue:#38bdf8;--red:#fb928d;--green:#6ee7b7}
*{box-sizing:border-box}
body{font:15px/1.65 system-ui,"Segoe UI",sans-serif;background:var(--bg);color:var(--text);max-width:1110px;margin:35px auto;padding:0 20px}
h1{font-size:clamp(26px,4vw,36px);line-height:1.14;margin:0 0 10px;letter-spacing:-.035em}
h2{font-size:19px;line-height:1.3;margin:0 0 12px}
h3{font-size:15px;margin:0 0 8px}
p{margin:8px 0;color:var(--muted)} a{color:var(--blue)}
small,.muted{color:var(--muted)}
header{margin:0 0 22px}
.eyebrow{font-size:12px;font-weight:700;letter-spacing:.12em;color:var(--blue);margin:0 0 6px}
.metrics{display:grid;grid-template-columns:repeat(3,1fr);gap:12px;margin:20px 0}
.metric{padding:15px 18px;border:1px solid var(--line);border-radius:10px;background:var(--surface)}
.metric strong{display:block;font-size:28px;line-height:1.3}
.panel{border:1px solid var(--line);background:var(--surface);padding:20px;border-radius:12px;margin-bottom:16px}
.controls{display:flex;align-items:end;gap:12px;flex-wrap:wrap}
label{display:flex;flex-direction:column;gap:4px;font-size:13px;font-weight:600}
select,input,button,.button{padding:10px 13px;border-radius:7px;min-height:42px;font:inherit;color:var(--text);background:#1b2b3e;border:1px solid #40546d}
button,.button{background:#0875b5;border-color:#1496dc;text-decoration:none;font-weight:700;cursor:pointer;display:inline-block}
button:hover,.button:hover{background:#0b87ce}
button:disabled{cursor:wait;opacity:.6}
.sectionhead{display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:12px;margin-bottom:12px}
.sectionhead h2{margin:0}
.tablewrap{overflow-x:auto}
table{border-collapse:collapse;width:100%;font-variant-numeric:tabular-nums;font-size:13px}
th,td{padding:10px;text-align:left;border-bottom:1px solid var(--line);white-space:nowrap}
th{background:#16253a;color:#c9d9ea;font-size:12px}
.ok{color:var(--green);font-weight:650}
.err{color:#ffd4cc;border-color:#aa534e;background:#472b30}
.charts{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:16px}
.chart{width:100%;display:block;min-width:340px}
.legend{display:flex;gap:16px;font-size:12px;margin-bottom:5px}
.legend span:before{content:"";display:inline-block;width:10px;height:10px;margin-right:6px;border-radius:50%}
.legend .iter:before{background:var(--blue)} .legend .rek:before{background:var(--red)}
details{margin-top:10px} summary{cursor:pointer;color:var(--blue);font-size:13px}
footer{font-size:12px;color:var(--muted);padding:12px 0 20px}
@media(max-width:760px){.charts{grid-template-columns:1fr}.metrics{grid-template-columns:1fr}.panel{padding:14px}.chart{min-width:0}}
</style>
</head>
<body>
<header>
  <p class="eyebrow">TUBES AKA · TOPIK 160</p>
  <h1>Analisis Keterhubungan 2 Langkah</h1>
  <p>Perbandingan perkalian matriks iteratif dan rekursif Strassen pada jaringan jalan sekitar Telkom University.</p>
  <div class="metrics">
    <div class="metric"><small>Simpul OpenStreetMap</small><strong>{{.JumlahNode}}</strong></div>
    <div class="metric"><small>Sisi berarah</small><strong>{{.JumlahEdge}}</strong></div>
    <div class="metric"><small>Ukuran maksimum pengujian</small><strong>64 × 64</strong></div>
  </div>
</header>
<section class="panel">
  <h2>Metode pengujian</h2>
  <div class="metrics" style="margin:0">
    <div class="metric"><small>Algoritma</small><strong style="font-size:18px">Iteratif &amp; Strassen</strong></div>
    <div class="metric"><small>Ukuran matriks (n)</small><strong style="font-size:18px">2, 4, 8, 16, 32, 64</strong></div>
    <div class="metric"><small>Sampel per algoritma dan ukuran</small><strong>{{.Sampel}}</strong></div>
  </div>
 
</section>
{{if .Error}}<section class="panel err"><h2>Pengujian gagal</h2><p>{{.Error}}</p></section>{{end}}
{{if .Selesai}}
<section class="panel">
  <div class="sectionhead"><h2>Hasil pengujian</h2><a class="button" href="{{.CSV}}" download="hasil_benchmark_aka160.csv">Unduh hasil CSV</a></div>
  <div class="tablewrap"><table>
    <thead><tr><th>Ukuran n</th><th>Iteratif (ms)</th><th>Strassen (ms)</th><th>Pasangan tidak langsung</th><th>Validasi</th></tr></thead>
    <tbody>{{range .Baris}}<tr><td>{{.N}}</td><td>{{if .Iter}}{{fmtms .Iter.Mean}}{{else}}–{{end}}</td><td>{{if .Rek}}{{fmtms .Rek.Mean}}{{else}}–{{end}}</td><td>{{.Pasangan}}</td><td class="{{if eq .Validasi "Identik"}}ok{{end}}">{{.Validasi}}</td></tr>{{end}}</tbody>
  </table></div>
  <details><summary>Rincian batch, nilai minimum, maksimum, dan standar deviasi</summary>
    <p>Minimum/maksimum merupakan rata-rata batch terkecil/terbesar yang terukur, bukan best/worst case teoretis. SD dihitung antar rata-rata batch (sample SD).</p>
    <div class="tablewrap"><table>
      <thead><tr><th>n</th><th>Algoritma</th><th>Perkalian/batch</th><th>Sampel</th><th>Min (ms)</th><th>Max (ms)</th><th>SD (ms)</th></tr></thead>
      <tbody>{{range .Baris}}{{$n := .N}}
        {{with .Iter}}<tr><td>{{$n}}</td><td>Iteratif</td><td>{{.Batch}}</td><td>{{.Sampel}}</td><td>{{fmtms .Min}}</td><td>{{fmtms .Max}}</td><td>{{fmtms .SD}}</td></tr>{{end}}
        {{with .Rek}}<tr><td>{{$n}}</td><td>Strassen</td><td>{{.Batch}}</td><td>{{.Sampel}}</td><td>{{fmtms .Min}}</td><td>{{fmtms .Max}}</td><td>{{fmtms .SD}}</td></tr>{{end}}
      {{end}}</tbody>
    </table></div>
  </details>
  <p><small>Pengujian: {{.Waktu}} · {{.Sistem}}</small></p>
</section>
<section class="panel">
  <h2>BEST CASE — Empiris</h2>
  <p>Waktu minimum per perkalian dari seluruh rata-rata batch pada ukuran matriks yang sama.</p>
  <div class="legend">{{if ne .Mode 2}}<span class="iter">Iteratif</span>{{end}}{{if ne .Mode 1}}<span class="rek">Strassen</span>{{end}}</div>
  {{.GrafikBest}}
</section>
<section class="panel">
  <h2>WORST CASE — Empiris</h2>
  <p>Waktu maksimum per perkalian dari seluruh rata-rata batch pada ukuran matriks yang sama.</p>
  <div class="legend">{{if ne .Mode 2}}<span class="iter">Iteratif</span>{{end}}{{if ne .Mode 1}}<span class="rek">Strassen</span>{{end}}</div>
  {{.GrafikWorst}}
  <p>Kedua grafik menggunakan skala Y linear yang sama (ms). Nilai minimum dan maksimum adalah variasi hasil pengukuran pada input yang sama, bukan best/worst case kompleksitas teoretis.</p>
</section>
{{end}}
<section class="panel">
  <h2>Analisis kompleksitas teoretis</h2>
  <p>Implementasi ini tidak melompati elemen nol atau memakai penghentian berdasarkan nilai matriks. Jumlah operasi dasar pada ukuran n yang sama tidak berubah karena isi matriks.</p>
  <div class="tablewrap"><table>
    <thead><tr><th>Kondisi</th><th>Iteratif</th><th>Strassen</th></tr></thead>
    <tbody>
      <tr><td>Best case</td><td>Θ(n³)</td><td>Θ(n<sup>log₂ 7</sup>)</td></tr>
      <tr><td>Average case</td><td>Θ(n³)</td><td>Θ(n<sup>log₂ 7</sup>)</td></tr>
      <tr><td>Worst case</td><td>Θ(n³)</td><td>Θ(n<sup>log₂ 7</sup>)</td></tr>
    </tbody>
  </table></div>
</section>
<footer>Data jaringan jalan: <a href="https://www.openstreetmap.org/copyright">© OpenStreetMap contributors (ODbL)</a>. Snapshot tersimpan, bukan pengambilan data terbaru. Pengujian menggunakan subgraf induksi dari 81 simpul.</footer>
</body>
</html>`

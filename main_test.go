package main

import "testing"

func TestDatasetDanAlgoritma(t *testing.T) {
    A, err := bacaDataset("adjacency.csv")
    if err != nil { t.Fatal(err) }
    if len(A) != 81 { t.Fatalf("jumlah simpul: %d", len(A)) }
    jumlahEdge := 0
    for i := range A { for _, v := range A[i] { jumlahEdge += v } }
    if jumlahEdge != 160 { t.Fatalf("jumlah edge: %d", jumlahEdge) }
    ukuran := []int{2,4,8,16,32,64}
    ekspektasi := []int{0,2,12,30,78,186}
    for i, n := range ukuran {
        B := ambilSubgraf(A,n)
        C := perkalianIteratif(B,B,n)
        D := perkalianStrassen(B,B,n)
        if !samaMatriks(C,D,n) { t.Fatalf("hasil berbeda pada n=%d",n) }
        if got := hitungTidakLangsung(B,C,n); got != ekspektasi[i] { t.Fatalf("n=%d: got %d, want %d",n,got,ekspektasi[i]) }
    }
}

func TestStatistik(t *testing.T) {
    s:=statistik([]float64{1,2,3},10)
    if s.Mean!=2 || s.Min!=1 || s.Max!=3 || s.SD!=1 || s.Batch!=10 || s.Sampel!=3 {t.Fatalf("Statistik salah: %+v",s)}
}

func TestBenchmark(t *testing.T) {
    A,err:=bacaDataset("adjacency.csv")
    if err!=nil {t.Fatal(err)}
    r,err:=ujiUkuran(ambilSubgraf(A,4),4,3,3)
    if err!=nil {t.Fatal(err)}
    if r.Validasi!="Identik" || r.Pasangan!=2 || r.Iter.Mean<=0 || r.Rek.Mean<=0 || r.KaliIter!=64 || r.KaliRek!=49 {t.Fatalf("hasil tidak valid: %+v",r)}
    data,err:=buatCSV(Halaman{Sampel:3,Baris:[]Baris{r}})
    if err!=nil || len(data)==0 {t.Fatalf("gagal ekspor CSV: %v",err)}
}

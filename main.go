package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"runtime"
	"sort"
	"station-stats/internal/application"
	"station-stats/internal/measurements"
)

func main() {
	workers := flag.Int("workers", min(8, runtime.GOMAXPROCS(0)), "parallel reducers (1 to 64)")
	flag.Parse()
	var source io.Reader = os.Stdin
	if flag.NArg() > 1 {
		log.Fatal("usage: station-stats [-workers N] [file]")
	}
	if flag.NArg() == 1 {
		file, err := os.Open(flag.Arg(0))
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()
		source = file
	}
	report, err := application.Aggregate(source, measurements.Parse, *workers)
	if err != nil {
		log.Fatal(err)
	}
	names := make([]string, 0, len(report))
	for k := range report {
		names = append(names, k)
	}
	sort.Strings(names)
	fmt.Print("{")
	for i, name := range names {
		if i > 0 {
			fmt.Print(", ")
		}
		s := report[name]
		fmt.Printf("%s=%.1f/%.1f/%.1f", name, float64(s.Min)/10, float64(s.Mean())/10, float64(s.Max)/10)
	}
	fmt.Println("}")
}

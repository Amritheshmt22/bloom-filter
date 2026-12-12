// Command bloomfilter demonstrates the filter on real numbers.
//
//	bloomfilter -n 100000 -p 0.01              # generate items, measure accuracy
//	bloomfilter -words words.txt -p 0.001      # use a real word list
//	bloomfilter -n 50000 -query hello,world    # ask about specific strings
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"bloomfilter/bloom"
)

func main() {
	capacity := flag.Int("n", 100000, "number of items to insert")
	rate := flag.Float64("p", 0.01, "target false-positive rate")
	wordsFile := flag.String("words", "", "optional file with one item per line")
	queries := flag.String("query", "", "comma-separated strings to test after inserting")
	trials := flag.Int("trials", 100000, "how many absent items to test for the accuracy measurement")
	asJSON := flag.Bool("json", false, "print stats as JSON")
	flag.Parse()

	filter := bloom.New(*capacity, *rate)
	items := loadItems(*wordsFile, *capacity)
	for _, item := range items {
		filter.Add(item)
	}

	falsePositives := 0
	for i := 0; i < *trials; i++ {
		if filter.Test(fmt.Sprintf("absent-%d-%s", i, *queries)) {
			falsePositives++
		}
	}
	observed := float64(falsePositives) / float64(*trials)

	stats := filter.Stats()
	if *asJSON {
		payload := map[string]any{
			"stats":            stats,
			"observed_fp_rate": observed,
			"measured_over":    *trials,
			"bytes_used":       (stats.Bits + 7) / 8,
		}
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		_ = encoder.Encode(payload)
	} else {
		fmt.Printf("inserted %d items\n", len(items))
		fmt.Printf("filter: %d bits (%.1f KiB), %d hash functions, fill %.1f%%\n",
			stats.Bits, float64(stats.Bits)/8/1024, stats.HashFunctions, stats.FillRatio*100)
		fmt.Printf("estimated false-positive rate: %.4f%%\n", stats.EstFPRate*100)
		fmt.Printf("measured  false-positive rate: %.4f%% over %d absent items\n", observed*100, *trials)
		fmt.Printf("bytes per item: %.2f\n", float64((stats.Bits+7)/8)/float64(len(items)))
	}

	if *queries != "" {
		for _, query := range strings.Split(*queries, ",") {
			query = strings.TrimSpace(query)
			verdict := "definitely absent"
			if filter.Test(query) {
				verdict = "probably present"
			}
			fmt.Printf("  %-20s %s\n", query, verdict)
		}
	}
}

// loadItems reads a word list, or generates synthetic items when there is none.
func loadItems(path string, capacity int) []string {
	if path == "" {
		items := make([]string, capacity)
		for i := range items {
			items[i] = fmt.Sprintf("item-%d", i)
		}
		return items
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "bloomfilter: %v\n", err)
		os.Exit(1)
	}
	var items []string
	for _, line := range strings.Split(string(raw), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			items = append(items, line)
		}
	}
	return items
}

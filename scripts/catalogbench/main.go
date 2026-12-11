package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func measure(search searchFunc, queries []string, readers int) time.Duration {
	for i := 0; i < 30; i++ {
		search(queries[i%len(queries)])
	}
	samples := make([]time.Duration, 300)
	var workers sync.WaitGroup
	for r := 0; r < readers; r++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for i := r; i < len(samples); i += readers {
				start := time.Now()
				search(queries[i%len(queries)])
				samples[i] = time.Since(start)
			}
		}()
	}
	workers.Wait()
	sort.Slice(samples, func(i, j int) bool { return samples[i] < samples[j] })
	return samples[284].Round(time.Microsecond)
}

func trial(dir, tmp string) {
	docs := load(dir)
	if len(docs) == 0 {
		panic("empty corpus: " + dir)
	}
	start := time.Now()
	goSearch := scan(docs)
	goBuild := time.Since(start)
	path := filepath.Join(tmp, "index.db")
	start = time.Now()
	db, sqlSearch := sqlite(path, docs)
	sqlBuild := time.Since(start)
	info, err := os.Stat(path)
	check(err)
	queries := strings.Fields("the fir fire fireb ire damage unmatchedfragment")
	if filepath.Base(dir) == "it" {
		queries = strings.Fields("ell fuo fuoc fuoco uoc danni quezzzz")
	}
	queries = append(queries, "res", "resist", "resista", "abilità")
	var eligible []string
	for _, q := range queries {
		if len([]rune(q)) >= 3 {
			eligible = append(eligible, q)
		}
	}
	for _, q := range eligible {
		if !reflect.DeepEqual(goSearch(q), sqlSearch(q)) {
			panic("result mismatch: " + q)
		}
	}
	fmt.Println(dir, "entries", len(docs), "build", goBuild.Round(time.Millisecond), sqlBuild.Round(time.Millisecond), "index bytes", info.Size())
	matches := 0
	for _, doc := range docs {
		if strings.Contains(strings.ToLower(doc.name), eligible[0]) || strings.Contains(strings.ToLower(doc.body), eligible[0]) {
			matches++
		}
	}
	fmt.Println("matching entries for", eligible[0], matches)
	for _, readers := range []int{1, 4} {
		for _, work := range [][]string{eligible[:1], eligible} {
			fmt.Printf("%d readers %s Go %v SQLite %v\n", readers, strings.Join(work, ","), measure(goSearch, work, readers), measure(sqlSearch, work, readers))
		}
	}
	check(db.Close())
	check(os.Remove(path))
	docs[0].body += " uniqueeditmarker"
	start = time.Now()
	goSearch = scan(docs)
	goRefresh := time.Since(start)
	start = time.Now()
	db, sqlSearch = sqlite(path, docs)
	sqlRefresh := time.Since(start)
	want := goSearch("uniqueeditmarker")
	if len(want) != 1 || want[0].id != docs[0].id || !reflect.DeepEqual(want, sqlSearch("uniqueeditmarker")) {
		panic("refresh mismatch")
	}
	fmt.Println("refresh", goRefresh.Round(time.Millisecond), sqlRefresh.Round(time.Millisecond))
	check(db.Close())
	check(os.Remove(path))
}

func main() {
	runtime.GOMAXPROCS(2)
	tmp, err := os.MkdirTemp("", "catalogbench")
	check(err)
	defer os.RemoveAll(tmp)
	if len(os.Args) == 3 {
		memory(os.Args[1], os.Args[2], tmp)
		return
	}
	docs := []entry{{"monster", "Drago", "È di fuoco."}, {"spell", "Fuoco", "fuoco"}}
	db, indexed := sqlite(filepath.Join(tmp, "fixture.db"), docs)
	want := []hit{{id: "spell", name: "Fuoco"}, {"monster", "Drago", "È di f", "uoc", "o."}}
	for _, search := range []searchFunc{scan(docs), indexed} {
		if !reflect.DeepEqual(search("uoc"), want) || len(search("absent")) != 0 {
			panic("fixture failed")
		}
	}
	check(db.Close())
	for _, edition := range []string{"5e", "5.5e"} {
		for _, lang := range []string{"it", "en"} {
			trial(filepath.Join("../../data/srd", edition, lang), tmp)
		}
	}
}

func memory(candidate, dir, tmp string) {
	docs := load(dir)
	var search searchFunc
	switch candidate {
	case "go":
		search = scan(docs)
	case "sqlite":
		db, indexed := sqlite(filepath.Join(tmp, "memory.db"), docs)
		defer db.Close()
		search = indexed
	default:
		panic("expected go or sqlite")
	}
	measure(search, []string{"ell", "uoc", "danni"}, 4)
	runtime.GC()
	status, err := os.ReadFile("/proc/self/status")
	check(err)
	for _, line := range strings.Split(string(status), "\n") {
		if strings.HasPrefix(line, "VmRSS:") {
			fmt.Println(candidate, dir, line)
		}
	}
	runtime.KeepAlive(search)
}

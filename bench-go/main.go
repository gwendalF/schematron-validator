// Harnais de benchmark « vu depuis Go » : coût réel d'un validateur appelé
//   - en sous-processus (un exec par facture : démarrage + validation), ou
//   - via un serveur HTTP chaud (keep-alive, N clients concurrents).
//
// Exemples :
//
//	go run . -mode exec -cmd "../target/release/schval validate en16931_ubl+peppol_en16931_ubl {file}" -n 20 ../tests/fixtures/examples/*.xml
//	../target/release/schval serve en16931_ubl+peppol_en16931_ubl 127.0.0.1:8088 &
//	go run . -mode http -url http://127.0.0.1:8088/ -n 200 -c 4 ../tests/fixtures/examples/*.xml
//
// Le mode exec accepte n'importe quelle commande, par ex. Saxon :
//
//	-cmd "java -jar saxon-he.jar -xsl:peppol.xslt -s:{file}"
//
// (attention : en CLI, Saxon recompile le XSLT à chaque lancement ; pour ne mesurer
// que l'exécution, utiliser le serveur Java de bench-saxon/ en mode http).
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"
)

func main() {
	mode := flag.String("mode", "exec", "exec | http")
	cmdTpl := flag.String("cmd", "", "commande (mode exec) ; {file} est remplacé par le chemin")
	url := flag.String("url", "http://127.0.0.1:8088/", "URL du serveur (mode http)")
	n := flag.Int("n", 10, "nombre de passes sur l'ensemble des fichiers")
	conc := flag.Int("c", 1, "requêtes concurrentes")
	warm := flag.Int("warmup", 1, "passes de chauffe (non mesurées)")
	flag.Parse()
	files := flag.Args()
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "aucun fichier")
		os.Exit(2)
	}
	bodies := make([][]byte, len(files))
	for i, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			panic(err)
		}
		bodies[i] = b
	}

	var call func(i int) error
	switch *mode {
	case "exec":
		if *cmdTpl == "" {
			fmt.Fprintln(os.Stderr, "-cmd requis en mode exec")
			os.Exit(2)
		}
		parts := strings.Fields(*cmdTpl)
		call = func(i int) error {
			args := make([]string, len(parts)-1)
			for k, p := range parts[1:] {
				args[k] = strings.ReplaceAll(p, "{file}", files[i])
			}
			c := exec.Command(parts[0], args...)
			c.Stdout = io.Discard
			c.Stderr = io.Discard
			err := c.Run()
			if _, ok := err.(*exec.ExitError); ok {
				return nil // code 1 = facture invalide, pas une erreur d'exécution
			}
			return err
		}
	case "http":
		tr := &http.Transport{MaxIdleConns: *conc * 2, MaxIdleConnsPerHost: *conc * 2, DisableCompression: true}
		client := &http.Client{Transport: tr, Timeout: 60 * time.Second}
		call = func(i int) error {
			resp, err := client.Post(*url, "application/xml", bytes.NewReader(bodies[i]))
			if err != nil {
				return err
			}
			_, err = io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode != 200 {
				return fmt.Errorf("HTTP %d", resp.StatusCode)
			}
			return err
		}
	default:
		fmt.Fprintln(os.Stderr, "mode inconnu")
		os.Exit(2)
	}

	run := func(passes int) ([]time.Duration, time.Duration) {
		jobs := make(chan int)
		var mu sync.Mutex
		lat := make([]time.Duration, 0, passes*len(files))
		var wg sync.WaitGroup
		start := time.Now()
		for w := 0; w < *conc; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range jobs {
					t0 := time.Now()
					if err := call(i); err != nil {
						fmt.Fprintln(os.Stderr, "erreur:", err)
						os.Exit(1)
					}
					d := time.Since(t0)
					mu.Lock()
					lat = append(lat, d)
					mu.Unlock()
				}
			}()
		}
		for p := 0; p < passes; p++ {
			for i := range files {
				jobs <- i
			}
		}
		close(jobs)
		wg.Wait()
		return lat, time.Since(start)
	}

	run(*warm)
	lat, total := run(*n)
	sort.Slice(lat, func(a, b int) bool { return lat[a] < lat[b] })
	var sum time.Duration
	for _, d := range lat {
		sum += d
	}
	pct := func(p float64) time.Duration { return lat[int(p*float64(len(lat)-1))] }
	fmt.Printf("mode=%s requêtes=%d concurrence=%d\n", *mode, len(lat), *conc)
	fmt.Printf("latence  moy=%v  p50=%v  p95=%v  p99=%v  max=%v\n",
		(sum / time.Duration(len(lat))).Round(time.Microsecond), pct(0.50).Round(time.Microsecond),
		pct(0.95).Round(time.Microsecond), pct(0.99).Round(time.Microsecond), lat[len(lat)-1].Round(time.Microsecond))
	fmt.Printf("débit    %.0f factures/s\n", float64(len(lat))/total.Seconds())
}

// schvalgo : CLI Go autour des validateurs générés (même format JSON que schval en Rust).
//
//	schvalgo validate <ruleset[+ruleset]> fichier.xml...
//	schvalgo profiles
//	schvalgo check -profiles p1,p2 [-level strict|lenient] [-syntax ubl|cii|cdar|flux10] fichier.xml...
//	schvalgo bench <ruleset[+ruleset]> <itérations> fichier.xml...
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"

	"schvalid/rules"
)

type jsonErr struct {
	ID       string `json:"id"`
	Flag     string `json:"flag"`
	Location string `json:"location"`
	Message  string `json:"message"`
}

type jsonRes struct {
	File   string    `json:"file"`
	Error  string    `json:"error,omitempty"`
	Valid  bool      `json:"valid"`
	Fatal  int       `json:"fatal"`
	Errors []jsonErr `json:"errors"`
}

func main() {
	if len(os.Args) >= 2 && os.Args[1] == "profiles" {
		for _, p := range rules.Profiles() {
			fmt.Println(p)
		}
		return
	}
	if len(os.Args) >= 2 && os.Args[1] == "check" {
		check(os.Args[2:])
		return
	}
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: schvalgo validate <ruleset> fichiers... | bench <ruleset> <itérations> fichiers...")
		os.Exit(2)
	}
	vs, ok := rules.Resolve(os.Args[2])
	if !ok {
		fmt.Fprintln(os.Stderr, "jeu de règles inconnu :", os.Args[2])
		os.Exit(2)
	}
	switch os.Args[1] {
	case "validate":
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		invalid := false
		for _, f := range os.Args[3:] {
			res := jsonRes{File: f, Errors: []jsonErr{}}
			xml, err := os.ReadFile(f)
			var errs []rulesErr
			if err == nil {
				errs, err = validate(vs, xml)
			}
			if err != nil {
				res.Error = err.Error()
				invalid = true
			}
			for _, e := range errs {
				res.Errors = append(res.Errors, jsonErr{e.ID, e.Flag, e.Location, e.Message})
				if e.IsFatal() {
					res.Fatal++
				}
			}
			res.Valid = err == nil && res.Fatal == 0
			invalid = invalid || !res.Valid
			_ = enc.Encode(res)
		}
		if invalid {
			os.Exit(1)
		}
	case "bench":
		iters, _ := strconv.Atoi(os.Args[3])
		for _, f := range os.Args[4:] {
			xml, err := os.ReadFile(f)
			if err != nil {
				panic(err)
			}
			n := 0
			for i := 0; i < min(iters, 50); i++ {
				e, _ := validate(vs, xml)
				n += len(e)
			}
			t0 := time.Now()
			for i := 0; i < iters; i++ {
				e, _ := validate(vs, xml)
				n += len(e)
			}
			us := float64(time.Since(t0).Microseconds()) / float64(iters)
			fmt.Printf("{\"file\":%q,\"us_per_doc\":%.2f,\"_\":%d}\n", f, us, n%2)
		}
	}
}

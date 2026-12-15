package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"schvalid/rules"
	rt "schvalid/schrt"
)

// check : sélection à l'exécution. Seuls les jeux de la syntaxe du document (déduite de la
// racine) s'exécutent, parmi les profils demandés.
func check(args []string) {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	profiles := fs.String("profiles", "", "profils séparés par des virgules (voir `schvalgo profiles`)")
	levelFlag := fs.String("level", "strict", "strict | lenient (variantes _WARNING de France_RFE)")
	syntaxFlag := fs.String("syntax", "", "ubl | cii | cdar | flux10 (défaut : déduite de la racine)")
	_ = fs.Parse(args)
	die := func(format string, a ...any) {
		fmt.Fprintf(os.Stderr, format+"\n", a...)
		os.Exit(2)
	}
	if *profiles == "" {
		die("usage: schvalgo check -profiles p1,p2 [-level strict|lenient] [-syntax s] fichier.xml...")
	}
	level, ok := rt.ParseLevel(*levelFlag)
	if !ok {
		die("niveau inconnu : %s (strict|lenient)", *levelFlag)
	}
	opts := []rt.Option{rt.WithLevel(level)}
	if *syntaxFlag != "" {
		x, ok := rt.ParseSyntax(*syntaxFlag)
		if !ok {
			die("syntaxe inconnue : %s (ubl|cii|cdar|flux10)", *syntaxFlag)
		}
		opts = append(opts, rt.WithSyntax(x))
	}
	sel, err := rules.NewSelection(strings.Split(*profiles, ","), opts...)
	if err != nil {
		die("%v", err)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	invalid := false
	for _, f := range fs.Args() {
		res := jsonRes{File: f, Errors: []jsonErr{}}
		xml, err := os.ReadFile(f)
		var errs []rt.ValidationError
		if err == nil {
			errs, err = sel.ValidateBytes(xml)
		}
		if err != nil {
			res.Error = err.Error()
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
}

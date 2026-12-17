package main

import (
	"fmt"
	"github.com/tauweb/gotelegrambotapi/internal/schema"
	"log"
	"reflect"
	"sort"
)

func snapshot(path string) map[string]schema.Definition {
	var data struct {
		Version     string
		Complete    bool
		Definitions []schema.Definition
	}
	readJSON(path, &data)
	if len(data.Definitions) == 0 {
		log.Fatal("empty schema")
	}
	out := map[string]schema.Definition{}
	for _, d := range data.Definitions {
		key := d.Kind + " " + d.Name
		if _, ok := out[key]; ok {
			log.Fatal("duplicate " + key)
		}
		d.SHA256 = ""
		out[key] = d
	}
	return out
}

func diff(a, b string) {
	old, next := snapshot(a), snapshot(b)
	var changes []string
	for name, d := range old {
		n, ok := next[name]
		if !ok {
			changes = append(changes, "removed "+name)
			continue
		}
		delete(next, name)
		fields := map[string]schema.Field{}
		for _, f := range n.Fields {
			fields[f.Name] = f
		}
		for _, f := range d.Fields {
			v, ok := fields[f.Name]
			if !ok {
				changes = append(changes, "removed "+name+"."+f.Name)
			} else if !reflect.DeepEqual(f, v) {
				changes = append(changes, "changed "+name+"."+f.Name)
			}
			delete(fields, f.Name)
		}
		for k, v := range fields {
			kind := "added required "
			if v.Optional {
				kind = "added optional "
			}
			changes = append(changes, kind+name+"."+k)
		}
		d.Fields = nil
		n.Fields = nil
		if !reflect.DeepEqual(d, n) {
			changes = append(changes, "changed signature or variants "+name)
		}
	}
	for name := range next {
		changes = append(changes, "added "+name)
	}
	sort.Strings(changes)
	for _, line := range changes {
		fmt.Println(line)
	}
}

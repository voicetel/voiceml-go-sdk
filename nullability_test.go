package voiceml_test

// Nullability half of the response-model contract: every response property
// the vendored spec declares nullable (type [T, "null"] or nullable: true)
// must be representable as JSON null in the Go model, so callers can tell a
// null from a zero value. Pointers, slices, maps and interfaces qualify.

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

// canHoldNull reports whether a decoded JSON null is distinguishable from a
// zero value for a field of type gt.
func canHoldNull(gt reflect.Type) bool {
	switch gt.Kind() {
	case reflect.Ptr, reflect.Slice, reflect.Map, reflect.Interface:
		return true
	}
	return false
}

type nullChecker struct {
	mc     *modelChecker
	issues []string
}

func (nc *nullChecker) check(opID string, gt reflect.Type, schema any, path string, depth int) {
	if depth > 12 || gt == rawMessageType {
		return
	}
	spec := nc.mc.spec
	if alts := nc.mc.alternatives(schema); len(alts) > 0 {
		if _, nullable := spec.types(schema); nullable && path != "" && !canHoldNull(gt) {
			nc.issues = append(nc.issues, opID+" "+path+": spec nullable, Go "+gt.String()+" cannot hold null")
		}
		alt, _ := nc.mc.bestAlternative(opID, derefType(gt), schema, path)
		nc.check(opID, derefType(gt), alt, path, depth+1)
		return
	}
	sch := spec.merged(schema)
	types, nullable := spec.types(sch)
	if nullable && path != "" && !canHoldNull(gt) {
		nc.issues = append(nc.issues, opID+" "+path+": spec nullable, Go "+gt.String()+" cannot hold null")
	}
	gt = derefType(gt)
	if gt == rawMessageType || (gt.Kind() == reflect.Interface && gt.NumMethod() == 0) {
		return
	}
	switch {
	case types["array"]:
		if gt.Kind() == reflect.Slice {
			if items, ok := sch["items"]; ok {
				nc.check(opID, gt.Elem(), items, path+"[]", depth+1)
			}
		}
	case types["object"]:
		props := asMap(sch["properties"])
		switch gt.Kind() {
		case reflect.Struct:
			fields := jsonFields(gt)
			for name, ps := range props {
				if ft, ok := fields[name]; ok {
					nc.check(opID, ft, ps, path+"."+name+" ("+gt.String()+")", depth+1)
				}
			}
		case reflect.Map:
			if ap, ok := sch["additionalProperties"].(map[string]any); ok {
				nc.check(opID, gt.Elem(), ap, path+"{}", depth+1)
			}
			for name, ps := range props {
				nc.check(opID, gt.Elem(), ps, path+"."+name, depth+1)
			}
		}
	}
}

func TestSpecContractNullableResponseFields(t *testing.T) {
	spec := loadSpec(t)
	calls := runContractWalk(t)
	nc := &nullChecker{mc: &modelChecker{spec: spec}}
	seen := map[string]bool{}
	checked := 0
	for _, call := range calls {
		if call.Ret == nil {
			continue
		}
		if call.Ret.Kind() != reflect.Map && !(call.Ret.Kind() == reflect.Ptr && call.Ret.Elem().Kind() == reflect.Struct) {
			continue
		}
		if strings.HasPrefix(call.Ret.String(), "*voiceml.Pager[") || call.Ret.String() == "*voiceml.Download" {
			continue
		}
		for _, r := range call.Reqs {
			op := spec.match(r.Method, r.Path)
			if op == nil {
				continue
			}
			key := op.ID + "|" + call.Ret.String()
			if seen[key] {
				continue
			}
			seen[key] = true
			for _, code := range keysOf(op.Success) {
				if schema := op.Success[code]; schema != nil {
					nc.check(op.ID, call.Ret, schema, "", 0)
					checked++
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no response schemas were checked")
	}
	sort.Strings(nc.issues)
	issues := dedupe(nc.issues)
	if len(issues) > 0 {
		t.Errorf("%d nullable response fields cannot hold null:\n  %s", len(issues), strings.Join(issues, "\n  "))
	}
}

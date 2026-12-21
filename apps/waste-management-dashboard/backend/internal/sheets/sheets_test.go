// Copyright (c) 2026 WSO2 LLC. (https://www.wso2.com).
//
// WSO2 LLC. licenses this file to you under the Apache License,
// Version 2.0 (the "License"); you may not use this file except
// in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package sheets

import "testing"

func TestToFloat_RejectsNonFinite(t *testing.T) {
	for _, in := range []string{"NaN", "nan", "inf", "-Inf", "Infinity", "+inf"} {
		if got := toFloat(in); got != 0 {
			t.Errorf("toFloat(%q) = %v, want 0", in, got)
		}
		if got := toFloatOrNil(in); got != nil {
			t.Errorf("toFloatOrNil(%q) = %v, want nil", in, *got)
		}
	}
	if got := toFloatOrNil(" 12.5 "); got == nil || *got != 12.5 {
		t.Errorf("toFloatOrNil(12.5) = %v", got)
	}
}

func TestToISODate(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"10/2/2026", "2026-10-02", true},
		{" 1/9/2026 ", "2026-01-09", true},
		{"13/45/2026", "", false},
		{"2/30/2026", "", false},
		{"0/5/2026", "", false},
		{"2026-10-02", "", false},
		{"", "", false},
	}
	for _, c := range cases {
		got, ok := toISODate(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("toISODate(%q) = %q,%v want %q,%v", c.in, got, ok, c.want, c.ok)
		}
	}
}

func TestParseNumber_Range(t *testing.T) {
	for _, in := range []string{"-50", "-1", "1e308", "abc"} {
		if _, ok, blank := parseNumber(in); ok || blank {
			t.Errorf("parseNumber(%q) ok=%v blank=%v, want rejected", in, ok, blank)
		}
	}
	if v, ok, _ := parseNumber("0"); !ok || v != 0 {
		t.Error("0 must be valid")
	}
	if _, _, blank := parseNumber("  "); !blank {
		t.Error("blank cell not reported")
	}
}

func TestParseRows(t *testing.T) {
	values := [][]interface{}{
		{"10/3/2026", "4.5", "10", "20", "30", "24.5", "", "Q4"},
		{"10/1/2026", "1", "", "2", "NaN", "3"}, // blank plates, NaN plates
		{"13/45/2026", "1", "1", "1", "1", "1"}, // bad date: skipped
		{"Date", "Breakfast"},                   // header: skipped
		{"10/2/2026", "-5", "x", "1e308"},       // 3 invalid numeric cells
		{},
	}
	rows, skipped, invalid := parseRows(values)

	if skipped != 3 {
		t.Errorf("skipped = %d, want 3", skipped)
	}
	if invalid != 4 { // NaN, -5, x, 1e308
		t.Errorf("invalid = %d, want 4", invalid)
	}
	if len(rows) != 3 {
		t.Fatalf("rows = %d, want 3", len(rows))
	}
	for i, d := range []string{"2026-10-01", "2026-10-02", "2026-10-03"} {
		if rows[i].Date != d {
			t.Errorf("rows[%d].Date = %s, want %s (sorted)", i, rows[i].Date, d)
		}
	}
	if rows[0].PlatesBreakfast != nil || rows[0].PlatesLunch != nil {
		t.Error("blank/NaN plates should be nil")
	}
	if rows[2].Quarter != "Q4" || rows[2].Total != 24.5 || rows[2].PlatesLunch == nil || *rows[2].PlatesLunch != 30 {
		t.Errorf("row 3 mis-parsed: %+v", rows[2])
	}
	if rows[1].Breakfast != 0 || rows[1].Lunch != 0 {
		t.Errorf("invalid numbers should become 0: %+v", rows[1])
	}
}

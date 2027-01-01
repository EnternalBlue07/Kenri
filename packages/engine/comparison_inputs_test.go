package engine

import (
	"encoding/json"
	"testing"
)

func TestInMoneyRepresentations(t *testing.T) {
	inr := Money{Amount: 125, Currency: "INR"}
	decoded := map[string]any{"amount": json.Number("125"), "currency": "INR"}
	for _, tc := range []struct {
		name          string
		left, item    any
		want, wantErr bool
	}{
		{"pointer and map", &inr, decoded, true, false},
		{"map and value", decoded, inr, true, false},
		{"value and pointer", inr, &inr, true, false},
		{"different amount", decoded, &Money{Amount: 126, Currency: "INR"}, false, false},
		{"different currency", &inr, map[string]any{"amount": 125, "currency": "USD"}, false, true},
		{"scalar item", decoded, 125, false, true},
		{"scalar operand", 125, &inr, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := (&evalCtx{}).evalBinary(&exprNode{
				op:    "in",
				left:  &exprNode{kind: nodeLit, val: tc.left},
				right: &exprNode{kind: nodeLit, val: []any{tc.item}},
			})
			if (err != nil) != tc.wantErr || (err == nil && (!got.known || got.val != tc.want)) {
				t.Fatalf("got %+v, error %v, want %v, wantErr %v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestCompareFractionalJSONNumbers(t *testing.T) {
	for _, tc := range []struct {
		a, b any
		want int
	}{
		{json.Number("1.25"), 1, 1},
		{1, json.Number("1.25"), -1},
		{json.Number("1.250"), json.Number("1.25"), 0},
		{json.Number("900719925474099.1"), json.Number("900719925474099.2"), -1},
	} {
		if got, ok := compareValues(tc.a, tc.b); !ok || got != tc.want {
			t.Errorf("compareValues(%v, %v) = %d, %t, want %d, true", tc.a, tc.b, got, ok, tc.want)
		}
	}
}

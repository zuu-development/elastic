// Copyright 2012-present Oliver Eilhard. All rights reserved.
// Use of this source code is governed by a MIT-license.
// See http://olivere.mit-license.org/license.txt for details.

package elastic

import (
	"encoding/json"
	"testing"
)

func TestRangeQuery(t *testing.T) {
	q := NewRangeQuery("postDate").From("2010-03-01").To("2010-04-01").Boost(3).Relation("within")
	q = q.QueryName("my_query")
	src, err := q.Source()
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(src)
	if err != nil {
		t.Fatalf("marshaling to JSON failed: %v", err)
	}
	got := string(data)
	expected := `{"range":{"_name":"my_query","postDate":{"boost":3,"gte":"2010-03-01","lte":"2010-04-01","relation":"within"}}}`
	if got != expected {
		t.Errorf("expected\n%s\n,got:\n%s", expected, got)
	}
}

func TestRangeQueryWithTimeZone(t *testing.T) {
	q := NewRangeQuery("born").
		Gte("2012-01-01").
		Lte("now").
		TimeZone("+1:00")
	src, err := q.Source()
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(src)
	if err != nil {
		t.Fatalf("marshaling to JSON failed: %v", err)
	}
	got := string(data)
	expected := `{"range":{"born":{"gte":"2012-01-01","lte":"now","time_zone":"+1:00"}}}`
	if got != expected {
		t.Errorf("expected\n%s\n,got:\n%s", expected, got)
	}
}

func TestRangeQueryWithFormat(t *testing.T) {
	q := NewRangeQuery("born").
		Gte("2012/01/01").
		Lte("now").
		Format("yyyy/MM/dd")
	src, err := q.Source()
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(src)
	if err != nil {
		t.Fatalf("marshaling to JSON failed: %v", err)
	}
	got := string(data)
	expected := `{"range":{"born":{"format":"yyyy/MM/dd","gte":"2012/01/01","lte":"now"}}}`
	if got != expected {
		t.Errorf("expected\n%s\n,got:\n%s", expected, got)
	}
}

func TestRangeQueryBounds(t *testing.T) {
	tests := []struct {
		name     string
		q        *RangeQuery
		expected string
	}{
		{"From/To は両端を含む", NewRangeQuery("n").From(1).To(9), `{"range":{"n":{"gte":1,"lte":9}}}`},
		{"Gte/Lte", NewRangeQuery("n").Gte(1).Lte(9), `{"range":{"n":{"gte":1,"lte":9}}}`},
		{"Gt/Lt は両端を含まない", NewRangeQuery("n").Gt(1).Lt(9), `{"range":{"n":{"gt":1,"lt":9}}}`},
		{"IncludeLower/IncludeUpper(false)", NewRangeQuery("n").From(1).To(9).IncludeLower(false).IncludeUpper(false), `{"range":{"n":{"gt":1,"lt":9}}}`},
		{"下限だけ", NewRangeQuery("n").Gte(1), `{"range":{"n":{"gte":1}}}`},
		{"上限だけ", NewRangeQuery("n").Lt(9), `{"range":{"n":{"lt":9}}}`},
		{"nil は境界なし", NewRangeQuery("n").From(nil).To(9), `{"range":{"n":{"lte":9}}}`},
		{"境界なし", NewRangeQuery("n"), `{"range":{"n":{}}}`},
	}
	for _, tt := range tests {
		src, err := tt.q.Source()
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		data, err := json.Marshal(src)
		if err != nil {
			t.Fatalf("%s: marshaling to JSON failed: %v", tt.name, err)
		}
		if got := string(data); got != tt.expected {
			t.Errorf("%s: expected\n%s\n,got:\n%s", tt.name, tt.expected, got)
		}
	}
}

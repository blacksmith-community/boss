package main

import (
	"reflect"
	"testing"

	"github.com/jhunt/go-cli"
)

func TestListRepeatedServiceFilters(t *testing.T) {
	options := opt
	_, rest, err := cli.ParseArgs(&options, []string{"list", "-s", "db/small", "--service", "cache", "-s", "cache/fast", "-l"})
	if err != nil || len(rest) != 0 || !options.List.Long {
		t.Fatalf("parse list flags: rest %v, err %v", rest, err)
	}
	instances := []Instance{
		{ID: "1", Service: &Service{Name: "cache"}, Plan: &Plan{Name: "fast"}},
		{ID: "2", Service: &Service{Name: "db"}, Plan: &Plan{Name: "large"}},
		{ID: "3"},
		{ID: "4", Service: &Service{Name: "db"}, Plan: &Plan{Name: "small"}},
		{ID: "5", Service: &Service{Name: "cache"}, Plan: &Plan{Name: "slow"}},
	}
	filters, err := parseServiceFilters(options.List.Services)
	if err != nil {
		t.Fatal(err)
	}
	if got := filters.selectInstances(instances); !reflect.DeepEqual(got, []Instance{instances[0], instances[3], instances[4]}) {
		t.Errorf("unexpected instances: %+v", got)
	}
	if got := (serviceFilters{}).selectInstances(instances); !reflect.DeepEqual(got, instances) {
		t.Errorf("unfiltered list changed: %+v", got)
	}
}

func TestInvalidServiceFilters(t *testing.T) {
	for _, value := range []string{"", "/small", "db/", "db/a/b"} {
		if _, err := parseServiceFilters([]string{value}); err == nil {
			t.Errorf("accepted malformed filter %q", value)
		}
	}
}

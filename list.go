package main

import (
	"errors"
	"strings"
)

type serviceFilter struct {
	service string
	plan    string
}

type serviceFilters map[serviceFilter]bool

func parseServiceFilters(values []string) (serviceFilters, error) {
	filters := make(serviceFilters, len(values))
	for _, value := range values {
		service, plan, hasPlan := strings.Cut(value, "/")
		if service == "" || (hasPlan && plan == "") || strings.Contains(plan, "/") {
			return nil, errors.New("expected service or service/plan for -s")
		}
		filters[serviceFilter{service, plan}] = true
	}
	return filters, nil
}

// Match any filter without duplicating instances or changing their order.
func (filters serviceFilters) selectInstances(instances []Instance) []Instance {
	if len(filters) == 0 {
		return instances
	}
	var selected []Instance
	for _, instance := range instances {
		if instance.Service == nil {
			continue
		}
		service := instance.Service.Name
		if filters[serviceFilter{service: service}] ||
			(instance.Plan != nil && filters[serviceFilter{service, instance.Plan.Name}]) {
			selected = append(selected, instance)
		}
	}
	return selected
}

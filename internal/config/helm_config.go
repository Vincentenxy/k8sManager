package config

import (
	"errors"
)

var ChartRespMap map[string]*ChartRepo

func LoadChartRepo(chart []*ChartRepo) {
	ChartRespMap = make(map[string]*ChartRepo)
	if chart == nil || len(chart) == 0 {
		return
	}
	for _, item := range chart {
		ChartRespMap[item.Name] = item
	}
}

func GetChartRepoByName(name string) (*ChartRepo, error) {
	ChartResp, ok := ChartRespMap[name]
	if !ok {
		return nil, errors.New("chart not exist")
	}
	return ChartResp, nil
}

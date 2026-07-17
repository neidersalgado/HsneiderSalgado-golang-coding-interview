package app

import (
	"encoding/json"
	"errors"
	"log"

	"github.com/go-resty/resty/v2"
	"github.com/spf13/viper"
)

const (
	baseUrl = "https://api.ers.usda.gov/data"

	statesUri = "/arms/state"

	reporsUri = "/arms/report"
)

func FetchStates() (StatesResponse, error) {
	resp, err := getBaseRequest().Get(statesUri)
	if err != nil {
		return StatesResponse{}, err
	}
	if resp.IsError() {
		return StatesResponse{}, errors.New(resp.String())
	}

	var statesData StatesResponse
	err = json.Unmarshal(resp.Body(), &statesData)
	if err != nil {
		return StatesResponse{}, err
	}

	return statesData, nil
}

// Create a new endpoint to list all reports from the same API’s /arms/report resource
func FetchReports() (ReportResponse, error) {
	resp, err := getBaseRequest().Get(reporsUri)
	if err != nil {
		log.Printf("error to fetch")
		return ReportResponse{}, err
	}

	if resp.IsError() {
		return ReportResponse{}, errors.New(resp.String())
	}

	var rd ReportResponse
	err = json.Unmarshal(resp.Body(), &rd)
	if err != nil {
		return ReportResponse{}, err
	}

	return rd, nil
}

func getBaseRequest() *resty.Request {
	req := resty.New().SetHostURL(baseUrl).R()

	req.SetHeader("Accept", "application/json")
	req.SetError(DefaultError{"An error occurred"})

	req.SetQueryParams(map[string]string{
		"api_key": viper.GetString("api-key"),
	})
	return req
}

type DefaultError struct {
	Message string
}

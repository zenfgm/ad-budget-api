package httpapi

import "adbudget/internal/budget"

type campaignInput struct {
	Name   string `json:"name"`
	Budget int64  `json:"budget"`
}
type campaignOutput struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Budget int64  `json:"budget"`
}
type problem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func campaignDTO(c budget.Campaign) campaignOutput {
	return campaignOutput{c.ID, c.Name, c.Budget}
}

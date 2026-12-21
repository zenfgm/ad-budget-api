package httpapi

import "adbudget/internal/budget"

type campaignInput struct {
	Name   string `json:"name"`
	Budget int64  `json:"budget"`
}
type campaignOutput struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Budget    int64  `json:"budget"`
	Spent     int64  `json:"spent"`
	Remaining int64  `json:"remaining"`
}
type expenseInput struct {
	Description string `json:"description"`
	Amount      int64  `json:"amount"`
}
type expenseOutput struct {
	ID          int64  `json:"id"`
	CampaignID  int64  `json:"campaign_id"`
	Description string `json:"description"`
	Amount      int64  `json:"amount"`
}
type problem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func campaignDTO(c budget.Campaign) campaignOutput {
	return campaignOutput{c.ID, c.Name, c.Budget, c.Spent, c.Remaining()}
}
func expenseDTO(e budget.Expense) expenseOutput {
	return expenseOutput{e.ID, e.CampaignID, e.Description, e.Amount}
}

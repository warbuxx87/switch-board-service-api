package switch_board_service_api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
)

type SwitchBoardServiceApi struct {
	UUID            string `json:"uuid" form:"uuid" query:"uuid"`
	AccessToken     string `json:"access_token" form:"access_token" query:"access_token"`
	TempAccessToken string `json:"temp_access_token" form:"temp_access_token" query:"temp_access_token"`
	ServiceUrl      string `json:"data_service_url" form:"data_service_url" query:"data_service_url"`
	accessValidated bool
}

type ServiceApiRequest struct {
	UUID        string `json:"uuid" form:"uuid" query:"uuid"`
	AccessToken string `json:"access_token" form:"access_token" query:"access_token"`
}

type TradePairApiModel struct {
	UUID           string `json:"uuid" form:"uuid" query:"uuid"`
	Name           string `json:"name" form:"name" query:"name"`
	BaseAsset      string `json:"base_asset" form:"base_asset" query:"base_asset"`
	SecondaryAsset string `json:"secondary_asset" form:"secondary_asset" query:"secondary_asset"`
}

type ExchangeApiModel struct {
	UUID            string `json:"uuid" form:"uuid" query:"uuid"`
	Name            string `json:"name" form:"name" query:"name"`
	Authorized      bool   `json:"authorized" form:"authorized" query:"authorized"`
	AccessToken     string `json:"access_token" form:"access_token" query:"access_token"`
	TempAccessToken string `json:"temp_access_token" form:"temp_access_token" query:"temp_access_token"`

	AuthorizedTradePairs []TradePairApiModel `json:"exchange_authorized_trade_pairs" form:"exchange_authorized_trade_pairs" query:"exchange_authorized_trade_pairs"`
}

type AllExchangesApiResponse struct {
	Success      bool               `json:"success" form:"success" query:"success"`
	ErrorMessage string             `json:"error_message" form:"error_message" query:"error_message"`
	Exchanges    []ExchangeApiModel `json:"exchanges" form:"exchanges" query:"exchanges"`
}

type AllTradePairsApiResponse struct {
	Success      bool                `json:"success" form:"success" query:"success"`
	ErrorMessage string              `json:"error_message" form:"error_message" query:"error_message"`
	TradePairs   []TradePairApiModel `json:"trade_pairs" form:"trade_pairs" query:"trade_pairs"`
}

type ExchangeInfoApiResponse struct {
	Success      bool             `json:"success" form:"success" query:"success"`
	ErrorMessage string           `json:"error_message" form:"error_message" query:"error_message"`
	Exchange     ExchangeApiModel `json:"exchange" form:"exchange" query:"exchange"`
}

type SuccessFailureApiResponse struct {
	Success      bool   `json:"success" form:"success" query:"success"`
	ErrorMessage string `json:"error_message" form:"error_message" query:"error_message"`
}

// @title Alkemi - Switch Board Service API
// @version 1.0
// @description This service manages the authorization for exchanges and trade pairs

// @contact.name Alkemi
// @contact.url https://alkemi.network
// @contact.email dev@alkemi.ai

// @license.name Proprietary
// @license.url

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization

// @host switchboard-api.alkemi.tech
// @BasePath /
func CreateSwitchBoardServiceApi(serviceUrl string, uuid string, accessToken string) *SwitchBoardServiceApi {

	return &SwitchBoardServiceApi{
		ServiceUrl:      serviceUrl,
		UUID:            uuid,
		AccessToken:     accessToken,
		accessValidated: false,
	}
}

// Validate Access Credentials for Exchanges and Services godoc
// @Summary Validates exchanges and service credentials
// @Description Validates exchanges and service credentials
// @Accept  json
// @Produce  json
// @Tags Public
// @Param exchangeAccessCredentialForm body SwitchBoardServiceApi true "Exchange Access Credentials"
// @Success 200 {object} SuccessFailureApiResponse ""
// @Failure 200 {object} SuccessFailureApiResponse ""
// @Router /v1/validate_access [post]
func (switchBoardServiceApi *SwitchBoardServiceApi) ValidateAccess() (*SuccessFailureApiResponse, error) {

	validateAccessRequest := ServiceApiRequest{
		UUID:        switchBoardServiceApi.UUID,
		AccessToken: switchBoardServiceApi.AccessToken,
	}

	validateAccessRequestModel, validateAccessRequestModelError := json.Marshal(validateAccessRequest)

	if validateAccessRequestModelError != nil {
		return nil, validateAccessRequestModelError
	}

	validateAccessRequestResponse, validateAccessRequestResponseError := http.Post(switchBoardServiceApi.ServiceUrl+"/v1/validate_access",
		"application/json", bytes.NewBuffer(validateAccessRequestModel))

	if validateAccessRequestResponseError != nil {
		return nil, validateAccessRequestResponseError
	}

	defer func() {
		closeError := validateAccessRequestResponse.Body.Close()

		if closeError != nil {

		}
	}()

	var successFailureApiResponse SuccessFailureApiResponse

	decodeError := json.NewDecoder(validateAccessRequestResponse.Body).Decode(&successFailureApiResponse)

	if decodeError != nil {
		return nil, decodeError
	}
	switchBoardServiceApi.accessValidated = true
	return &successFailureApiResponse, nil
}

// Generate New Temp Token godoc
// @Summary Generate a new temp token for a exchange
// @Description Generate a new temp token for a exchange
// @Accept  json
// @Produce  json
// @Tags Public
// @Param exchangeAccessCredentialsForm body AccessCredentialsForm true "Exchange Access Credentials"
// @Success 200 {object} ExchangeInfoApiResponse ""
// @Failure 200 {object} ExchangeInfoApiResponse ""
// @Router /v1/generate_new_temp_token [post]
func (switchBoardServiceApi *SwitchBoardServiceApi) RequestTempToken() (*ExchangeInfoApiResponse, error) {
	if !switchBoardServiceApi.accessValidated {
		return nil, errors.New("access has not been validated")
	}
	validateAccessRequest := ServiceApiRequest{
		UUID:        switchBoardServiceApi.UUID,
		AccessToken: switchBoardServiceApi.AccessToken,
	}

	validateAccessRequestModel, validateAccessRequestModelError := json.Marshal(validateAccessRequest)

	if validateAccessRequestModelError != nil {
		return nil, validateAccessRequestModelError
	}

	validateAccessRequestResponse, validateAccessRequestResponseError := http.Post(switchBoardServiceApi.ServiceUrl+"/v1/generate_new_temp_token",
		"application/json", bytes.NewBuffer(validateAccessRequestModel))

	if validateAccessRequestResponseError != nil {
		return nil, validateAccessRequestResponseError
	}

	defer func() {
		closeError := validateAccessRequestResponse.Body.Close()

		if closeError != nil {

		}
	}()

	var exchangeInfoApiResponse ExchangeInfoApiResponse

	decodeError := json.NewDecoder(validateAccessRequestResponse.Body).Decode(&exchangeInfoApiResponse)

	if decodeError != nil {
		return nil, decodeError
	}

	switchBoardServiceApi.TempAccessToken = exchangeInfoApiResponse.Exchange.TempAccessToken

	return &exchangeInfoApiResponse, nil
}

// Revoke Temp Token godoc
// @Summary Revokes an exchanges temp access token
// @Description Revokes an exchanges temp access token
// @Accept  json
// @Produce  json
// @Tags Public
// @Param exchangeAccessCredentialsForm body AccessCredentialsForm true "Exchange Access Credentials"
// @Success 200 {object} SuccessFailureApiResponse ""
// @Failure 200 {object} SuccessFailureApiResponse ""
// @Router /v1/revoke_temp_access_token [post]
func (switchBoardServiceApi *SwitchBoardServiceApi) RevokeTempToken() (*SuccessFailureApiResponse, error) {
	if !switchBoardServiceApi.accessValidated {
		return nil, errors.New("access has not been validated")
	}
	validateAccessRequest := ServiceApiRequest{
		UUID:        switchBoardServiceApi.UUID,
		AccessToken: switchBoardServiceApi.AccessToken,
	}

	validateAccessRequestModel, validateAccessRequestModelError := json.Marshal(validateAccessRequest)

	if validateAccessRequestModelError != nil {
		return nil, validateAccessRequestModelError
	}

	validateAccessRequestResponse, validateAccessRequestResponseError := http.Post(switchBoardServiceApi.ServiceUrl+"/v1/revoke_temp_access_token",
		"application/json", bytes.NewBuffer(validateAccessRequestModel))

	if validateAccessRequestResponseError != nil {
		return nil, validateAccessRequestResponseError
	}

	defer func() {
		closeError := validateAccessRequestResponse.Body.Close()

		if closeError != nil {

		}
	}()

	var successFailureApiResponse SuccessFailureApiResponse

	decodeError := json.NewDecoder(validateAccessRequestResponse.Body).Decode(&successFailureApiResponse)

	if decodeError != nil {
		return nil, decodeError
	}

	return &successFailureApiResponse, nil
}

// Retrieve Exchange Info By Exchange Temp Token Entries godoc
// @Summary Retrieve exchange info by temp token .
// @Description Retrieves all exchanges and exchange information
// @Accept  json
// @Produce  json
// @Tags Exchange
// @Param exchangeAccessCredentialsForm body forms.AccessCredentialsForm true "Exchange Access Credentials"
// @Success 200 {object} responses.ExchangeInfoResponse ""
// @Failure 200 {object} responses.ExchangeInfoResponse ""
// @Router /v1/action/retrieve_exchange_by_temp_token [post]
func (switchBoardServiceApi *SwitchBoardServiceApi) RequestExchangeInfo() (*ExchangeInfoApiResponse, error) {
	if !switchBoardServiceApi.accessValidated {
		return nil, errors.New("access has not been validated")
	}
	validateAccessRequest := ServiceApiRequest{
		UUID:        switchBoardServiceApi.UUID,
		AccessToken: switchBoardServiceApi.TempAccessToken,
	}

	validateAccessRequestModel, validateAccessRequestModelError := json.Marshal(validateAccessRequest)

	if validateAccessRequestModelError != nil {
		return nil, validateAccessRequestModelError
	}

	validateAccessRequestResponse, validateAccessRequestResponseError := http.Post(switchBoardServiceApi.ServiceUrl+"/v1/retrieve_exchange_by_temp_token",
		"application/json", bytes.NewBuffer(validateAccessRequestModel))

	if validateAccessRequestResponseError != nil {
		return nil, validateAccessRequestResponseError
	}

	defer func() {
		closeError := validateAccessRequestResponse.Body.Close()

		if closeError != nil {

		}
	}()

	var exchangeInfoApiResponse ExchangeInfoApiResponse

	decodeError := json.NewDecoder(validateAccessRequestResponse.Body).Decode(&exchangeInfoApiResponse)

	if decodeError != nil {
		return nil, decodeError
	}

	switchBoardServiceApi.TempAccessToken = exchangeInfoApiResponse.Exchange.TempAccessToken

	return &exchangeInfoApiResponse, nil
}

// Retrieve All Exchange Entries godoc
// @Summary Retrieve all exchanges .
// @Description Retrieves all exchanges and exchange information
// @Accept  json
// @Produce  json
// @Tags Exchange
// @Param Authorization header string true "Authentication header"
// @Success 200 {object} responses.AllExchangesResponse ""
// @Failure 200 {object} responses.AllExchangesResponse ""
// @Router /v1/action/retrieve_all_exchanges [get]
func (switchBoardServiceApi *SwitchBoardServiceApi) ServiceRetrieveAllExchanges() (*AllExchangesApiResponse, error) {
	if !switchBoardServiceApi.accessValidated {
		return nil, errors.New("access has not been validated")
	}
	allExchangesApiRequest := ServiceApiRequest{
		UUID:        switchBoardServiceApi.UUID,
		AccessToken: switchBoardServiceApi.AccessToken,
	}

	allExchangesApiRequestModel, allExchangesApiRequestError := json.Marshal(allExchangesApiRequest)

	if allExchangesApiRequestError != nil {
		return nil, allExchangesApiRequestError
	}

	allExchangesRequestResponse, allExchangesRequestResponseError := http.Post(switchBoardServiceApi.ServiceUrl+"/v1/service/service_retrieve_all_exchanges",
		"application/json", bytes.NewBuffer(allExchangesApiRequestModel))

	if allExchangesRequestResponseError != nil {
		return nil, allExchangesRequestResponseError
	}

	defer func() {
		closeError := allExchangesRequestResponse.Body.Close()

		if closeError != nil {

		}
	}()

	var allExchangesApiResponse AllExchangesApiResponse

	decodeError := json.NewDecoder(allExchangesRequestResponse.Body).Decode(&allExchangesApiResponse)

	if decodeError != nil {
		return nil, decodeError
	}

	return &allExchangesApiResponse, nil
}

// Retrieve All Trade Pair Entries godoc
// @Summary Retrieve all trade pairs .
// @Description Retrieves all trade pair entries
// @Accept  json
// @Produce  json
// @Tags TradePair
// @Param Authorization header string true "Authentication header"
// @Success 200 {object} responses.AllTradePairsResponse ""
// @Failure 200 {object} responses.AllTradePairsResponse ""
// @Router /v1/action/retrieve_all_trade_pairs [get]
func (switchBoardServiceApi *SwitchBoardServiceApi) ServiceRetrieveAllTradePairs() (*AllTradePairsApiResponse, error) {
	if !switchBoardServiceApi.accessValidated {
		return nil, errors.New("access has not been validated")
	}
	allExchangesApiRequest := ServiceApiRequest{
		UUID:        switchBoardServiceApi.UUID,
		AccessToken: switchBoardServiceApi.AccessToken,
	}

	allExchangesApiRequestModel, allExchangesApiRequestError := json.Marshal(allExchangesApiRequest)

	if allExchangesApiRequestError != nil {
		return nil, allExchangesApiRequestError
	}

	allExchangesRequestResponse, allExchangesRequestResponseError := http.Post(switchBoardServiceApi.ServiceUrl+"/v1/service/service_retrieve_all_trade_pairs",
		"application/json", bytes.NewBuffer(allExchangesApiRequestModel))

	if allExchangesRequestResponseError != nil {
		return nil, allExchangesRequestResponseError
	}

	defer func() {
		closeError := allExchangesRequestResponse.Body.Close()

		if closeError != nil {

		}
	}()

	var allTradePairsApiResponse AllTradePairsApiResponse

	decodeError := json.NewDecoder(allExchangesRequestResponse.Body).Decode(&allTradePairsApiResponse)

	if decodeError != nil {
		return nil, decodeError
	}

	return &allTradePairsApiResponse, nil
}

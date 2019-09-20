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

func CreateSwitchBoardServiceApi(serviceUrl string, uuid string, accessToken string) *SwitchBoardServiceApi {

	return &SwitchBoardServiceApi{
		ServiceUrl:  serviceUrl,
		UUID:        uuid,
		AccessToken: accessToken,
		accessValidated: false,
	}
}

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

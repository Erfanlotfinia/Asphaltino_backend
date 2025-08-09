package data

import "asphaltino_api/internal/models"

// ToCreateDataInput converts models.DataInput to domain CreateDataInput
func ToCreateDataInput(input models.DataInput) *CreateDataInput {
	return &CreateDataInput{
		DeviceUUID:         input.DeviceUUID,
		WindSpeed:          input.WindSpeed,
		Icing:              input.Icing,
		AirHumidity:        input.AirHumidity,
		AirTemperature:     input.AirTemperature,
		AsphaltTemperature: input.AsphaltTemperature,
		BatteryLevel:       input.BatteryLevel,
		SignalStrength:     input.SignalStrength,
		Latitude:           input.Latitude,
		Longitude:          input.Longitude,
		OtherData:          input.OtherData,
	}
}

// ToCreateDataInputSlice converts slice of models.DataInput to domain CreateDataInput
func ToCreateDataInputSlice(inputs []models.DataInput) []*CreateDataInput {
	result := make([]*CreateDataInput, len(inputs))
	for i, input := range inputs {
		result[i] = ToCreateDataInput(input)
	}
	return result
}

// ToQueryOptions converts models.DataQueryOptions to domain QueryOptions
func ToQueryOptions(options *models.DataQueryOptions) *QueryOptions {
	if options == nil {
		return &QueryOptions{
			Limit:     100,
			Offset:    0,
			OrderBy:   "timestamp",
			OrderDesc: true,
		}
	}

	return &QueryOptions{
		Limit:     options.Limit,
		Offset:    options.Offset,
		OrderBy:   options.OrderBy,
		OrderDesc: options.OrderDesc,
		StartTime: options.StartTime,
		EndTime:   options.EndTime,
	}
}

// FromBulkCreateResponse converts domain response to models response
func FromBulkCreateResponse(response *BulkCreateResponse) *models.BulkCreateResponse {
	errs := make([]string, len(response.Errors))
	for i, err := range response.Errors {
		errs[i] = err.Error()
	}
	return &models.BulkCreateResponse{
		Data:         response.Data,
		SuccessCount: response.SuccessCount,
		Errors:       errs,
	}
}

// FromListResponse converts domain response to models response
func FromListResponse(response *ListResponse) *models.DataListResponse {
	return &models.DataListResponse{
		Data:    response.Data,
		Total:   response.Total,
		Limit:   response.Limit,
		Offset:  response.Offset,
		HasMore: response.HasMore,
	}
}

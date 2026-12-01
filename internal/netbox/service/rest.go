package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"

	"github.com/bl4ko/netbox-ssot/internal/constants"
	"github.com/bl4ko/netbox-ssot/internal/netbox/mapper"
	"github.com/bl4ko/netbox-ssot/internal/netbox/objects"
	"github.com/bl4ko/netbox-ssot/internal/utils"
)

type VersionResponse struct {
	NetboxVersion string `json:"netbox-version"`
}

type Response[T any] struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []T     `json:"results"`
}

func GetVersion(ctx context.Context, netboxClient *NetboxClient) (string, error) {
	var versionResponse VersionResponse
	netboxClient.Logger.Debugf(ctx, "Getting netbox's version")
	response, err := netboxClient.doRequest(http.MethodGet, "/api/status", nil)
	if err != nil {
		return "", err
	}
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code %d: %s", response.StatusCode, response.Body)
	}

	err = json.Unmarshal(response.Body, &versionResponse)
	if err != nil {
		return "", fmt.Errorf("error unmarshalling body: %s", err)
	}
	return versionResponse.NetboxVersion, nil
}

func GetAll[T any](
	ctx context.Context,
	netboxClient *NetboxClient,
	extraParams string,
) ([]T, error) {
	var allResults []T
	var dummy T
	path := mapper.Type2Path[reflect.TypeOf(dummy)]
	if path == "" {
		return nil, fmt.Errorf("path not found for type %T", dummy)
	}
	limit := 250
	offset := 0

	netboxClient.Logger.Debugf(ctx, "Getting all %T from Netbox", dummy)

	for {
		netboxClient.Logger.Debugf(
			ctx,
			"Getting %T with limit=%d and offset=%d",
			dummy,
			limit,
			offset,
		)
		queryPath := fmt.Sprintf("%s?limit=%d&offset=%d%s", path, limit, offset, extraParams)
		response, err := netboxClient.doRequest(http.MethodGet, queryPath, nil)
		if err != nil {
			return nil, err
		}

		if response.StatusCode != http.StatusOK {
			return nil, fmt.Errorf(
				"unexpected status code %d: %s",
				response.StatusCode,
				response.Body,
			)
		}

		var responseObj Response[T]
		err = json.Unmarshal(response.Body, &responseObj)
		if err != nil {
			return nil, err
		}

		allResults = append(allResults, responseObj.Results...)

		if responseObj.Next == nil {
			break
		}
		offset += limit
	}

	netboxClient.Logger.Debugf(ctx, "Successfully received all %T: %v", dummy, allResults)

	return allResults, nil
}

func Patch[T any](
	ctx context.Context,
	netboxClient *NetboxClient,
	objectID int,
	body map[string]interface{},
) (*T, error) {
	var dummy T
	objectPath := mapper.Type2Path[reflect.TypeOf(dummy)]
	if objectPath == "" {
		return nil, fmt.Errorf("path not found for type %T", dummy)
	}
	if netboxClient.DryRun {
		netboxClient.Logger.Infof(ctx, "[DRY-RUN] Would update %T (ID: %d) with: %v", dummy, objectID, body)
		var result T
		setFakeID(&result, objectID)
		return &result, nil
	}

	path := fmt.Sprintf("%s%d/", objectPath, objectID)
	netboxClient.Logger.Debugf(
		ctx,
		"Patching %T with path %s with data: %v",
		dummy,
		path,
		body,
	)

	requestBody, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	requestBodyBuffer := bytes.NewBuffer(requestBody)
	response, err := netboxClient.doRequest(http.MethodPatch, path, requestBodyBuffer)
	if err != nil {
		return nil, err
	}

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d: %s", response.StatusCode, response.Body)
	}

	var objectResponse T
	err = json.Unmarshal(response.Body, &objectResponse)
	if err != nil {
		return nil, err
	}

	netboxClient.Logger.Debugf(ctx, "Successfully patched %T: %v", dummy, objectResponse)
	return &objectResponse, nil
}

func Create[T any](ctx context.Context, netboxClient *NetboxClient, object *T) (*T, error) {
	var dummy T
	objectPath := mapper.Type2Path[reflect.TypeOf(dummy)]
	if objectPath == "" {
		return nil, fmt.Errorf("path not found for type %T", dummy)
	}

	if netboxClient.DryRun {
		netboxClient.Logger.Infof(ctx, "[DRY-RUN] Would create %T at %s", dummy, objectPath)
		setFakeID(object, netboxClient.generateFakeID())
		return object, nil
	}

	netboxClient.Logger.Debugf(
		ctx,
		"Creating %T with path %s with data: %v",
		dummy,
		objectPath,
		object,
	)
	requestBody, err := utils.NetboxJSONMarshal(object)
	if err != nil {
		return nil, err
	}

	requestBodyBuffer := bytes.NewBuffer(requestBody)
	response, err := netboxClient.doRequest(http.MethodPost, string(objectPath), requestBodyBuffer)
	if err != nil {
		return nil, err
	}

	if response.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("unexpected status code: %d: %s", response.StatusCode, response.Body)
	}

	var objectResponse T
	err = json.Unmarshal(response.Body, &objectResponse)
	if err != nil {
		return nil, err
	}

	netboxClient.Logger.Debugf(ctx, "Successfully created %T: %v", dummy, objectResponse)
	return &objectResponse, nil
}

func setFakeID(object any, id int) {
	v := reflect.ValueOf(object)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return
	}
	if nb := v.FieldByName("NetboxObject"); nb.IsValid() && nb.CanSet() {
		if idField := nb.FieldByName("ID"); idField.IsValid() && idField.CanSet() {
			idField.SetInt(int64(id))
			return
		}
	}
	if idField := v.FieldByName("ID"); idField.IsValid() && idField.CanSet() {
		idField.SetInt(int64(id))
	}
}

func (api *NetboxClient) BulkDeleteObjects(
	ctx context.Context,
	objectPath constants.APIPath,
	idSet map[int]bool,
) error {
	if api.DryRun {
		api.Logger.Infof(ctx, "[DRY-RUN] Would bulk delete %d objects at %s", len(idSet), objectPath)
		return nil
	}

	const pageSize = 50

	ids := make([]int, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}

	for i := 0; i < len(ids); i += pageSize {
		api.Logger.Debugf(
			ctx,
			"Deleting %s with pagesize=%d and offset=%d",
			objectPath,
			pageSize,
			i,
		)
		end := i + pageSize
		if end > len(ids) {
			end = len(ids)
		}

		netboxFormatIDs := make([]map[string]int, 0, end-i)
		for _, id := range ids[i:end] {
			netboxFormatIDs = append(netboxFormatIDs, map[string]int{"id": id})
		}

		requestBody, err := json.Marshal(netboxFormatIDs)
		if err != nil {
			return err
		}

		requestBodyBuffer := bytes.NewBuffer(requestBody)
		response, err := api.doRequest(http.MethodDelete, string(objectPath), requestBodyBuffer)
		if err != nil {
			return err
		}

		if response.StatusCode != http.StatusNoContent {
			return fmt.Errorf("unexpected status code: %d: %s", response.StatusCode, response.Body)
		}
	}
	api.Logger.Debugf(ctx, "Successfully deleted all objects of path %s", objectPath)

	return nil
}

func (api *NetboxClient) DeleteObject(ctx context.Context, idItem objects.IDItem) error {
	if api.DryRun {
		api.Logger.Infof(ctx, "[DRY-RUN] Would delete %T (ID: %d) at %s", idItem, idItem.GetID(), idItem.GetAPIPath())
		return nil
	}

	id := idItem.GetID()
	objectPath := idItem.GetAPIPath()
	api.Logger.Debugf(ctx, "Deleting object with id %d on route %s", id, objectPath)

	response, err := api.doRequest(http.MethodDelete, fmt.Sprintf("%s%d/", objectPath, id), nil)
	if err != nil {
		return err
	}

	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("unexpected status code: %d: %s", response.StatusCode, response.Body)
	}
	return nil
}

package api

import (
	"anagrams/internal/model"
	mocks "anagrams/mocks/pkg/api"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestService_Group(t *testing.T) {
	type fields struct {
		service func(ctrl *gomock.Controller) *mocks.MockAnagramsResourse
	}
	type args struct {
		w *httptest.ResponseRecorder
		r *http.Request
	}

	taskID := "55e56331-9054-4f5b-85ad-0cdcba1815b9"
	taskIDEmpty := ""
	taskIDFiled := "fdsg333"
	result := [][]string{
		{"рок"},
		{"ток", "кот"},
		{"рост", "торс"},
		{"Кто", "Кот"},
		{"фывап"},
	}
	group := &model.AnagramTask{
		TaskID:           taskID,
		Status:           model.StatusCompleted,
		Result:           result,
		ProcessingTimeMs: 4,
		GroupsCount:      5,
	}
	errIDParam := fmt.Errorf("missing id param")
	errNotFound := fmt.Errorf("group with id = '%s' not found", taskIDFiled)

	resultSuccess := "{\"result\":{\"task_id\":\"55e56331-9054-4f5b-85ad-0cdcba1815b9\",\"status\":\"completed\",\"result\":[[\"рок\"],[\"ток\",\"кот\"],[\"рост\",\"торс\"],[\"Кто\",\"Кот\"],[\"фывап\"]],\"processing_time_ms\":4,\"groups_count\":5},\"errors\":null}\n"
	resultFailedIDParam := "{\"result\":null,\"errors\":[\"" + errIDParam.Error() + "\"]}\n"
	resultFailedNotFound := "{\"result\":null,\"errors\":[\"" + errNotFound.Error() + "\"]}\n"

	tests := []struct {
		name       string
		fields     fields
		args       args
		wantCode   int
		wantResult string
	}{
		{
			name: "success: group anagrams received",
			fields: fields{
				service: func(ctrl *gomock.Controller) *mocks.MockAnagramsResourse {
					mock := mocks.NewMockAnagramsResourse(ctrl)
					mock.EXPECT().GetAnagramTask(taskID).Return(group, nil)
					return mock
				},
			},
			args: args{
				httptest.NewRecorder(),
				request(taskID),
			},
			wantCode:   http.StatusOK,
			wantResult: resultSuccess,
		},
		{
			name: "missing id param",
			fields: fields{
				service: func(ctrl *gomock.Controller) *mocks.MockAnagramsResourse {
					return mocks.NewMockAnagramsResourse(ctrl)
				},
			},
			args: args{
				httptest.NewRecorder(),
				request(taskIDEmpty),
			},
			wantCode:   http.StatusBadRequest,
			wantResult: resultFailedIDParam,
		},
		{
			name: "group not found",
			fields: fields{
				service: func(ctrl *gomock.Controller) *mocks.MockAnagramsResourse {
					mock := mocks.NewMockAnagramsResourse(ctrl)
					mock.EXPECT().GetAnagramTask(taskIDFiled).Return(nil, errNotFound)
					return mock
				},
			},
			args: args{
				httptest.NewRecorder(),
				request(taskIDFiled),
			},
			wantCode:   http.StatusBadRequest,
			wantResult: resultFailedNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			s := Service{
				service: tt.fields.service(ctrl),
			}

			s.Group(tt.args.w, tt.args.r)

			assert.Equal(t, tt.wantCode, tt.args.w.Code, "status code should be setted")
			assert.Equal(t, tt.wantResult, tt.args.w.Body.String(), "result should be setted")
		})
	}
}

func request(taskID string) *http.Request {
	testUrl := "/api/v1/anagrams/groups/55e56331-9054-4f5b-85ad-0cdcba1815b9"

	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("id", taskID)
	request := httptest.NewRequest(http.MethodGet, testUrl, nil)
	request = request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, routeCtx))

	return request
}

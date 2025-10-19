package service

import (
	"anagrams/internal/model"
	mocks "anagrams/mocks/contract"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestAnagramsService_GetAnagramTask(t *testing.T) {
	type fields struct {
		cache   func(ctrl *gomock.Controller) *mocks.MockCacheService
		storage func(ctrl *gomock.Controller) *mocks.MockStorageService
	}
	type args struct {
		id string
	}

	id := "55e56331-9054-4f5b-85ad-0cdcba1815b9"
	idFailed := "idFailed"
	result := [][]string{
		{"рок"},
		{"ток", "кот"},
		{"рост", "торс"},
		{"Кто", "Кот"},
		{"фывап"},
	}
	anagramTask := &model.AnagramTask{
		TaskID:           id,
		Status:           model.StatusCompleted,
		Result:           result,
		ProcessingTimeMs: 3,
		GroupsCount:      5,
	}
	errNotFound := errors.New("task not found")

	tests := []struct {
		name           string
		fields         fields
		args           args
		want           *model.AnagramTask
		wantErr        bool
		wantErrMessage error
	}{
		{
			name: "success: anagrams task received from cache",
			fields: fields{
				cache: func(ctrl *gomock.Controller) *mocks.MockCacheService {
					mock := mocks.NewMockCacheService(ctrl)
					mock.EXPECT().Get(id).Return(anagramTask, true)
					return mock
				},
				storage: func(ctrl *gomock.Controller) *mocks.MockStorageService {
					return mocks.NewMockStorageService(ctrl)
				},
			},
			args: args{
				id: id,
			},
			want:           anagramTask,
			wantErr:        false,
			wantErrMessage: nil,
		},
		{
			name: "success: anagrams task received from store",
			fields: fields{
				cache: func(ctrl *gomock.Controller) *mocks.MockCacheService {
					mock := mocks.NewMockCacheService(ctrl)
					mock.EXPECT().Get(id).Return(nil, false)
					mock.EXPECT().Set(id, anagramTask)
					return mock
				},
				storage: func(ctrl *gomock.Controller) *mocks.MockStorageService {
					mock := mocks.NewMockStorageService(ctrl)
					mock.EXPECT().GetTask(id).Return(anagramTask, nil)
					return mock
				},
			},
			args: args{
				id: id,
			},
			want:           anagramTask,
			wantErr:        false,
			wantErrMessage: nil,
		},
		{
			name: "failed: anagrams task not received",
			fields: fields{
				cache: func(ctrl *gomock.Controller) *mocks.MockCacheService {
					mock := mocks.NewMockCacheService(ctrl)
					mock.EXPECT().Get(idFailed).Return(nil, false)
					return mock
				},
				storage: func(ctrl *gomock.Controller) *mocks.MockStorageService {
					mock := mocks.NewMockStorageService(ctrl)
					mock.EXPECT().GetTask(idFailed).Return(nil, errNotFound)
					return mock
				},
			},
			args: args{
				id: idFailed,
			},
			want:           nil,
			wantErr:        true,
			wantErrMessage: errNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			as := AnagramsService{
				cache:   tt.fields.cache(ctrl),
				storage: tt.fields.storage(ctrl),
			}

			got, err := as.GetAnagramTask(tt.args.id)

			if tt.wantErr {
				assert.Equal(t, tt.wantErrMessage, err, "GetAnagramTask wantErr = %v, want %v", err, tt.wantErrMessage)
				return
			}

			assert.NoErrorf(t, err, "GetAnagramTask want nil err")
			assert.EqualValues(t, tt.want, got, "GetAnagramTask = %v, want %v", got, tt.want)
		})
	}
}

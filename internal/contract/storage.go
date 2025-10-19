//go:generate mockgen -source=storage.go -destination=../../mocks/internal/contract/storage.go -package=mocks
package contract

import "anagrams/internal/model"

type StorageService interface {
	SaveTask(task *model.AnagramTask)
	GetTask(id string) (*model.AnagramTask, error)
}

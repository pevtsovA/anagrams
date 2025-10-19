//go:generate mockgen -source=cache.go -destination=../../mocks/internal/contract/cache.go -package=mocks
package contract

import "anagrams/internal/model"

type CacheService interface {
	Get(key string) (*model.AnagramTask, bool)
	Set(key string, value *model.AnagramTask)
	Clear()
}

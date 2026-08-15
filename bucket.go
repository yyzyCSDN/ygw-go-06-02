package rollout

import "hash/fnv"

func Bucket(flagKey, userID string) int {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(flagKey))
	_, _ = hash.Write([]byte{0})
	_, _ = hash.Write([]byte(userID))
	return int(hash.Sum32() % 10000)
}

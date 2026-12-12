package service

func pageOf[T any](items []T, limit, offset int) []T {
	start := min(offset, len(items))
	end := min(start+limit, len(items))

	return items[start:end]
}

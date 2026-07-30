package singleinstance

func Acquire(name string) (release func(), ok bool) {
	return acquire(name)
}

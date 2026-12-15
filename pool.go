// TODO
// 1. backend connection lifecycle (admission, release)
// 2. health monitoring of backends

package main

type BackendRegister struct {
	backendAddresses []string
	lastUsedIndex    int
}

func Acquire(backendRegister *BackendRegister) string {
	if len(backendRegister.backendAddresses) == 0 {
		return ""
	}

	backendRegister.lastUsedIndex = (backendRegister.lastUsedIndex + 1) % len(backendRegister.backendAddresses)
	return backendRegister.backendAddresses[backendRegister.lastUsedIndex]
}

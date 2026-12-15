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

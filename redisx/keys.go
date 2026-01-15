package redisx

func KState(g string) string    { return "game:" + g + ":state" }
func KMoves(g string) string    { return "game:" + g + ":moves" }
func KUpdates(g string) string  { return "game:" + g + ":updates" }
func KPresence(g string) string { return "game:" + g + ":presence" }
func KMessages(g string) string { return "game:" + g + ":messages" }

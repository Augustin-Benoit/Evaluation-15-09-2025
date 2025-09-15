package main

func ConcatParams(args []string) string {
	if len(args) == 0 {
		return ""
	}
	resultat := args[0]
	for i := 1; i < len(args); i++ {
		resultat += "\n" + args[i]
	}
	return resultat
}

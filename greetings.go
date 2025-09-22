package greetings

import ("fmt"
		"errors"
		"math/rand"
)


func Hello(name string) (string, error){

	
	if name == ""{
		return "", errors.New("error vacio")
	}
	message := fmt.Sprintf(nombres(), name)
	return message, nil
}

func Hellos(names []string)(map[string]string, error){
	messages := make(map[string]string)
	for _, name := range names{
		message, err := Hello(name)
		if err != nil{
			return nil, err
		}
		messages[name] = message
	}
	return messages, nil
}


func nombres()string{
	saludos := []string{"Hola, %v! Bienvenido", "Hey, bienvenido a nuestro hogar %v", "Pero que sorpresa %v, no te esperabamos verte aqui"}

	return saludos[rand.Intn(len(saludos))]
}
package input

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"strconv"
)

type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

var scanner = bufio.NewScanner(os.Stdin)

func getLine(prompt string) (string, error) {
	fmt.Print(prompt)

	if scanner.Scan() {
		return scanner.Text(), nil
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return "", fmt.Errorf("failed to read line")
}

func GetLine[T Number | string](prompt string) (T, error) {
	var output T

	result, err := getLine(prompt)
	if err != nil {
		return output, err
	}

	switch reflect.TypeOf(output).Kind() {
	case reflect.String:
		return any(result).(T), nil

	case reflect.Uint, reflect.Uint8, reflect.Uint16,
		reflect.Uint32, reflect.Uint64:
		value, err := strconv.ParseUint(result, 10, reflect.TypeOf(output).Bits())

		if err != nil {
			return output, err
		}

		returnValue := reflect.New(reflect.TypeOf(output)).Elem()
		returnValue.SetUint(value)
		return returnValue.Interface().(T), nil

	case reflect.Int, reflect.Int8, reflect.Int16,
		reflect.Int32, reflect.Int64:

		value, err := strconv.ParseInt(
			result, 10, reflect.TypeOf(output).Bits(),
		)

		if err != nil {
			return output, err
		}

		returnValue := reflect.New(reflect.TypeOf(output)).Elem()
		returnValue.SetInt(value)
		return returnValue.Interface().(T), nil

	case reflect.Float32, reflect.Float64:
		value, err := strconv.ParseFloat(
			result, reflect.TypeOf(output).Bits(),
		)

		if err != nil {
			return output, err
		}

		returnValue := reflect.New(reflect.TypeOf(output)).Elem()
		returnValue.SetFloat(value)
		return returnValue.Interface().(T), nil
	}

	return output, fmt.Errorf("unsupported type")
}

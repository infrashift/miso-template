// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package template

import (
	"errors"
	"fmt"
	"math"
	"reflect"
)

// errTooLarge is the error for an unsigned number that is larger than the
// maximum of int64.
var errTooLarge = errors.New("the number is too large") // semscope: allow(NASA-P10-06) a sentinel error

// errDivideByZero is the error for a whole number that a template divides by zero.
var errDivideByZero = errors.New("division by zero") // semscope: allow(NASA-P10-06) a sentinel error

// readNumber gives a number as int64, uint64 or float64.
func readNumber(value any) (any, error) {
	v := reflect.ValueOf(value)
	switch {
	case v.CanInt():
		return v.Int(), nil
	case v.CanUint():
		return v.Uint(), nil
	case v.CanFloat():
		return v.Float(), nil
	}
	return nil, fmt.Errorf("%q (%T) is not a number", fmt.Sprint(value), value)
}

// readNumbers reads the two arguments of the function with the given name. A
// template gives the second operand first: subtract 1 3 is 3 - 1.
func readNumbers(name string, second, first any) (a, b any, err error) {
	if a, err = readNumber(first); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", name, err)
	}
	if b, err = readNumber(second); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", name, err)
	}
	return a, b, nil
}

// toFloat changes the result of readNumber to float64.
func toFloat(number any) float64 {
	switch n := number.(type) {
	case int64:
		return float64(n)
	case uint64:
		return float64(n)
	case float64:
		return n
	}
	return math.NaN()
}

// toInt changes the result of readNumber to int64.
func toInt(number any) (int64, error) {
	switch n := number.(type) {
	case int64:
		return n, nil
	case uint64:
		if n <= math.MaxInt64 {
			return int64(n), nil
		}
		return 0, errTooLarge
	}
	return 0, fmt.Errorf("%v is not a whole number", number)
}

// isFloat tells if one of the numbers is a float64.
func isFloat(a, b any) bool {
	_, first := a.(float64)
	_, second := b.(float64)
	return first || second
}

// calculate does one operation. Two unsigned numbers give an unsigned number. A
// float64 gives a float64. Each other pair gives an int64.
func calculate(name string, operator byte, second, first any) (any, error) {
	a, b, err := readNumbers(name, second, first)
	if err != nil {
		return nil, err
	}
	if isFloat(a, b) && operator != '%' {
		return calculateFloat(operator, toFloat(a), toFloat(b)), nil
	}
	var result any
	x, isUint := a.(uint64)
	y, alsoUint := b.(uint64)
	if isUint && alsoUint {
		result, err = calculateWhole(operator, x, y)
	} else {
		result, err = calculateInt(operator, a, b)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return result, nil
}

// calculateFloat does one operation with two numbers of the type float64.
func calculateFloat(operator byte, a, b float64) float64 {
	switch operator {
	case '+':
		return a + b
	case '-':
		return a - b
	case '*':
		return a * b
	case '/':
		return a / b
	}
	return math.NaN()
}

// calculateInt changes the numbers to int64 and does one operation.
func calculateInt(operator byte, a, b any) (int64, error) {
	x, err := toInt(a)
	if err != nil {
		return 0, err
	}
	y, err := toInt(b)
	if err != nil {
		return 0, err
	}
	return calculateWhole(operator, x, y)
}

// calculateWhole does one operation with two whole numbers.
func calculateWhole[T int64 | uint64](operator byte, a, b T) (T, error) {
	switch operator {
	case '+':
		return a + b, nil
	case '-':
		return a - b, nil
	case '*':
		return a * b, nil
	}
	if b == 0 {
		return 0, errDivideByZero
	}
	if operator == '/' {
		return a / b, nil
	}
	return a % b, nil
}

// add is the template function add.
func add(b, a any) (any, error) { return calculate("add", '+', b, a) }

// subtract is the template function subtract.
func subtract(b, a any) (any, error) { return calculate("subtract", '-', b, a) }

// multiply is the template function multiply.
func multiply(b, a any) (any, error) { return calculate("multiply", '*', b, a) }

// divide is the template function divide.
func divide(b, a any) (any, error) { return calculate("divide", '/', b, a) }

// modulo is the template function modulo. It accepts only whole numbers.
func modulo(b, a any) (any, error) { return calculate("modulo", '%', b, a) }

// less tells if a is less than b. A uint64 larger than the maximum of int64 is
// larger than each int64.
func less(a, b any) bool {
	if isFloat(a, b) {
		return toFloat(a) < toFloat(b)
	}
	x, isUint := a.(uint64)
	y, alsoUint := b.(uint64)
	if isUint && alsoUint {
		return x < y
	}
	signed, err := toInt(a)
	if err != nil {
		return false
	}
	other, err := toInt(b)
	return err != nil || signed < other
}

// minimum is the template function minimum.
func minimum(b, a any) (any, error) {
	first, second, err := readNumbers("minimum", b, a)
	if err != nil {
		return nil, err
	}
	if less(first, second) {
		return first, nil
	}
	return second, nil
}

// maximum is the template function maximum.
func maximum(b, a any) (any, error) {
	first, second, err := readNumbers("maximum", b, a)
	if err != nil {
		return nil, err
	}
	if less(second, first) {
		return first, nil
	}
	return second, nil
}

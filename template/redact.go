// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

package template

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	dep "github.com/infrashift/miso-template/dependency"
	"github.com/infrashift/openmiso/api"
)

// redactedText replaces each secret in an error.
const redactedText = "[redacted]"

// minRedactedNumber is the minimum length of a secret that is a number. The text
// of a short number is also in other parts of the error, for example in the
// number of a line.
const minRedactedNumber = 5

// redact removes the secrets of the queries from an error. The result does not
// wrap the error, because the caller could then read the secrets from it.
func redact(used *dep.Set, b *Brain, err error) error {
	var texts []string
	for _, d := range used.List() {
		if data, ok := b.Recall(d); ok {
			texts = appendTexts(texts, secretValues(data))
		}
	}

	// A replacer uses the first pair that matches. So the long texts must be first.
	// If not, a short secret can split a long one, and a part of it stays.
	slices.SortFunc(texts, func(x, y string) int {
		if len(x) != len(y) {
			return len(y) - len(x)
		}
		return strings.Compare(x, y)
	})
	texts = slices.Compact(texts)

	pairs := make([]string, 0, 2*len(texts))
	for _, text := range texts {
		pairs = append(pairs, text, redactedText)
	}
	return errors.New(strings.NewReplacer(pairs...).Replace(err.Error()))
}

// secretValues gives the values in the data of a query that can be a secret.
func secretValues(data any) []any {
	switch typed := data.(type) {
	case *dep.Secret:
		return openBaoValues(typed)
	case dep.PemEncoded:
		values := []any{typed.Key, typed.Cert, typed.CA}
		for _, cert := range typed.CAChain {
			values = append(values, cert)
		}
		return values
	case *api.LeafCert:
		if typed != nil {
			return []any{typed.PrivateKeyPEM, typed.CertPEM}
		}
	}
	return nil
}

// openBaoValues gives the values of a secret. The tokens and the metadata of the
// authentication are not in its data, but a template can read them.
func openBaoValues(secret *dep.Secret) []any {
	if secret == nil {
		return nil
	}
	values := []any{secret.Data}
	if secret.Auth != nil {
		values = append(values, secret.Auth.ClientToken, secret.Auth.Accessor)
		for _, value := range secret.Auth.Metadata {
			values = append(values, value)
		}
	}
	if secret.WrapInfo != nil {
		values = append(values, secret.WrapInfo.Token, secret.WrapInfo.WrappedAccessor)
	}
	return values
}

// appendTexts adds the text of each value and of each value in a map or a list.
// It adds each text of a secret, also a short one.
func appendTexts(texts []string, values []any) []string {
	for len(values) > 0 {
		last := len(values) - 1
		value := values[last]
		values = values[:last]

		switch typed := value.(type) {
		case map[string]any:
			for _, child := range typed {
				values = append(values, child)
			}
		case []any:
			values = append(values, typed...)
		case string:
			texts = appendText(texts, typed)
		case []byte:
			texts = appendText(texts, string(typed))
		case bool, nil:
			// This value is not a secret.
		default:
			if text := fmt.Sprintf("%v", typed); len(text) >= minRedactedNumber {
				texts = appendText(texts, text)
			}
		}
	}
	return texts
}

// appendText adds a text. Many errors contain a text as a Go string. So the
// function also adds the form that a line end and a quote character have there.
func appendText(texts []string, text string) []string {
	if text == "" {
		return texts
	}
	quoted := strconv.Quote(text)
	return append(texts, text, quoted[1:len(quoted)-1])
}

package utils

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"unicode"

	"github.com/bl4ko/netbox-ssot/internal/logger"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

func ValidateRegexRelations(regexRelations []string) error {
	for _, regexRelation := range regexRelations {
		relation := strings.Split(regexRelation, "=")
		if len(relation) != len([]string{"regex", "value"}) {
			return fmt.Errorf(
				"invalid regex relation: %s. Should be of format: regex = value",
				regexRelation,
			)
		}
		regexStr := strings.TrimSpace(relation[0])
		_, err := regexp.Compile(regexStr)
		if err != nil {
			return fmt.Errorf("invalid regex: %s, in relation: %s", regexStr, regexRelation)
		}
	}
	return nil
}

type RegexRelation struct {
	Regex string
	Value string
}

type RegexRelations []RegexRelation

func (r RegexRelations) GetValue(key string) (string, bool) {
	for _, relation := range r {
		if relation.Regex == key {
			return relation.Value, true
		}
	}
	return "", false
}

func ConvertStringsToRegexPairs(input []string) RegexRelations {
	output := make(RegexRelations, 0, len(input))
	for _, s := range input {
		pair := strings.Split(s, "=")
		output = append(output, RegexRelation{
			Regex: strings.TrimSpace(pair[0]),
			Value: strings.TrimSpace(pair[1]),
		})
	}
	return output
}

func MatchStringToValue(input string, relations RegexRelations) (string, error) {
	for _, relation := range relations {
		matched, err := regexp.MatchString(relation.Regex, input)
		if err != nil {
			return "", err
		}
		if matched {
			return relation.Value, nil
		}
	}
	return "", nil
}

func Slugify(name string) string {
	name = strings.TrimSpace(name)
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "-")

	reg := regexp.MustCompile("[^a-z0-9_-]+")
	name = reg.ReplaceAllString(name, "")
	return name
}

func Alphanumeric(name string) string {
	name = strings.TrimSpace(name)
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "_")

	reg := regexp.MustCompile("[^a-z0-9_]+")
	name = reg.ReplaceAllString(name, "")
	return name
}

func FilterInterfaceName(ifaceName string, ifaceFilter string) bool {
	if ifaceFilter == "" {
		return false
	}
	compiledFilter := regexp.MustCompile(ifaceFilter)
	return compiledFilter.MatchString(ifaceName)
}

func ExtractFunctionName(i interface{}) string {
	if reflect.TypeOf(i).Kind() != reflect.Func {
		panic("Argument to extractFunctionName is not a function!")
	}

	fullFuncName := runtime.FuncForPC(reflect.ValueOf(i).Pointer()).Name()
	funcNameParts := strings.Split(fullFuncName, ".")
	funcNameFull := funcNameParts[len(funcNameParts)-1]
	funcNameFull = strings.TrimSuffix(funcNameFull, "-fm")
	return funcNameFull
}

func ExtractFunctionNameWithTrimPrefix(i interface{}, prefix string) string {
	funcNameFull := ExtractFunctionName(i)
	return strings.TrimPrefix(funcNameFull, prefix)
}

func ConvertStringsToPairs(input []string) map[string]string {
	output := make(map[string]string, len(input))
	for _, s := range input {
		pair := strings.Split(s, "=")
		output[strings.TrimSpace(pair[0])] = strings.TrimSpace(pair[1])
	}
	return output
}

type mnSet struct{}

func (mnSet) Contains(r rune) bool {
	return unicode.Is(unicode.Mn, r)
}

func removeDiacritics(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(mnSet{}), norm.NFC)
	result, _, _ := transform.String(t, s)
	return result
}

func MatchNamesWithEmails(
	ctx context.Context,
	names []string,
	emails []string,
	logger *logger.Logger,
) map[string]string {
	normalizedNames := make(map[string]string)
	for _, name := range names {
		normalized := strings.ReplaceAll(strings.ToLower(removeDiacritics(name)), " ", "")
		normalizedNames[normalized] = name
	}

	matches := make(map[string]string)
	for _, email := range emails {
		username := strings.Split(strings.ToLower(email), "@")[0]
		username = strings.ReplaceAll(username, ".", "")
		username = strings.ReplaceAll(username, "_", "")

		if name, exists := normalizedNames[username]; exists {
			matches[name] = email
		} else {
			logger.Debugf(ctx, "No direct match found for email: %s", email)
		}
	}
	return matches
}

func SerializeEmails(emails []string) []string {
	serializedEmails := make([]string, len(emails))
	for i, email := range emails {
		serializedEmails[i] = strings.ToLower(strings.ReplaceAll(email, " ", ""))
	}
	return serializedEmails
}

func SerializeOwner(owner string) string {
	owner = strings.TrimSpace(owner)
	owner = strings.ToLower(owner)
	caser := cases.Title(language.Und)
	owner = caser.String(owner)
	return owner
}

func SerializeOwners(owners []string) []string {
	serializedOwners := make([]string, len(owners))
	for i, owner := range owners {
		serializedOwners[i] = SerializeOwner(owner)
	}
	return serializedOwners
}

func LoadExtraCert(certPath string) (*x509.CertPool, error) {
	rootCAs, err := x509.SystemCertPool()
	if err != nil {
		return nil, fmt.Errorf("system cert pool: %s", err)
	}
	if certPath != "" {
		certFile, err := os.ReadFile(certPath)
		if err != nil {
			return nil, fmt.Errorf("read cert file: %s", err)
		}
		ok := rootCAs.AppendCertsFromPEM((certFile))
		if !ok {
			return nil, fmt.Errorf("failed to append cert from PEM file: %s", certFile)
		}
	}
	return rootCAs, nil
}

func LoadExtraCertInTransportConfig(certPath string) (*http.Transport, error) {
	rootCAs, err := LoadExtraCert(certPath)
	if err != nil {
		return nil, fmt.Errorf("load extra cert: %s", err)
	}
	return &http.Transport{
		TLSClientConfig: &tls.Config{
			RootCAs: rootCAs,
		},
	}, nil
}

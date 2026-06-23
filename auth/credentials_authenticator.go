package auth

import (
	"acoprof/store"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

type CredentialsBasedAuthenticator struct {
	store    store.CredentialsStore
	username string
	password string
}

func NewCredentialsBasedAuthenticator() *CredentialsBasedAuthenticator {
	return &CredentialsBasedAuthenticator{
		store: store.NewMongoCredentialsStore(),
	}
}

func (a *CredentialsBasedAuthenticator) Authenticate(username, password string) (bool, error) {
	a.username = username
	a.password = password

	if err := a.Validate(); err != nil {
		return false, err
	}

	creds, err := a.store.GetCredentialsByUsernameAndPassword(username, password)
	if err != nil {
		return false, err
	}

	return creds != nil, nil
}

func (a *CredentialsBasedAuthenticator) Validate() error {
	usernamePolicy, err := parsePolicy(os.Getenv("POLICY_USERNAME"))
	if err != nil {
		return fmt.Errorf("invalid username policy: %w", err)
	}
	if err := validateValue(a.username, usernamePolicy, "username"); err != nil {
		return err
	}

	passwordPolicy, err := parsePolicy(os.Getenv("POLICY_PASSWORD"))
	if err != nil {
		return fmt.Errorf("invalid password policy: %w", err)
	}
	if err := validateValue(a.password, passwordPolicy, "password"); err != nil {
		return err
	}

	return nil
}

type policyRules struct {
	minLength         int
	maxLength         int
	minSpecialChars   int
	minUppercaseChars int
}

func parsePolicy(policy string) (policyRules, error) {
	rules := policyRules{
		minLength:         -1,
		maxLength:         -1,
		minSpecialChars:   -1,
		minUppercaseChars: -1,
	}

	if policy == "" {
		return rules, nil
	}

	segments := strings.Split(policy, ";")
	for _, segment := range segments {
		segment = strings.TrimSpace(segment)
		if segment == "" {
			continue
		}

		parts := strings.SplitN(segment, ":", 2)
		if len(parts) != 2 {
			return rules, fmt.Errorf("invalid policy segment %q", segment)
		}

		key := strings.TrimSpace(parts[0])
		valueStr := strings.TrimSpace(parts[1])
		value, err := strconv.Atoi(valueStr)
		if err != nil {
			return rules, fmt.Errorf("invalid policy value %q for %s", valueStr, key)
		}

		switch key {
		case "minlength":
			rules.minLength = value
		case "maxlength":
			rules.maxLength = value
		case "minspecialchars":
			rules.minSpecialChars = value
		case "minuppercasechars":
			rules.minUppercaseChars = value
		default:
			return rules, fmt.Errorf("unknown policy key %q", key)
		}
	}

	return rules, nil
}

func validateValue(value string, rules policyRules, fieldName string) error {
	length := len(value)
	if rules.minLength >= 0 && length < rules.minLength {
		return fmt.Errorf("%s must be at least %d characters", fieldName, rules.minLength)
	}
	if rules.maxLength >= 0 && length > rules.maxLength {
		return fmt.Errorf("%s must be at most %d characters", fieldName, rules.maxLength)
	}

	specialCount := 0
	uppercaseCount := 0
	for _, r := range value {
		if unicode.IsUpper(r) {
			uppercaseCount++
		}
		if !unicode.IsLetter(r) && !unicode.IsNumber(r) {
			specialCount++
		}
	}

	if rules.minSpecialChars >= 0 && specialCount < rules.minSpecialChars {
		return fmt.Errorf("%s must contain at least %d special character(s)", fieldName, rules.minSpecialChars)
	}
	if rules.minUppercaseChars >= 0 && uppercaseCount < rules.minUppercaseChars {
		return fmt.Errorf("%s must contain at least %d uppercase character(s)", fieldName, rules.minUppercaseChars)
	}

	return nil
}

package domain

import "time"

// RandomLength is the length of generated short codes.
const RandomLength = 7

// AccessTokenExpiration is how long an access token stays valid after it is issued.
const AccessTokenExpiration = time.Hour * 1

// Package main pins old modules for CodeCargo security-alert testing. Do not deploy.
package main

import (
	_ "github.com/gin-gonic/gin"
	_ "github.com/gorilla/websocket"
	_ "golang.org/x/crypto/ssh"
	_ "golang.org/x/text/language"
	_ "gopkg.in/yaml.v2"
)

func main() {}

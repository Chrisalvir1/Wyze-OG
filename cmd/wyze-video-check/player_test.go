package main

import (
 "reflect"
 "testing"
)
func TestPlayerEnvironment(t *testing.T){
 got:=playerEnv([]string{"PATH=/bin","WYZE_PASSWORD=synthetic","wyze_api_key=synthetic","HOME=/tmp","WYZE_EMAIL=synthetic"})
 if !reflect.DeepEqual(got,[]string{"PATH=/bin","HOME=/tmp"}){t.Fatal("credentials inherited by player")}
}

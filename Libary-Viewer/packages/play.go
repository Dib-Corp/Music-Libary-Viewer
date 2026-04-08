package main

import (
	"fmt"
        "path/filepath"    
//	"github.com/gopxl/beep"
)

func play(){
  if filepath.Ext(Sellist[0]) == ".flac"{
    fmt.Println("boom")
  }
}

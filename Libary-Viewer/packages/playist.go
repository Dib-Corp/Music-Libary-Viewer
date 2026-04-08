package main

import(
  "os"
  "fmt"
  "fyne.io/fyne/v2"
  "github.com/dhowden/tag"
)

//Global var 
 var List []string
 var Sellist []string 
func GetRez(sellist []string) []*fyne.StaticResource{
  //gets image from file
  var resList []*fyne.StaticResource 
  for _, num := range sellist{  
    file,err := os.Open(num)
    if err != nil{
      panic(err)
    }
    defer file.Close()
    md, err := tag.ReadFrom(file)
    if err != nil{
      panic(err)
    }
    
    pic := md.Picture() 
    if pic != nil{
      red := fyne.NewStaticResource("cover", pic.Data)
      resList = append(resList, red) 
    }else{
      resList = append(resList,fyne.NewStaticResource("cover-blank",resourceImagesPngData))
    }
  }

  return resList
}


func AbulmCoverGet( start int,end int) []*fyne.StaticResource{
 //puts files into list
   var dir string = "/home/uips/MUSIC/"
   List = []string{}
   files, errr := os.ReadDir(dir)
   if errr != nil{
     fmt.Println(errr)
   }

   for _, file := range files {
     if (!file.IsDir()){
       List = append(List, dir + file.Name())
     }else{
      fmt.Println(file)
     }
   }
   
   Sellist := List[start:end]
   
  return GetRez(Sellist)
}

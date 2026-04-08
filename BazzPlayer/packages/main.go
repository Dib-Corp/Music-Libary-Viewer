package main

import (
	//"image/color"
	//"fyne.io/fyne/v2"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	//"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/layout"
)

//global var
  var pics []*fyne.StaticResource
  var Mainsong *canvas.Image
  var leftsong *canvas.Image
  var allleftsong *canvas.Image
  var rightsong *canvas.Image
  var allrightsong *canvas.Image

//Refresh Covers
 func refcov(){
   Mainsong.Refresh()
   Mainsong.Resource = pics[2]

   leftsong.Refresh()
   leftsong.Resource = pics[0]
   allleftsong.Refresh()
   allleftsong.Resource = pics[1]

   rightsong.Refresh()
   rightsong.Resource = pics[3]
   allrightsong.Refresh()
   allrightsong.Resource = pics [4]
 }

 func main(){
   a := app.New()
   w :=a.NewWindow("BazzPlayer")  
   start := 0
   end := 5

 //abulm covers
   pics = AbulmCoverGet(start,end)  

   Mainsong = canvas.NewImageFromResource(pics[2])
   Mainsong.FillMode = canvas.ImageFillOriginal 
   Mainsong.CornerRadius = 12 

   leftsong = canvas.NewImageFromResource(pics[0])
   leftsong.FillMode = canvas.ImageFillOriginal
   leftsong.CornerRadius = 12 

   allleftsong = canvas.NewImageFromResource(pics[1])
   allleftsong.FillMode = canvas.ImageFillOriginal
   allleftsong.CornerRadius = 12

   rightsong = canvas.NewImageFromResource(pics[3])
   rightsong.FillMode = canvas.ImageFillOriginal
   rightsong.CornerRadius = 12 

   allrightsong = canvas.NewImageFromResource(pics[4])
   allrightsong.FillMode = canvas.ImageFillOriginal
   allrightsong.CornerRadius = 12 
 //song name labels
     

 //ui buttons

   rightbutton := widget.NewButton(">", func(){
     if len(List) > end{ 
       end++
       start++
       pics = AbulmCoverGet(start,end) 
       refcov()
     }else{
      fmt.Println("errr")
      end--
      start--
     }
   })

   leftbutton := widget.NewButton("<", func(){
     if start < 1{
       fmt.Println("errrr")
     }else{
       end--
       start--
       pics = AbulmCoverGet(start,end)
       refcov()
     }
   })
   
 //layout
   songs := container.New(layout.NewGridLayout(7), leftbutton,allleftsong,leftsong,Mainsong,rightsong, allrightsong,rightbutton)
   //songnames := container.New(layout.NewCenterLayout(), )
   w.SetContent(container.NewStack(songs))
   w.ShowAndRun()
 }

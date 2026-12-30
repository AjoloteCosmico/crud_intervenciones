package handlers

import (
 "bytes"
 "image"
 "image/color"
 "image/jpeg"
 "image/png"
 "testing"
)

func encodedPNG(t *testing.T, w,h int) []byte {
 t.Helper(); img:=image.NewNRGBA(image.Rect(0,0,w,h))
 for y:=0;y<h;y++ { for x:=0;x<w;x++ { img.SetNRGBA(x,y,color.NRGBA{R:40,G:90,B:180,A:uint8((x+y)%255+1)}) } }
 var b bytes.Buffer; if err:=png.Encode(&b,img);err!=nil{t.Fatal(err)};return b.Bytes()
}
func TestDecodeSafeImageAcceptsPNGAndChecksExtension(t *testing.T){
 raw:=encodedPNG(t,32,24)
 got,err:=decodeSafeImage(raw,"sample.png");if err!=nil{t.Fatal(err)}
 if got.width!=32||got.height!=24||got.format!="png"{t.Fatalf("unexpected decoded image: %+v",got)}
 if _,err:=decodeSafeImage(raw,"sample.jpg");err==nil{t.Fatal("expected extension mismatch rejection")}
}
func TestDecodeSafeImageRejectsUnsupportedAndCorrupt(t *testing.T){
 if _,err:=decodeSafeImage([]byte("not an image"),"file.gif");err==nil{t.Fatal("expected unsupported content rejection")}
 if _,err:=decodeSafeImage([]byte("\x89PNG\r\n\x1a\ncorrupt"),"bad.png");err==nil{t.Fatal("expected corrupt image rejection")}
}
func TestProcessImageRespectsDimensionsAndTransparency(t *testing.T){
 raw:=encodedPNG(t,400,200)
 src,err:=decodeSafeImage(raw,"wide.png");if err!=nil{t.Fatal(err)}
 cfg:=imageConfig{maxWidth:100,maxHeight:100,maxBytes:2<<20}
 out,mimeType,format,w,h,err:=processImage(src,cfg);if err!=nil{t.Fatal(err)}
 if w!=100||h!=50{t.Fatalf("expected 100x50, got %dx%d",w,h)}
 if mimeType!="image/png"||format!="png"{t.Fatalf("expected transparent PNG output, got %s %s",mimeType,format)}
 decoded,err:=png.Decode(bytes.NewReader(out));if err!=nil{t.Fatal(err)}
 _,_,_,a:=decoded.At(0,0).RGBA();if a==0{t.Fatal("unexpected transparent pixel")}
}
func TestProcessImageDoesNotUpscale(t *testing.T){
 img:=image.NewRGBA(image.Rect(0,0,40,20));var b bytes.Buffer
 if err:=jpeg.Encode(&b,img,&jpeg.Options{Quality:90});err!=nil{t.Fatal(err)}
 src,err:=decodeSafeImage(b.Bytes(),"small.jpg");if err!=nil{t.Fatal(err)}
 cfg:=imageConfig{maxWidth:1920,maxHeight:1920,maxBytes:2<<20}
 _,_,_,w,h,err:=processImage(src,cfg);if err!=nil{t.Fatal(err)}
 if w!=40||h!=20{t.Fatalf("small image was upscaled: %dx%d",w,h)}
}

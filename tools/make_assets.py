#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL), reflecting the dark UI."""
import os
from PIL import Image, ImageDraw, ImageFont
ROOT=os.path.join(os.path.dirname(os.path.abspath(__file__)),"..")
ACCENT=(255,176,46); BG=(10,14,24); CARD=(22,30,48); TEXT=(235,242,255); MUTED=(150,165,190)
BARS=[0.82, 0.64, 0.47, 0.3]; LABELS=["Base", "Promo", "Premium", "Volume"]; TITLE="ARA 1204 · Sales Simulator"
def font(s,bold=False):
    for p in ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]:
        if os.path.exists(p): return ImageFont.truetype(p,s)
    return ImageFont.load_default()
def frame(progress):
    im=Image.new("RGB",(1200,675),BG); d=ImageDraw.Draw(im)
    d.rounded_rectangle([40,40,1160,635],28,fill=CARD,outline=ACCENT,width=3)
    d.text((80,75),TITLE,font=font(44,True),fill=TEXT)
    d.text((80,135),"Slide price, discount and commission — see the margin.",font=font(24),fill=MUTED)
    for i,(v,lab) in enumerate(zip(BARS,LABELS)):
        y=210+i*78; wdt=int(760*v*progress)
        d.text((80,y),lab,font=font(22),fill=TEXT)
        d.rounded_rectangle([300,y,1060,y+38],19,fill=(35,45,70))
        if wdt>20: d.rounded_rectangle([300,y,300+wdt,y+38],19,fill=ACCENT)
        d.text((1080,y),str(int(v*100))+"%",font=font(22,True),fill=ACCENT)
    d.text((80,590),"EN · PT · ES   127.0.0.1:12040   local / private",font=font(22),fill=MUTED)
    return im
os.makedirs(os.path.join(ROOT,"assets"),exist_ok=True)
frame(1.0).save(os.path.join(ROOT,"assets","print.png"))
frames=[frame(p/10) for p in range(2,11)]+[frame(1.0)]*4
frames[0].save(os.path.join(ROOT,"assets","demo.gif"),save_all=True,append_images=frames[1:],duration=140,loop=0)
print("assets ok")

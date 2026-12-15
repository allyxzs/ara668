#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 668 (PIL, offline).

A cena é a fachada do restaurante: tijolos, toldo listrado, placa verde
com estrelas douradas acendendo e a fila de resposta no quadro de giz.
"""
import math
import os

from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ASSETS = os.path.join(ROOT, "assets")
W, H = 960, 600


def fonte(tam, negrito=False):
    nomes = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf",
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if negrito
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
    ]
    for n in nomes:
        if os.path.exists(n):
            return ImageFont.truetype(n, tam)
    return ImageFont.load_default()


def estrela(d, cx, cy, r, cor, contorno=None):
    pts = []
    for i in range(10):
        ang = -math.pi / 2 + i * math.pi / 5
        raio = r if i % 2 == 0 else r * 0.45
        pts.append((cx + raio * math.cos(ang), cy + raio * math.sin(ang)))
    d.polygon(pts, fill=cor, outline=contorno)


def cena(acesas=4.5, fila_visivel=3):
    img = Image.new("RGB", (W, H), (138, 75, 56))
    d = ImageDraw.Draw(img, "RGBA")
    # tijolos
    for y in range(0, H, 30):
        off = 32 if (y // 30) % 2 else 0
        for x in range(-64 + off, W, 64):
            d.rectangle([x, y, x + 60, y + 26], fill=(150, 85, 63))
    # toldo listrado
    for i, x in enumerate(range(0, W, 64)):
        cor = (46, 70, 52) if i % 2 == 0 else (243, 226, 199)
        d.rectangle([x, 0, x + 64, 62], fill=cor)
        d.pieslice([x, 40, x + 64, 92], 0, 180, fill=cor)
    d.rectangle([0, 60, W, 68], fill=(34, 54, 42))
    # placa
    d.rounded_rectangle([150, 96, 810, 262], 14, fill=(46, 70, 52),
                        outline=(201, 162, 39), width=6)
    d.text((W // 2, 128), "COLETOR DE AVALIAÇÕES", font=fonte(38, True),
           fill=(247, 234, 210), anchor="mm")
    d.text((W // 2, 162), "avaliações reunidas e respondidas num só lugar",
           font=fonte(19), fill=(232, 220, 192), anchor="mm")
    for i in range(5):
        cx = W // 2 - 112 + i * 56
        if acesas >= i + 0.75:
            cor = (232, 185, 33)
            d.ellipse([cx - 30, 186, cx + 30, 246], fill=(232, 185, 33, 60))
        elif acesas >= i + 0.25:
            cor = (169, 138, 58)
        else:
            cor = (85, 104, 90)
        estrela(d, cx, 216, 26, cor, (90, 70, 16))
    # quadro de giz (fila)
    d.rounded_rectangle([90, 300, 560, 540], 8, fill=(38, 51, 43),
                        outline=(74, 50, 32), width=10)
    d.text((120, 326), "Fila de resposta", font=fonte(24, True),
           fill=(238, 243, 230))
    itens = [("1★ Diego · iFood", "Sentimos muito pela experiência…"),
             ("2★ Roberto · Google", "Queremos entender o que houve…"),
             ("3★ Paula · TripAdvisor", "Anotamos seu ponto…")]
    for i, (t, s) in enumerate(itens[:fila_visivel]):
        y = 366 + i * 56
        d.rectangle([118, y, 124, y + 44], fill=(214, 69, 65) if i == 0 else (201, 162, 39))
        d.text((138, y + 2), t, font=fonte(20, True), fill=(238, 243, 230))
        d.text((138, y + 26), s, font=fonte(16), fill=(207, 224, 200))
    # cardápio (fontes)
    d.rounded_rectangle([600, 300, 870, 540], 8, fill=(247, 234, 210),
                        outline=(91, 58, 34), width=10)
    d.text((626, 326), "Por fonte", font=fonte(24, True), fill=(61, 42, 24))
    fontes = [("Google", 3.67), ("TripAdvisor", 4.0), ("iFood", 3.0), ("balcão", 4.5)]
    for i, (nome, media) in enumerate(fontes):
        y = 372 + i * 42
        d.text((626, y), nome, font=fonte(18), fill=(61, 42, 24))
        d.rectangle([626, y + 24, 846, y + 36], fill=(229, 211, 174))
        d.rectangle([626, y + 24, 626 + int(220 * media / 5), y + 36],
                    fill=(201, 162, 39))
    d.text((W // 2, 574), "ARA 668 · 127.0.0.1:6680 · tudo local",
           font=fonte(17), fill=(240, 221, 186), anchor="mm")
    return img


def main():
    os.makedirs(ASSETS, exist_ok=True)
    cena().save(os.path.join(ASSETS, "print.png"))
    quadros = [cena(acesas=a, fila_visivel=f)
               for a, f in [(0, 0), (1, 1), (2, 1), (3, 2), (4, 3), (4.5, 3), (4.5, 3)]]
    quadros[0].save(os.path.join(ASSETS, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=420, loop=0)
    print("assets gerados: print.png, demo.gif")


if __name__ == "__main__":
    main()

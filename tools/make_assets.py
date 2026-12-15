#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): prancheta de
entregador com romaneio, mapa de rota desenhado, etiquetas e carimbo
ENTREGUE, com os dados reais da demo. O GIF anima o trajeto da rota
sendo desenhado e o carimbo descendo sobre a etiqueta."""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
W, H = 820, 460
SANS = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
SANS_B = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"


def fonte(tam, bold=False):
    try:
        return ImageFont.truetype(SANS_B if bold else SANS, tam)
    except OSError:
        return ImageFont.load_default()


ETIQUETAS = [
    ("E-101 · Marina Alves", "Centro · prazo 10:00 · R$ 21,00", "", (46, 125, 91)),
    ("E-105 · Ana Beatriz", "Alto da Serra · prazo 09:00 · R$ 28,40", "ATRASADA 180 MIN", (176, 58, 46)),
    ("E-103 · Carlos Mota", "Vila Nova · prazo 14:00 · R$ 26,70", "EM ROTA · URGENTE", (181, 137, 0)),
]
ROTA = [(120, 368), (200, 300), (330, 300), (470, 238), (620, 238), (620, 368)]


def cena(t):
    """t em 0..1: progresso da animação (trajeto + carimbo)."""
    img = Image.new("RGB", (W, H), (76, 58, 38))
    d = ImageDraw.Draw(img)
    # prancheta de madeira e folha do romaneio
    d.rounded_rectangle([52, 30, 768, 440], 14, fill=(169, 116, 63))
    d.rounded_rectangle([78, 58, 742, 424], 4, fill=(253, 248, 234))
    # prendedor de metal
    d.rounded_rectangle([316, 14, 504, 62], 10, fill=(154, 163, 173), outline=(125, 135, 145), width=3)
    d.arc([372, 2, 448, 42], 180, 360, fill=(125, 135, 145), width=6)
    d.text((410, 46), "DESPACHO · 501", font=fonte(12, True), fill=(60, 69, 78), anchor="mm")
    d.text((104, 78), "ROMANEIO DO DIA", font=fonte(27, True), fill=(61, 44, 23))
    d.text((104, 112), "ARA 501 · Logística & Entregas · 2/6 entregues · frete R$ 212,40",
           font=fonte(15), fill=(122, 101, 71))
    # etiquetas de encomenda
    y = 142
    for titulo, meta, selo, cor in ETIQUETAS:
        d.rectangle([104, y, 452, y + 66], fill=(255, 255, 255), outline=(138, 122, 92), width=2)
        d.text((118, y + 8), titulo, font=fonte(16, True), fill=(61, 44, 23))
        d.text((118, y + 32), meta, font=fonte(13), fill=(92, 74, 48))
        # código de barras
        x = 368
        for largura in (2, 1, 3, 1, 2, 4, 1, 2, 1, 3, 2, 1):
            d.rectangle([x, y + 10, x + largura, y + 44], fill=(34, 34, 34))
            x += largura + 3
        d.text((438, y + 50), selo, font=fonte(10, True), fill=cor, anchor="ra")
        y += 74
    # mapa da rota desenhado
    d.rectangle([478, 142, 716, 400], fill=(238, 242, 226), outline=(185, 168, 136), width=2)
    for gx in (540, 620, 680):
        d.line([gx, 142, gx, 400], fill=(207, 216, 189), width=9)
    for gy in (210, 300, 368):
        d.line([478, gy, 716, gy], fill=(207, 216, 189), width=9)
    pontos = [(520, 368), (560, 300), (620, 210), (680, 210), (680, 368)]
    total = len(pontos) - 1
    progresso = t * total
    for i in range(total):
        if progresso <= i:
            break
        frac = min(1.0, progresso - i)
        x0, y0 = pontos[i]
        x1, y1 = pontos[i + 1]
        # tracejado simples: segmentos curtos
        passos = 14
        for s in range(int(passos * frac)):
            if s % 2 == 0:
                xa = x0 + (x1 - x0) * s / passos
                ya = y0 + (y1 - y0) * s / passos
                xb = x0 + (x1 - x0) * (s + 1) / passos
                yb = y0 + (y1 - y0) * (s + 1) / passos
                d.line([xa, ya, xb, yb], fill=(176, 58, 46), width=4)
    for i, (px, py) in enumerate(pontos):
        cor = (61, 44, 23) if i == 0 else (176, 58, 46)
        d.ellipse([px - 13, py - 13, px + 13, py + 13], fill=cor)
        d.text((px, py), "CD" if i == 0 else str(i), font=fonte(11, True),
               fill=(255, 255, 255), anchor="mm")
    d.text((104, 404), "Rota aberta 50,5 km · sem rastreio · 127.0.0.1:5010",
           font=fonte(13), fill=(138, 122, 92))
    # carimbo ENTREGUE descendo sobre a primeira etiqueta
    escala = 1.6 - 0.6 * t
    carimbo = Image.new("RGBA", (186, 56), (0, 0, 0, 0))
    cd = ImageDraw.Draw(carimbo)
    cd.rounded_rectangle([4, 4, 182, 52], 9, outline=(46, 125, 91, 235), width=5)
    cd.rounded_rectangle([12, 12, 174, 44], 7, outline=(46, 125, 91, 235), width=2)
    cd.text((93, 28), "ENTREGUE", font=fonte(21, True), fill=(46, 125, 91, 235), anchor="mm")
    carimbo = carimbo.resize((int(186 * escala), int(56 * escala)))
    carimbo = carimbo.rotate(11, expand=True, resample=Image.BICUBIC)
    img.paste(carimbo, (248, 140), carimbo)
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    cena(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    quadros = [cena(i / 11) for i in range(12)]
    quadros[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets gerados: print.png, demo.gif (12 quadros)")


if __name__ == "__main__":
    main()

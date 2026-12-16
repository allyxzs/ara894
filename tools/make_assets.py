"""Gera assets/print.png e assets/demo.gif do ARA 894 com PIL (offline).

Cena: praia vista de cima — mar com espuma na borda, areia e a espiral
de pedras. O GIF mostra as pedras sendo colocadas volta a volta.
"""
import math
import os
import random
from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
FONTE = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"


def fonte(tam, mono=False):
    return ImageFont.truetype(MONO if mono else FONTE, tam)


def cena(W, H, fracao=1.0):
    img = Image.new("RGB", (W, H), (232, 217, 176))
    d = ImageDraw.Draw(img)
    rng = random.Random(894)
    for _ in range(900):  # grãos de areia
        x, y = rng.uniform(0, W), rng.uniform(H * 0.16, H)
        d.point((x, y), fill=(205, 188, 145))
    # mar com borda de espuma ondulada
    mar = []
    for x in range(0, W + 40, 40):
        mar.append((x, H * 0.13 + 16 * math.sin(x / 90.0)))
    d.polygon([(0, 0), (W, 0)] + mar[::-1], fill=(46, 127, 134))
    d.line([(x, y + 10) for x, y in mar], fill=(244, 241, 232), width=7)
    d.line([(x, y + 30) for x, y in mar], fill=(244, 241, 232), width=3)
    d.text((int(W * 0.04), int(H * 0.035)), "LAND ART",
           font=fonte(int(H * 0.075)), fill=(244, 241, 232))
    d.text((int(W * 0.04), int(H * 0.115)), "ARA 894 · espiral da maré baixa",
           font=fonte(int(H * 0.030), mono=True), fill=(244, 241, 232))
    # espiral de pedras (Arquimedes, 4 voltas)
    cx, cy = W / 2, H * 0.56
    raio_max = H * 0.36
    voltas = 4
    total = 340
    mostrar = int(total * fracao)
    for i in range(mostrar):
        th = 2 * math.pi * voltas * i / total
        r = raio_max * i / total
        x, y = cx + r * math.cos(th), cy + r * math.sin(th) * 0.82
        rp = 5 + (i * 7) % 4
        tom = 105 + (i * 13) % 40
        d.ellipse([x - rp, y - rp * 0.8, x + rp, y + rp * 0.8],
                  fill=(tom, tom - 8, tom - 22), outline=(76, 70, 60), width=1)
    # pegadas
    for i in range(8):
        x, y = W * 0.08 + i * W * 0.035, H * 0.93 - i * H * 0.022
        d.ellipse([x - 6, y - 11, x + 6, y + 11], fill=(214, 196, 152))
    # barra de escala
    d.rectangle([40, H - 44, 40 + W * 0.14, H - 37], fill=(76, 70, 60))
    d.text((40, H - 32), "0", font=fonte(15, mono=True), fill=(76, 70, 60))
    d.text((40 + W * 0.14 - 34, H - 32), "5 m", font=fonte(15, mono=True), fill=(76, 70, 60))
    d.text((W - 40, H - 32), "vista aérea · raio 18 m", font=fonte(15, mono=True),
           fill=(76, 70, 60), anchor="ra")
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(1280, 720, 1.0).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(640, 360, p / 11) for p in range(12)]
    quadros += [cena(640, 360, 1.0)] * 3
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=240, loop=0)
    print("assets gerados: print.png, demo.gif")


if __name__ == "__main__":
    main()

#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (860x520) a partir da saída
REAL de `./bin/ara940 demo` — posições, nomes e acurácias parseados na
hora. Cena: pista de atletismo de terra batida, uma raia por competidor,
cronômetro do árbitro e pódio."""
import math
import re
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
L, A = 860, 520
FD = "/usr/share/fonts/truetype/dejavu/"


def fonte(nome, tam):
    return ImageFont.truetype(FD + nome, tam)


SERIF_B = lambda t: fonte("DejaVuSerif-Bold.ttf", t)  # noqa: E731
SERIF_I = lambda t: fonte("DejaVuSerif.ttf", t)  # noqa: E731
MONO = lambda t: fonte("DejaVuSansMono.ttf", t)  # noqa: E731
MONO_B = lambda t: fonte("DejaVuSansMono-Bold.ttf", t)  # noqa: E731

CORES = [(244, 197, 66), (192, 200, 206), (205, 127, 50),
         (127, 179, 213), (179, 157, 219), (129, 199, 132)]


def ler_demo():
    saida = subprocess.run([str(RAIZ / "bin" / "ara940"), "demo"],
                           capture_output=True, text=True, check=True, cwd=RAIZ).stdout
    corredores = []
    for m in re.finditer(
            r"^(\d+)\.\s+(.+?)\s+\[(\w+)\]\s+(\d+)/(\d+)\s+([\d.]+)%\s+IC95 \[([\d.]+), ([\d.]+)\]",
            saida, re.M):
        corredores.append({
            "pos": int(m.group(1)), "nome": m.group(2).strip(),
            "estrategia": m.group(3), "acertos": int(m.group(4)),
            "total": int(m.group(5)), "acuracia": float(m.group(6)) / 100,
            "ic_min": float(m.group(7)) / 100, "ic_max": float(m.group(8)) / 100,
        })
    if len(corredores) != 6:
        sys.exit(f"demo inesperada: {len(corredores)} corredores parseados")
    return corredores


def cena(corredores, progresso=1.0, tempo="01.60"):
    img = Image.new("RGB", (L, A), (46, 93, 58))  # grama do estádio
    d = ImageDraw.Draw(img, "RGBA")
    # arquibancada pontilhada no topo
    for x in range(16, L - 16, 14):
        for y in (10, 24):
            tom = 150 + ((x * 7 + y * 13) % 70)
            d.ellipse([x, y, x + 6, y + 6], fill=(tom, tom - 30, 90))
    d.text((28, 40), "ARA 940 · Pista dos Benchmarks Honestos",
           font=SERIF_B(25), fill=(253, 246, 227))
    d.text((28, 74), "estratégias rotuladas, não são LLMs · bigode = IC95 (Wilson)",
           font=SERIF_I(14), fill=(207, 227, 207))
    # cronômetro do árbitro
    cx, cy, r = 788, 66, 42
    d.rounded_rectangle([cx - 13, cy - r - 16, cx + 13, cy - r + 2], 5, fill=(192, 200, 206))
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(28, 28, 30),
              outline=(192, 200, 206), width=6)
    tw = d.textlength(tempo, font=MONO_B(19))
    d.text((cx - tw / 2, cy - 14), tempo, font=MONO_B(19), fill=(244, 197, 66))
    d.text((cx - 30, cy + 12), "CRONÔMETRO", font=MONO(8), fill=(207, 227, 207))

    # pista de terra batida
    topo, raia_h = 118, 44
    pista_fim = topo + len(corredores) * raia_h
    d.rectangle([16, topo - 8, L - 16, pista_fim + 8], fill=(181, 82, 60),
                outline=(143, 61, 43), width=4)
    x0, x1 = 300, 742  # 0% .. 100%
    # linha de chegada xadrez
    for i in range((pista_fim - topo + 16) // 12 + 1):
        cor = (253, 246, 227) if i % 2 == 0 else (34, 34, 34)
        d.rectangle([x1 + 6, topo - 8 + i * 12, x1 + 18, topo + 4 + i * 12], fill=cor)
    for i, c in enumerate(corredores):
        y = topo + i * raia_h
        if i > 0:
            for x in range(20, L - 20, 26):  # linha tracejada da raia
                d.line([x, y, x + 15, y], fill=(253, 246, 227), width=3)
        d.text((30, y + 10), str(c["pos"]), font=MONO_B(22), fill=(253, 246, 227))
        d.text((66, y + 6), c["nome"], font=SERIF_B(14), fill=(253, 246, 227))
        d.text((66, y + 25), c["estrategia"], font=SERIF_I(11), fill=(243, 217, 200))
        meio = y + raia_h // 2
        # bigode do IC95
        bx0 = x0 + c["ic_min"] * (x1 - x0)
        bx1 = x0 + c["ic_max"] * (x1 - x0)
        d.line([bx0, meio, bx1, meio], fill=(253, 246, 227), width=4)
        # corredor avança com o progresso da animação (ease-out)
        frac = c["acuracia"] * (1 - (1 - progresso) ** 2)
        px = x0 + frac * (x1 - x0)
        d.ellipse([px - 14, meio - 14, px + 14, meio + 14],
                  fill=CORES[i % len(CORES)], outline=(253, 246, 227), width=3)
        d.text((px - 4, meio - 8), str(c["pos"]), font=MONO_B(13), fill=(34, 34, 34))
        d.text((x1 + 26, meio - 8), f"{c['acuracia']*100:.1f}%",
               font=MONO(12), fill=(253, 246, 227))
    # pódio
    base = A - 16
    ordem = [(1, 52), (0, 76), (2, 38)]  # prata, ouro, bronze
    for k, (idx, h) in enumerate(ordem):
        x = L // 2 - 240 + k * 164
        nome = corredores[idx]["nome"]
        tw = d.textlength(nome, font=MONO(12))
        d.text((x + 78 - tw / 2, base - h - 20), nome, font=MONO(12), fill=(253, 246, 227))
        d.rectangle([x, base - h, x + 156, base], fill=(232, 221, 200),
                    outline=(138, 122, 90), width=2)
        d.text((x + 70, base - h + 8), str(corredores[idx]["pos"]),
               font=SERIF_B(24), fill=(90, 74, 42))
    return img


def main():
    corredores = ler_demo()
    (RAIZ / "assets").mkdir(exist_ok=True)
    cena(corredores).save(RAIZ / "assets" / "print.png")
    quadros = []
    for i in range(18):
        p = i / 17
        quadros.append(cena(corredores, progresso=p, tempo=f"{p*1.6:05.2f}"))
    quadros += [quadros[-1]] * 6  # segura o pódio no fim
    quadros[0].save(RAIZ / "assets" / "demo.gif", save_all=True,
                    append_images=quadros[1:], duration=110, loop=0)
    print("assets gerados: print.png, demo.gif")


if __name__ == "__main__":
    main()

"""Gera assets/print.png e assets/demo.gif (PIL) refletindo a UI preta/lima."""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(__file__), "..", "assets")
FUNDO, VIDRO, NEON, TEXTO, SUAVE = (5, 8, 5), (26, 46, 5), (163, 230, 53), (247, 254, 231), (190, 242, 100)


def fonte(tamanho, negrito=False):
    caminho = "/usr/share/fonts/truetype/dejavu/DejaVuSans%s.ttf" % ("-Bold" if negrito else "")
    return ImageFont.truetype(caminho, tamanho) if os.path.exists(caminho) else ImageFont.load_default()


def base():
    img = Image.new("RGB", (1200, 675), FUNDO)
    d = ImageDraw.Draw(img, "RGBA")
    d.ellipse([760, -260, 1420, 300], fill=(26, 46, 5, 180))
    d.ellipse([-220, 380, 340, 820], fill=(16, 26, 5, 170))
    return img, d


def cartao(d, caixa, raio=26):
    d.rounded_rectangle(caixa, raio, fill=VIDRO + (215,), outline=NEON + (110,), width=2)


def teclado(d, x, y, acesas=()):
    linhas = ["1234567890", "QWERTYUIOP", "ASDFGHJKL", "ZXCVBNM"]
    for li, linha in enumerate(linhas):
        desloc = li * 22
        for ci, tecla in enumerate(linha):
            tx, ty = x + desloc + ci * 62, y + li * 62
            acesa = tecla in acesas
            d.rounded_rectangle([tx, ty, tx + 52, ty + 52], 13,
                                fill=NEON if acesa else (163, 230, 53, 26),
                                outline=NEON + (150,), width=2)
            d.text((tx + 17, ty + 13), tecla, font=fonte(24, True),
                   fill=(26, 46, 5) if acesa else (236, 252, 203))


def print_png():
    img, d = base()
    for i, rotulo in enumerate(["ARA 160 · Digitação Fluente", "Velocidade e precisão", "127.0.0.1:1600"]):
        x = 48 + i * 360
        d.rounded_rectangle([x, 36, x + 332, 78], 21, fill=(163, 230, 53, 40), outline=NEON + (130,))
        d.text((x + 22, 47), rotulo, font=fonte(19, i == 0), fill=TEXTO)
    cartao(d, [48, 108, 760, 600])
    d.text((84, 138), "Dedos calmos,", font=fonte(52, True), fill=TEXTO)
    d.text((84, 198), "palavras rápidas.", font=fonte(52, True), fill=NEON)
    teclado(d, 92, 292, acesas="ASDF")
    cartao(d, [788, 108, 1152, 600])
    d.text((838, 150), "PALAVRAS POR MINUTO", font=fonte(19, True), fill=SUAVE)
    d.text((848, 196), "58", font=fonte(190, True), fill=NEON)
    d.text((838, 440), "precisão 97% · 42s", font=fonte(30, True), fill=TEXTO)
    d.text((838, 492), "nível avançado", font=fonte(28), fill=SUAVE)
    img.save(os.path.join(RAIZ, "print.png"))


def demo_gif():
    quadros = []
    frase = "DIGITAR"
    for passo in range(len(frase) + 2):
        img, d = base()
        cartao(d, [70, 60, 1130, 615])
        d.text((110, 96), "Precisão ao vivo, PPM subindo", font=fonte(38, True), fill=TEXTO)
        teclado(d, 130, 200, acesas=frase[:passo])
        ppm = [0, 18, 29, 38, 46, 54, 58, 58, 58][passo]
        d.text((880, 210), str(ppm), font=fonte(130, True), fill=NEON)
        d.text((880, 360), "PPM", font=fonte(34, True), fill=SUAVE)
        d.text((130, 500), frase[:passo] or "…", font=fonte(44, True), fill=TEXTO)
        d.text((110, 560), "ARA 160 · Digitação Fluente · local e privado", font=fonte(24), fill=SUAVE)
        quadros.append(img)
    quadros[0].save(os.path.join(RAIZ, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=600, loop=0)


if __name__ == "__main__":
    os.makedirs(RAIZ, exist_ok=True)
    print_png()
    demo_gif()
    print("assets gerados: print.png, demo.gif")

# Disegna l'icona (cartella con l'elenco) in risorse/icona.png, 1024x1024
from PIL import Image, ImageDraw
S = 1024
im = Image.new('RGBA', (S, S), (0, 0, 0, 0))
d = ImageDraw.Draw(im)
d.rounded_rectangle((90, 90, 934, 934), 190, fill=(31, 111, 235))
d.rounded_rectangle((220, 250, 520, 360), 40, fill=(255, 196, 87))       # linguetta della cartella
d.rounded_rectangle((220, 310, 804, 780), 50, fill=(255, 207, 112))      # cartella
for i, y in enumerate((400, 500, 600, 700 - 0)):
    if y > 680: break
    d.rounded_rectangle((300, y, 340, y + 40), 10, fill=(31, 111, 235))
    d.rounded_rectangle((380, y + 4, 724 - (i % 2) * 110, y + 36), 16, fill=(255, 255, 255))
im.save('risorse/icona.png')

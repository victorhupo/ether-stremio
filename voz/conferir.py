"""Pede uma frase ao serviço de voz e confere o progresso e o som que voltam.

Uso: python3 conferir.py <voz.wav> <transcrição> <texto> <modo> <saída.wav>
"""
import array
import base64
import io
import json
import sys
import time
import urllib.request
import wave

reference, transcript, text, mood, output = sys.argv[1:]
body = {
    "text": text,
    "reference": base64.b64encode(open(reference, "rb").read()).decode(),
    "transcript": transcript,
    "mood": mood,
    "intensity": "normal",
    "seed": 42,
}
started = time.time()
request = urllib.request.Request("http://127.0.0.1:8090/speak", json.dumps(body).encode(), {"Content-Type": "application/json"})
steps, audio = [], b""
with urllib.request.urlopen(request, timeout=900) as answer:
    for line in answer:
        event = json.loads(line)
        if event.get("error"):
            sys.exit(f"ERRO: {event['error']}")
        steps.append((event["progress"], round(time.time() - started, 1)))
        audio = base64.b64decode(event.get("audio", "")) or audio
print("progresso (%, segundos):", steps)
if [p for p, _ in steps] != sorted({p for p, _ in steps}) or steps[-1][0] != 100 or len(steps) < 10:
    sys.exit("ERRO: o progresso não avançou como devia")
if len([p for p, _ in steps if 50 < p < 100]) < 3:
    sys.exit("ERRO: a parte falada não mostrou progresso")
with wave.open(io.BytesIO(audio)) as sound:
    rate, seconds = sound.getframerate(), sound.getnframes() / sound.getframerate()
    samples = array.array("h", sound.readframes(sound.getnframes()))
loud = (sum(v * v for v in samples) / len(samples)) ** 0.5
print(f"{mood}: {seconds:.1f} s de fala, {rate} Hz, volume médio {loud:.0f}, pronta em {time.time() - started:.0f} s")
if rate != 24000 or not 1 <= seconds <= 15 or loud < 100:
    sys.exit("ERRO: o som não parece uma frase")
open(output, "wb").write(audio)

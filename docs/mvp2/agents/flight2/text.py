import re, sys
for h in sys.argv[1:]:
    html = open(f'chapters/{h}.html', encoding='utf-8', errors='replace').read()
    html = re.sub(r'<script.*?</script>', ' ', html, flags=re.S)
    html = re.sub(r'<style.*?</style>', ' ', html, flags=re.S)
    text = re.sub(r'<[^>]+>', ' ', html)
    text = re.sub(r'\s+', ' ', text)
    print('====', h, len(text))
    for kw in ('premium', 'coin', 'login', 'locked', 'chapter'):
        i = text.lower().find(kw)
        if i >= 0:
            print(kw, '->', text[max(0, i-100):i+180])

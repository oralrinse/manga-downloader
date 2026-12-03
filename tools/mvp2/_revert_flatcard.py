import os
import re

ROOT = os.path.abspath(os.path.join(os.path.dirname(__file__), '..', '..'))
path = os.path.join(ROOT, 'downloader/validate.go')
src = open(path, encoding='utf-8').read()

# 1. the constant block
start = src.index('\t// Flat-card detection (P24 residual hole):')
end = src.index('\tflatCardSampleAxis = 256\n') + len('\tflatCardSampleAxis = 256\n')
# swallow the trailing blank line if present
if src[end:end + 1] == '\n':
    end += 1
src = src[:start] + src[end:]

# 2. the call site inside validateImage
start = src.index('\t\t// P24 residual hole: a card that carries legible text')
end = src.index('\t}\n', src.index('return failPlaceholder(problem + ", i.e. a site placeholder card")')) + len('\t}\n')
src = src[:start] + src[end:]

# 3. the function itself (up to but excluding absInt)
start = src.index('// flatCardProblem returns a failure class')
end = src.index('func absInt(v int) int {')
src = src[:start] + src[end:]

open(path, 'w', encoding='utf-8').write(src)

card_test = os.path.join(ROOT, 'downloader/validate_card_test.go')
if os.path.exists(card_test):
    os.remove(card_test)

print('flatCard references left:', len(re.findall(r'flatCard', src)))
print('removed', os.path.relpath(card_test, ROOT))

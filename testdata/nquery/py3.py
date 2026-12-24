import sys

tokens = iter(sys.stdin.read().split())

N = int(next(tokens))
for i in range(N):
	l = 0
	h = 0
	w = ""
	q = int(next(tokens))
	if q == 1:
		w = next(tokens)
	elif q == 2:
		l = int(next(tokens))
		h = int(next(tokens))
	else:
		pass

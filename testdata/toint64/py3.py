import sys

tokens = iter(sys.stdin.read().split())

R = int(next(tokens))
C = int(next(tokens))
for i in range(R):
	for j in range(C):
		X = next(tokens)

import sys

tokens = iter(sys.stdin.read().split())

N = int(next(tokens))
s = 0
t = 0
f = 0.0
s = 0
t = 0
f = 0
for i in range(N):
	A = int(next(tokens))
	s = s + A
	t = t + A
	f = A
X = next(tokens)

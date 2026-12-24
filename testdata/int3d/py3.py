X, Y, Z = map(int, input().split())
C = [[[0] * Z for _ in range(Y)] for _ in range(X)]
for i in range(X):
	for j in range(Y):
		C[i][j] = list(map(int, input().split()))

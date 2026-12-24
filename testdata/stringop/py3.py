_ = None
N, Q = map(int, input().split())
for i in range(0, N-1):
	U, V = map(int, input().split())
for i in range(0, Q):
	if _ == None: _ = input().split()
	op = string(_.pop(0))
	if op=="Add":
		A = int(_.pop(0))
		B = int(_.pop(0))
	elif op=="Remove":
		A = int(_.pop(0))
		B = int(_.pop(0))
	_ = None

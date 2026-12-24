_ = None
n = 0
while True:
	try:
		if _ == None: _ = input().split()
		a = int(_.pop(0))
		b = int(_.pop(0))
		n = n+1
		_ = None
	except EOFError as _:
		break

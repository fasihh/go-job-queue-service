import sys, json
from sklearn.datasets import load_iris
from sklearn.neighbors import KNeighborsClassifier

def main():
  raw = sys.stdin.read().strip()
  if not raw:
    print("no input provided", file=sys.stderr)
    sys.exit(1)

  try:
    values = json.loads(raw)
  except Exception as e:
    print(f"invalid json: {e}", file=sys.stderr)
    sys.exit(1)

  if len(values) != 4:
    print("expected 4 values", file=sys.stderr)
    sys.exit(1)

  iris = load_iris()
  X, y = iris.data, iris.target

  model = KNeighborsClassifier(n_neighbors=3)
  model.fit(X, y)

  pred = model.predict([values])[0]
  print(iris.target_names[pred])

if __name__ == "__main__":
  try:
    main()
  except Exception as e:
    print(e, file=sys.stderr)

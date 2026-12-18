- Add a second entry to the `from` list: `- namespaceSelector: {matchLabels: {team: ops}}`.
- Two list entries mean **OR**. Putting `namespaceSelector` and `podSelector` in the *same* entry means
  **AND**: "Pods with this label in Namespaces with that label". Watch the dash.

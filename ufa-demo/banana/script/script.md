# Banana

A short demo of the temporary Banana button: a title card and a closing card, each narrated.

## Opening

```audio
id: a-open
text: This is example-managed-app. It has a temporary Banana button, there only to test the demo flow.
```

```visual
id: v-open
desc: A title card reading "Banana" on a deep green background.
```

```cue
id: c-open
align: v-open
with: a-open
transition: fade
```

## Closing

```audio
id: a-close
text: Press the Banana button and the backend counts it. That is all there is to it.
```

```visual
id: v-close
desc: A closing card reading "One banana, counted." on a deep green background.
```

```cue
id: c-close
align: v-close
with: a-close
after: v-open
transition: fade
```

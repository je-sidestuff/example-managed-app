# Apple

A short demo of the temporary Apple button: a title card, the page, and a closing card, each narrated.

## Opening

```audio
id: a-open
text: This is example-managed-app. It has a temporary Apple button, there only to test the demo flow.
```

```visual
id: v-open
desc: A title card reading "Apple" on a deep red background.
```

```cue
id: c-open
align: v-open
with: a-open
transition: fade
```

## The page

```audio
id: a-page
text: Press Apple and the page shows an apple from the Go backend, with a count of one. Press it again and the count climbs to two.
```

```visual
id: v-page
desc: Screen capture of the app. The Apple button is pressed twice and the message changes from apple 1 to apple 2.
```

```cue
id: c-page
align: v-page
with: a-page
after: v-open
transition: fade
```

## Closing

```audio
id: a-close
text: Each press is counted by the backend. That is all there is to it.
```

```visual
id: v-close
desc: A closing card reading "One apple, counted." on a deep red background.
```

```cue
id: c-close
align: v-close
with: a-close
after: v-page
transition: fade
```

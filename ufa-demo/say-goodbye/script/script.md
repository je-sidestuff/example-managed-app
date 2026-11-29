# Say Goodbye

A short demo of the example managed app's new Say Goodbye button: a narration
over a card, a live recording of the page, and a closing card.

## Opening

```audio
id: a-open
text: This is example-managed-app, a small app written in Go. It has a new button, Say Goodbye. Here is how it works.
```

```visual
id: v-open
desc: A title card reading "Say Goodbye" on a deep green background.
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
text: The page already has Say Hello. Press it and the Go backend gives a greeting and counts it. Now press Say Goodbye. The backend answers with a goodbye and counts it as a farewell. Press it again and the farewell count climbs, while the greeting count stays where it was.
```

```visual
id: v-page
desc: A live recording of the running app. The robot opens the Example Managed App page in a browser, presses Say Hello and the greeting appears, then presses Say Goodbye twice and the farewell count rises.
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
text: Greetings and farewells are counted separately. That is the Say Goodbye button.
```

```visual
id: v-close
desc: A closing card reading "Hello. Goodbye." on a deep green background.
```

```cue
id: c-close
align: v-close
with: a-close
after: v-page
transition: fade
```

# Emo ChatGPT Speak POC
This is a proof of concept mini server to showcase adding a custom server for EMO chatgpt_speak responses.
It is supposed to be used together with the [EMO pet robot](https://living.ai/) by Living.AI and the [EMO Proxy project](https://github.com/emo-libre/Proxy) by emo-libre.

This example includes code that executes a text-to-speech request to living.ai's official TTS feature, which when used with custom messages can be seen as a missuse of the EMO.
Please be respectful when using this code and do not use this way of generating TTS audio in any other way than for testing.

## Start the proxy
`go run main.go`

### Alternatively start with air
`air run main.go`

## Configuration
Connect the server to the EMO Proxy by setting the `chatGptSpeakServer` config value to the address of this server.
E.g. if running locally with default port: `http://localhost:8085`
# twilio-media

`twilio-media` is a CLI tool for downloading media attachments (e.g., MMS) from Twilio Programmable Messaging.

## Installation

Assuming you have Go installed, you can build the tool from the source:

```bash
go build -o twilio-media main.go
```

## Configuration

The tool requires a configuration file in YAML format.

### Config Location

By default, the tool looks for the configuration file at:
`~/.config/twilio-media/config.yaml`

You can also specify a custom configuration path using the `--config` flag:
```bash
./twilio-media grab <profile> <sid> --config /path/to/config.yaml
```

### Config Format

The configuration file supports multiple profiles, allowing you to manage different Twilio accounts or environments. Each profile requires your Twilio credentials and a local directory where media will be saved.

```yaml
profiles:
  work:
    account_sid: ACxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
    api_key: SKxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
    api_secret: xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
    download_dir: ./downloads/work
  personal:
    account_sid: ACyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyy
    api_key: SKyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyy
    api_secret: yyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyy
    download_dir: /Users/username/Downloads/twilio
```

| Field | Description |
| :--- | :--- |
| `account_sid` | Your Twilio Account SID. |
| `api_key` | A Twilio API Key SID. |
| `api_secret` | The secret for the Twilio API Key. |
| `download_dir` | The local directory where downloaded files will be saved. The tool will create this directory if it doesn't exist. |

## Usage

Use the `grab` command to download all media attachments associated with a specific Twilio Message SID.

### Command Syntax

```bash
./twilio-media grab <profile> <message_sid>
```

- `<profile>`: The name of the profile defined in your `config.yaml` (e.g., `work`).
- `<message_sid>`: The SID of the Twilio Message (starts with `MM`).

### Example

```bash
./twilio-media grab work MMxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

The tool will:
1. Load the `work` profile from the config.
2. Authenticate with Twilio.
3. Fetch the message and list its media attachments.
4. Download each attachment to the specified `download_dir`.
5. Files are named based on their original filenames or their SIDs if the filename is unknown.

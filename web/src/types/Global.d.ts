// AppConfig is the JSON of GET api/v1/config, which the server also renders into index.html.
// Sizes are bytes, durations seconds.
interface AppConfig {
  version: string;
  maxSecretSize: number;
  ttl: {
    min: number;
    default: number;
    max: number;
  };
}

package claude

const compactSchema = `{
  "type": "object",
  "required": ["polished", "corrections", "well_written"],
  "properties": {
    "well_written": { "type": "boolean" },
    "polished": { "type": "string" },
    "corrections": {
      "type": "array",
      "maxItems": 3,
      "items": {
        "type": "object",
        "required": ["original", "corrected", "reason"],
        "properties": {
          "original": { "type": "string" },
          "corrected": { "type": "string" },
          "reason": { "type": "string" }
        }
      }
    }
  }
}`

const fullSchema = `{
  "type": "object",
  "required": ["polished", "corrections", "vocabulary_upgrades", "one_tip"],
  "properties": {
    "polished": { "type": "string" },
    "alternative": { "type": "string" },
    "alternative_style": { "type": "string" },
    "corrections": {
      "type": "array",
      "items": {
        "type": "object",
        "required": ["original", "corrected", "reason"],
        "properties": {
          "original": { "type": "string" },
          "corrected": { "type": "string" },
          "reason": { "type": "string" }
        }
      }
    },
    "vocabulary_upgrades": {
      "type": "array",
      "maxItems": 3,
      "items": {
        "type": "object",
        "required": ["basic", "upgrade", "example"],
        "properties": {
          "basic": { "type": "string" },
          "upgrade": { "type": "string" },
          "example": { "type": "string" }
        }
      }
    },
    "one_tip": { "type": "string" }
  }
}`

const summarySchema = `{
  "type": "object",
  "required": ["patterns", "best_transformation", "vocabulary_to_practice"],
  "properties": {
    "patterns": {
      "type": "array",
      "maxItems": 3,
      "items": {
        "type": "object",
        "required": ["pattern", "example"],
        "properties": {
          "pattern": { "type": "string" },
          "example": { "type": "string" }
        }
      }
    },
    "best_transformation": {
      "type": "object",
      "required": ["original", "polished"],
      "properties": {
        "original": { "type": "string" },
        "polished": { "type": "string" }
      }
    },
    "vocabulary_to_practice": {
      "type": "array",
      "maxItems": 3,
      "items": { "type": "string" }
    }
  }
}`

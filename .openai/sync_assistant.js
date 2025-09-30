import fs from "fs";
import path from "path";
import OpenAI from "openai";
import dotenv from "dotenv";

dotenv.config();
const client = new OpenAI({ apiKey: process.env.OPENAI_API_KEY });

async function syncAgent(agentFile) {
  const filePath = path.resolve(agentFile);
  const config = JSON.parse(fs.readFileSync(filePath, "utf8"));

  console.log("Syncing agent:", config.name);

  // สร้าง assistant ใหม่
  const assistant = await client.beta.assistants.create(config);

  console.log("✅ Assistant created");
  console.log("ID:", assistant.id);
  console.log("Name:", assistant.name);
}

// run: node sync_assistant.js .openai/agents/ecommerce.json
const fileArg = process.argv[2];
if (!fileArg) {
  console.error("Usage: node sync_assistant.js <agent.json>");
  process.exit(1);
}

syncAgent(fileArg).catch((err) => {
  console.error("❌ Error syncing agent:", err);
  process.exit(1);
});

/**
 * 用邮箱登录，不要用google登录，cookie里面找sb-flzdupptcpbcowdaetfq-auth-token作为key
 * 不支持多轮对话
 * google-3-pro-image一天只有两次
 */

import { serve } from "https://deno.land/std@0.168.0/http/server.ts";

const YOUMIND_CREATE_EMPTY_CHAT_API = "https://youmind.com/api/v2/chatAssistant/createEmptyChat";
const YOUMIND_SEND_MESSAGE_API = "https://youmind.com/api/v2/chatAssistant/sendMessage";
const YOUMIND_BOARDS_API = "https://youmind.com/api/v1/listBoards";

// 完整的模型定义（排除 paid_user_only）
const MODEL_DEFINITIONS = {
  // OpenAI 模型
  "gpt-4o": {
    title: "GPT-4o",
    type: "chat",
    from: "openai",
    input_token_limit: 128000,
    output_token_limit: 16384,
  },
  "gpt-4o-mini": {
    title: "GPT-4o mini",
    type: "chat",
    from: "openai",
    input_token_limit: 128000,
    output_token_limit: 16384,
  },
  "o4-mini": {
    title: "o4-mini",
    type: "reasoning",
    from: "openai",
    input_token_limit: 200000,
    output_token_limit: 100000,
  },
  "gpt-4.1": {
    title: "GPT-4.1",
    type: "chat",
    from: "openai",
    input_token_limit: 1000000,
    output_token_limit: 32768,
  },
  "gpt-5-mini": {
    title: "GPT-5 mini",
    type: "reasoning",
    from: "openai",
    input_token_limit: 400000,
    output_token_limit: 128000,
  },
  "gpt-5-nano": {
    title: "GPT-5 nano",
    type: "reasoning",
    from: "openai",
    input_token_limit: 400000,
    output_token_limit: 128000,
  },
  "gpt-image-1": {
    title: "GPT Image 1",
    type: "image",
    from: "openai",
    input_token_limit: 128000,
    output_token_limit: 0,
  },

  // Anthropic Claude 模型
  "claude-3-5-haiku": {
    title: "Claude 3.5 Haiku",
    type: "chat",
    from: "anthropic",
    input_token_limit: 200000,
    output_token_limit: 8192,
  },
  "claude-3-7-sonnet": {
    title: "Claude 3.7 Sonnet",
    type: "chat",
    from: "anthropic",
    input_token_limit: 200000,
    output_token_limit: 64000,
  },
  "claude-4-sonnet": {
    title: "Claude Sonnet 4",
    type: "reasoning",
    from: "anthropic",
    input_token_limit: 200000,
    output_token_limit: 64000,
  },
  "claude-4-sonnet-reasoning": {
    title: "Claude Sonnet 4",
    type: "reasoning",
    from: "anthropic",
    input_token_limit: 200000,
    output_token_limit: 64000,
  },
  "claude-4-5-haiku": {
    title: "Claude Haiku 4.5",
    type: "chat",
    from: "anthropic",
    input_token_limit: 200000,
    output_token_limit: 64000,
  },
  "claude-4-5-sonnet": {
    title: "Claude Sonnet 4.5",
    type: "reasoning",
    from: "anthropic",
    input_token_limit: 200000,
    output_token_limit: 64000,
  },
  "claude-4-5-sonnet-reasoning": {
    title: "Claude Sonnet 4.5",
    type: "reasoning",
    from: "anthropic",
    input_token_limit: 200000,
    output_token_limit: 64000,
  },

  // DeepSeek 模型
  "deepseek/deepseek-r1": {
    title: "DeepSeek R1",
    type: "reasoning",
    from: "deepseek",
    input_token_limit: 64000,
    output_token_limit: 8000,
  },

  // Google Gemini 模型
  "gemini-2.5-pro": {
    title: "Gemini 2.5 Pro",
    type: "reasoning",
    from: "google",
    input_token_limit: 1000000,
    output_token_limit: 65535,
  },
  "gemini-2.5-flash": {
    title: "Gemini 2.5 Flash",
    type: "chat",
    from: "google",
    input_token_limit: 1000000,
    output_token_limit: 65535,
  },
  "gemini-2.5-flash-image-preview": {
    title: "Nano Banana",
    type: "image",
    from: "vertexai",
    input_token_limit: 32000,
    output_token_limit: 0,
  },
  "gemini-3-pro-image-preview": {
    title: "Nano Banana Pro",
    type: "image",
    from: "vertexai",
    input_token_limit: 64000,
    output_token_limit: 0,
  },

  // 其他模型
  "qwen-turbo": {
    title: "Qwen Turbo",
    type: "chat",
    from: "qwen",
    input_token_limit: 1000000,
    output_token_limit: 8192,
  },
  "jimeng-t2i-v4.0": {
    title: "JiMeng 4.0",
    type: "image",
    from: "volcengine",
    input_token_limit: 0,
    output_token_limit: 0,
  },
  "grok-4-fast": {
    title: "Grok 4 Fast",
    type: "chat",
    from: "xai",
    input_token_limit: 128000,
    output_token_limit: 16384,
  },
  "kimi-k2": {
    title: "Kimi K2",
    type: "chat",
    from: "moonshot",
    input_token_limit: 262144,
    output_token_limit: 30000,
  },
  "kimi-k2-thinking": {
    title: "Kimi K2 Thinking",
    type: "reasoning",
    from: "moonshot",
    input_token_limit: 262144,
    output_token_limit: 30000,
  },
  "minimax-m2": {
    title: "MiniMax M2",
    type: "chat",
    from: "minimax",
    input_token_limit: 204800,
    output_token_limit: 8190,
  },
};

// 转换为 OpenAI 格式的模型列表
const ALL_MODELS = Object.entries(MODEL_DEFINITIONS).map(([id, info]) => ({
  id,
  object: "model",
  created: 1700000000,
  owned_by: info.from,
  permission: [],
  root: id,
  parent: null,
}));

// 按类型分类
const IMAGE_MODELS = Object.entries(MODEL_DEFINITIONS)
  .filter(([_, info]) => info.type === "image")
  .map(([id]) => id);

const CHAT_MODELS = Object.entries(MODEL_DEFINITIONS)
  .filter(([_, info]) => info.type === "chat" || info.type === "reasoning")
  .map(([id]) => id);

// 判断是否为图像生成模型
function isImageModel(modelId: string): boolean {
  return IMAGE_MODELS.includes(modelId);
}

// 获取模型信息
function getModelInfo(modelId: string) {
  return MODEL_DEFINITIONS[modelId];
}

const getAuthCookie = (req: Request): string => {
  const authHeader = req.headers.get("Authorization");
  if (authHeader?.startsWith("Bearer ")) {
    return authHeader.substring(7);
  }
  return Deno.env.get("YOUMIND_AUTH_COOKIE") || "";
};

async function getFirstBoardId(authCookie: string): Promise<string | null> {
  console.log("📋 开始获取用户的 Board 列表...");
  try {
    const response = await fetch(YOUMIND_BOARDS_API, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Cookie: `sb-flzdupptcpbcowdaetfq-auth-token=${authCookie}`,
        "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
        Origin: "https://youmind.com",
        Referer: "https://youmind.com/boards",
        "x-client-type": "web",
        "x-use-snake-case": "true",
      },
      body: JSON.stringify({}),
    });

    if (!response.ok) {
      console.error(`❌ 获取 Board 列表失败: ${response.status}`);
      return null;
    }

    const boards = await response.json();
    console.log(`✅ 成功获取 ${boards.length} 个 Board`);

    if (boards.length === 0) {
      console.warn("⚠️  用户没有任何 Board");
      return null;
    }

    const firstBoard = boards[0];
    console.log(`📌 使用第一个 Board: ${firstBoard.name} (ID: ${firstBoard.id})`);
    return firstBoard.id;
  } catch (error) {
    console.error("❌ 获取 Board 列表错误:", error.message);
    return null;
  }
}

// 创建新的空白对话
async function createEmptyChat(authCookie: string, boardId: string): Promise<string | null> {
  console.log("🆕 创建新的空白对话...");
  
  try {
    const response = await fetch(YOUMIND_CREATE_EMPTY_CHAT_API, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Cookie: `sb-flzdupptcpbcowdaetfq-auth-token=${authCookie}`,
        "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
        Origin: "https://youmind.com",
        Referer: `https://youmind.com/boards/${boardId}`,
        "x-client-type": "web",
      },
      body: JSON.stringify({
        origin: { type: "board", id: boardId },
        board_id: boardId,
        title: "New chat"
      }),
    });

    if (!response.ok) {
      const errorText = await response.text();
      console.error(`❌ 创建空白对话失败: ${response.status}`);
      console.error(`错误详情: ${errorText}`);
      return null;
    }

    const chatData = await response.json();
    console.log(`✅ 创建成功，Chat ID: ${chatData.id}`);
    return chatData.id;
  } catch (error) {
    console.error("❌ 创建空白对话错误:", error.message);
    return null;
  }
}

// 发送消息到指定的 chat
async function sendMessage(
  authCookie: string,
  boardId: string,
  chatId: string,
  message: string,
  model: string
): Promise<Response | null> {
  const isImage = isImageModel(model);
  const modelInfo = getModelInfo(model);
  
  console.log("📤 发送消息到新创建的对话...");
  console.log(`🎨 模式: ${isImage ? "图像生成" : "对话"}`);
  console.log(`📊 模型: ${modelInfo?.title} (${modelInfo?.type})`);
  
  try {
    const payload: any = {
      chat_id: chatId,
      board_id: boardId,
      message: message,
      origin: { type: "board", id: boardId }
    };

    if (isImage) {
      // 图像生成模式
      payload.message_mode = "agent";
      payload.tools = {
        image_generate: {
          model: model,
          size: null,
          style: null,
          use_tool: "required"
        }
      };
      payload.at_references = [
        { type: "board", id: boardId, at_name: "Chaos", from: "system" }
      ];
    } else {
      // 对话模式
      payload.message_mode = "ask";
      payload.chat_model = model;
      payload.tools = {};
    }

    const response = await fetch(YOUMIND_SEND_MESSAGE_API, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Cookie: `sb-flzdupptcpbcowdaetfq-auth-token=${authCookie}`,
        "User-Agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
        Origin: "https://youmind.com",
        Referer: `https://youmind.com/boards/${boardId}`,
        "x-client-type": "web",
      },
      body: JSON.stringify(payload),
    });

    if (!response.ok) {
      const errorText = await response.text();
      console.error(`❌ 发送消息失败: ${response.status}`);
      console.error(`错误详情: ${errorText}`);
      return null;
    }

    console.log("✅ 消息发送成功");
    return response;
  } catch (error) {
    console.error("❌ 发送消息错误:", error.message);
    return null;
  }
}

async function* parseSSE(reader: ReadableStreamDefaultReader<Uint8Array>) {
  const decoder = new TextDecoder();
  let buffer = "";
  let eventCount = 0;

  console.log("🔄 开始解析 SSE 流...");

  try {
    while (true) {
      const { done, value } = await reader.read();
      
      if (done) {
        console.log(`✅ SSE 流结束，共处理 ${eventCount} 个有效事件`);
        break;
      }

      const chunk = decoder.decode(value, { stream: true });
      buffer += chunk;
      
      const lines = buffer.split("\n");
      buffer = lines.pop() || "";

      for (const line of lines) {
        if (line.startsWith("data: ")) {
          const data = line.slice(6).trim();
          
          if (data === "[DONE]" || !data) continue;

          try {
            const parsed = JSON.parse(data);
            
            if (parsed.event === "keepalive") continue;
            if (parsed.event === "error") {
              console.error("❌ YouMind 错误:", parsed.data);
              continue;
            }
            if (parsed.event === "sync_credit_account") {
              console.log("💳 账户余额:", parsed.data.monthlyBalance);
              continue;
            }
            
            eventCount++;
            yield parsed;
          } catch (e) {
            // 忽略解析错误
          }
        }
      }
    }
  } catch (error) {
    console.error("❌ SSE 解析错误:", error);
    throw error;
  }
}

function convertToOpenAI(youmindData: any, isStream: boolean) {
  const { mode, dataType, data, path, targetId, targetType } = youmindData;

  if (mode === "append_string" && targetType === "CompletionBlock" && path === "data") {
    return {
      id: targetId,
      object: isStream ? "chat.completion.chunk" : "chat.completion",
      created: Math.floor(Date.now() / 1000),
      model: "youmind",
      choices: [{
        index: 0,
        delta: { content: data },
        finish_reason: null,
      }],
    };
  }

  if (mode === "replace" && path === "tool_result" && data?.image_urls) {
    const imageUrl = data.image_urls[0];
    return {
      id: targetId,
      object: isStream ? "chat.completion.chunk" : "chat.completion",
      created: Math.floor(Date.now() / 1000),
      model: "youmind",
      choices: [{
        index: 0,
        delta: { content: `\n\n![Generated Image](${imageUrl})` },
        finish_reason: null,
      }],
    };
  }

  if (mode === "replace" && targetType === "Message" && path === "status" && data === "success") {
    return {
      id: targetId,
      object: isStream ? "chat.completion.chunk" : "chat.completion",
      created: Math.floor(Date.now() / 1000),
      model: "youmind",
      choices: [{
        index: 0,
        delta: {},
        finish_reason: "stop",
      }],
    };
  }

  return null;
}

function handleModels(req: Request): Response | null {
  const url = new URL(req.url);
  const pathname = url.pathname;

  if (pathname === "/v1/models" && req.method === "GET") {
    return new Response(JSON.stringify({ object: "list", data: ALL_MODELS }), {
      headers: { "Content-Type": "application/json", "Access-Control-Allow-Origin": "*" },
    });
  }

  const modelMatch = pathname.match(/^\/v1\/models\/(.+)$/);
  if (modelMatch && req.method === "GET") {
    const modelId = decodeURIComponent(modelMatch[1]);
    const model = ALL_MODELS.find((m) => m.id === modelId);
    if (model) {
      return new Response(JSON.stringify(model), {
        headers: { "Content-Type": "application/json", "Access-Control-Allow-Origin": "*" },
      });
    } else {
      return new Response(JSON.stringify({ error: { message: `模型 '${modelId}' 不存在` } }), {
        status: 404,
        headers: { "Content-Type": "application/json", "Access-Control-Allow-Origin": "*" },
      });
    }
  }

  return null;
}

async function handleChatCompletion(req: Request): Promise<Response> {
  console.log("\n" + "=".repeat(60));
  console.log("🚀 开始处理聊天完成请求");
  console.log("=".repeat(60));

  try {
    const body = await req.json();
    const { messages, stream = false, model = "gpt-4o" } = body;

    console.log(`📝 请求参数: 模型=${model}, 流式=${stream}`);
    console.log(`💬 消息数量: ${messages.length}`);

    const modelInfo = getModelInfo(model);
    if (!modelInfo) {
      return new Response(JSON.stringify({ 
        error: { 
          message: `模型 '${model}' 不存在。可用模型数: ${Object.keys(MODEL_DEFINITIONS).length}` 
        } 
      }), {
        status: 400,
        headers: { "Content-Type": "application/json" },
      });
    }

    // 只取最后一条用户消息
    const lastMessage = messages[messages.length - 1];
    if (!lastMessage || lastMessage.role !== "user") {
      return new Response(JSON.stringify({ error: { message: "最后一条消息必须来自用户" } }), {
        status: 400,
        headers: { "Content-Type": "application/json" },
      });
    }

    if (messages.length > 1) {
      console.log(`⚠️  检测到多轮对话 (${messages.length} 条消息)，仅使用最后一条`);
    }

    console.log(`💭 用户消息: "${lastMessage.content}"`);
    console.log(`🎯 模型类型: ${modelInfo.type} (${modelInfo.title})`);

    const authCookie = getAuthCookie(req);
    if (!authCookie) {
      return new Response(JSON.stringify({ error: { message: "缺少认证信息" } }), {
        status: 401,
        headers: { "Content-Type": "application/json" },
      });
    }

    const boardId = await getFirstBoardId(authCookie);
    if (!boardId) {
      return new Response(JSON.stringify({ error: { message: "无法获取 Board ID" } }), {
        status: 500,
        headers: { "Content-Type": "application/json" },
      });
    }

    // 每次都创建新的空白对话
    const chatId = await createEmptyChat(authCookie, boardId);
    if (!chatId) {
      return new Response(JSON.stringify({ error: { message: "创建对话失败" } }), {
        status: 500,
        headers: { "Content-Type": "application/json" },
      });
    }

    // 发送消息
    const response = await sendMessage(authCookie, boardId, chatId, lastMessage.content, model);
    
    if (!response) {
      return new Response(JSON.stringify({ error: { message: "发送消息失败" } }), {
        status: 500,
        headers: { "Content-Type": "application/json" },
      });
    }

    console.log("✅ 开始处理响应流");

    if (stream) {
      console.log("🌊 开始流式传输...");
      const encoder = new TextEncoder();
      const reader = response.body!.getReader();

      const streamBody = new ReadableStream({
        async start(controller) {
          try {
            for await (const event of parseSSE(reader)) {
              const openaiData = convertToOpenAI(event, true);
              if (openaiData) {
                const chunk = `data: ${JSON.stringify(openaiData)}\n\n`;
                controller.enqueue(encoder.encode(chunk));
              }
            }
            controller.enqueue(encoder.encode("data: [DONE]\n\n"));
            controller.close();
          } catch (error) {
            console.error("❌ 流式传输错误:", error);
            controller.error(error);
          }
        },
      });

      return new Response(streamBody, {
        headers: {
          "Content-Type": "text/event-stream",
          "Cache-Control": "no-cache",
          Connection: "keep-alive",
          "Access-Control-Allow-Origin": "*",
        },
      });
    }

    console.log("📦 收集完整响应...");
    const reader = response.body!.getReader();
    let fullContent = "";
    let imageUrl = "";
    let messageId = "";

    for await (const event of parseSSE(reader)) {
      if (event.mode === "append_string" && event.targetType === "CompletionBlock" && event.path === "data") {
        fullContent += event.data;
      }
      
      if (event.mode === "replace" && event.path === "tool_result" && event.data?.image_urls) {
        imageUrl = event.data.image_urls[0];
      }
      
      if (event.dataType === "Message" && event.data?.id) {
        messageId = event.data.id;
      }
    }

    console.log(`\n📊 最终统计: 文本=${fullContent.length}字符, 图片=${imageUrl ? "有" : "无"}`);

    const openaiResponse = {
      id: messageId || `chatcmpl-${Date.now()}`,
      object: "chat.completion",
      created: Math.floor(Date.now() / 1000),
      model: model,
      choices: [{
        index: 0,
        message: {
          role: "assistant",
          content: imageUrl
            ? `${fullContent}\n\n![Generated Image](${imageUrl})\n\nImage URL: ${imageUrl}`
            : fullContent,
        },
        finish_reason: "stop",
      }],
      usage: {
        prompt_tokens: lastMessage.content.length,
        completion_tokens: fullContent.length,
        total_tokens: lastMessage.content.length + fullContent.length,
      },
    };

    console.log("✅ 请求处理完成\n");

    return new Response(JSON.stringify(openaiResponse), {
      headers: { "Content-Type": "application/json", "Access-Control-Allow-Origin": "*" },
    });
  } catch (error) {
    console.error("❌ 错误:", error);
    return new Response(JSON.stringify({ error: { message: error.message } }), {
      status: 500,
      headers: { "Content-Type": "application/json" },
    });
  }
}

async function handleRequest(req: Request): Promise<Response> {
  const url = new URL(req.url);
  const pathname = url.pathname;

  if (req.method === "OPTIONS") {
    return new Response(null, {
      headers: {
        "Access-Control-Allow-Origin": "*",
        "Access-Control-Allow-Methods": "GET, POST, OPTIONS",
        "Access-Control-Allow-Headers": "Content-Type, Authorization",
      },
    });
  }

  if (pathname.startsWith("/v1/models")) {
    const modelsResponse = handleModels(req);
    if (modelsResponse) return modelsResponse;
  }

  if (pathname === "/v1/chat/completions" && req.method === "POST") {
    return handleChatCompletion(req);
  }

  return new Response(JSON.stringify({ error: { message: `路径 '${pathname}' 不存在` } }), {
    status: 404,
    headers: { "Content-Type": "application/json" },
  });
}

serve(handleRequest);

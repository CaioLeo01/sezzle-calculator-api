window.addEventListener("DOMContentLoaded", () => {
  window.ui = SwaggerUIBundle({
    url: "/swagger/openapi.json",
    dom_id: "#swagger-ui",
    deepLinking: true,
  });
});

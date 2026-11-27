#version 440
// Starfield, drawn at full resolution over the (half-res) aurora.
// Outputs alpha 0 so Qt's premultiplied blending makes it purely additive.
// Compile with: qsb --qt6 -o stars.frag.qsb stars.frag

layout(location = 0) in vec2 qt_TexCoord0;
layout(location = 0) out vec4 fragColor;

layout(std140, binding = 0) uniform buf {
    mat4  qt_Matrix;
    float qt_Opacity;
    float time;
    vec2  resolution;
};

const vec3 LAVENDER  = vec3(0.718, 0.741, 0.973);
const vec3 ROSEWATER = vec3(0.957, 0.859, 0.839);
const vec3 SKY       = vec3(0.569, 0.843, 0.890);

float hash(vec2 p) {
    p = mod(floor(p), 1024.0);
    vec3 p3 = fract(p.xyx * 0.1031);
    p3 += dot(p3, p3.yzx + 33.33);
    return fract((p3.x + p3.y) * p3.z);
}

void main() {
    vec2 uv = vec2(qt_TexCoord0.x, 1.0 - qt_TexCoord0.y);
    vec2 p = vec2(uv.x * resolution.x / resolution.y, uv.y);

    vec2 sp = p * 90.0;
    vec2 id = floor(sp);
    float h = hash(id);
    vec3 col = vec3(0.0);

    if (h > 0.972) {
        vec2 off = vec2(hash(id + vec2(31, 7)), hash(id + vec2(13, 59))) - 0.5;
        float d = length(fract(sp) - 0.5 - off * 0.7);
        float tw = 0.5 + 0.5 * sin(time * (0.3 + h * 1.2) + h * 60.0);
        float big = hash(id + vec2(17, 23));
        vec3 sc = big > 0.66 ? SKY : mix(LAVENDER, ROSEWATER, big * 1.5);
        float core = smoothstep(0.05 + 0.04 * big, 0.0, d);
        float halo = exp(-d * 28.0) * 0.25;
        col = sc * (core + halo) * mix(0.35, 0.9, tw);
    }

    // Thin out towards the horizon and the corners.
    vec2 q = uv - 0.5;
    col *= smoothstep(0.12, 0.6, uv.y) * smoothstep(1.25, 0.45, length(q * vec2(1.0, 1.4)));

    fragColor = vec4(col, 0.0) * qt_Opacity;
}

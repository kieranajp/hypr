#version 440
// Aurora curtains in the Catppuccin Macchiato teal -> mauve range, over a
// near-black sky. Compile with: qsb --qt6 -o aurora.frag.qsb aurora.frag

layout(location = 0) in vec2 qt_TexCoord0;
layout(location = 0) out vec4 fragColor;

layout(std140, binding = 0) uniform buf {
    mat4  qt_Matrix;
    float qt_Opacity;
    float time;
    vec2  resolution;
};

const vec3 TEAL      = vec3(0.545, 0.835, 0.792);
const vec3 SAPPHIRE  = vec3(0.490, 0.769, 0.894);
const vec3 LAVENDER  = vec3(0.718, 0.741, 0.973);
const vec3 MAUVE     = vec3(0.776, 0.627, 0.965);
const vec3 PINK      = vec3(0.961, 0.741, 0.902);
const vec3 ROSEWATER = vec3(0.957, 0.859, 0.839);
const vec3 CRUST     = vec3(0.094, 0.098, 0.149);

// Cell hash, wrapped to a 1024-cell period so float precision doesn't decay
// however long the saver runs. (No uint: qsb also targets GLSL 1.20.)
float hash(vec2 p) {
    p = mod(floor(p), 1024.0);
    vec3 p3 = fract(p.xyx * 0.1031);
    p3 += dot(p3, p3.yzx + 33.33);
    return fract((p3.x + p3.y) * p3.z);
}

float noise(vec2 p) {
    vec2 i = floor(p), f = fract(p);
    vec2 u = f * f * (3.0 - 2.0 * f);
    return mix(mix(hash(i),               hash(i + vec2(1, 0)), u.x),
               mix(hash(i + vec2(0, 1)),  hash(i + vec2(1, 1)), u.x), u.y);
}

float fbm(vec2 p) {
    float v = 0.0, a = 0.5;
    const mat2 r = mat2(0.8, -0.6, 0.6, 0.8);
    for (int i = 0; i < 5; i++) {
        v += a * noise(p);
        p = r * p * 2.0 + 17.0;
        a *= 0.5;
    }
    return v;
}

vec3 palette(float k) {
    k = clamp(k, 0.0, 1.0) * 4.0;
    vec3 c = mix(TEAL, SAPPHIRE, smoothstep(0.0, 1.0, k));
    c = mix(c, LAVENDER, smoothstep(1.0, 2.0, k));
    c = mix(c, MAUVE,    smoothstep(2.0, 3.0, k));
    return mix(c, PINK,  smoothstep(3.0, 4.0, k));
}

// One curtain: a wandering line with a crisp lower hem, light streaming
// upwards in vertical rays, swelling and fading along its length.
vec3 curtain(vec2 p, float t, float seed, float base, float hue) {
    float x = p.x;
    float y0 = base
             + (fbm(vec2(x * 0.9 + seed, t * 0.04 + seed)) - 0.5) * 0.40
             + 0.05 * sin(x * 1.7 + t * 0.06 + seed);
    float d = p.y - y0;
    float body = d < 0.0 ? exp(-d * d * 700.0) : exp(-d * 4.5);
    // The hem is where real aurorae burn brightest.
    float hem = d < 0.0 ? exp(-d * d * 1800.0) : exp(-d * 22.0);

    float rays = fbm(vec2(x * 24.0 + seed * 3.0, t * 0.10 + seed));
    rays = pow(smoothstep(0.25, 0.85, rays), 1.4);

    float swell = smoothstep(0.30, 0.75, fbm(vec2(x * 0.7 - t * 0.025, seed * 1.7)));

    float k = fbm(vec2(x * 0.5 + t * 0.015, seed + 4.0)) * 1.4 - 0.2 + hue;
    vec3 c = palette(k);
    return swell * (c * body * (0.30 + 0.70 * rays)
                  + mix(c, TEAL, 0.35) * hem * (0.55 + 0.45 * rays) * 1.6);
}

void main() {
    vec2 uv = vec2(qt_TexCoord0.x, 1.0 - qt_TexCoord0.y);
    float aspect = resolution.x / resolution.y;
    vec2 p = vec2(uv.x * aspect, uv.y);
    float t = time;

    // Sky: black, warming to crust towards the horizon.
    vec3 col = CRUST * pow(1.0 - uv.y, 2.5) * 0.6;

    // Stars live in stars.frag, at full resolution on top of this.

    col += curtain(p, t,        0.0,  0.40, 0.00) * 0.95;
    col += curtain(p, t * 0.85, 7.3,  0.56, 0.30) * 0.65;
    col += curtain(p, t * 1.15, 13.1, 0.28, 0.55) * 0.55;

    // Pull the pastels back out of grey before the shoulder squashes them.
    float l = dot(col, vec3(0.2126, 0.7152, 0.0722));
    col = max(mix(vec3(l), col, 1.6), 0.0);

    // Gentle vignette, then a soft shoulder so overlaps glow instead of clipping.
    vec2 q = uv - 0.5;
    col *= smoothstep(1.25, 0.45, length(q * vec2(1.0, 1.4)));
    col = 1.0 - exp(-col * 1.7);

    // Dither against banding in the dark gradients.
    col += (hash(gl_FragCoord.xy + floor(t * 60.0)) - 0.5) / 255.0;

    fragColor = vec4(max(col, 0.0), 1.0) * qt_Opacity;
}

/*! three.js
The MIT License

Copyright © 2010-2026 three.js authors

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/
var sE=Object.defineProperty;var iE=(J,Q)=>{for(var Z in Q)sE(J,Z,{get:Q[Z],enumerable:!0,configurable:!0,set:($)=>Q[Z]=()=>$})};var I9={};iE(I9,{warnOnce:()=>tJ,warn:()=>k0,setConsoleFunction:()=>nG,log:()=>B7,getConsoleFunction:()=>sG,error:()=>m0,createCanvasElement:()=>PX,ZeroStencilOp:()=>FG,ZeroSlopeEnding:()=>e5,ZeroFactor:()=>pH,ZeroCurvatureEnding:()=>t5,WrapAroundEnding:()=>JG,WireframeGeometry:()=>aW,WebXRController:()=>v7,WebGPUCoordinateSystem:()=>xG,WebGLUtils:()=>rN,WebGLRenderer:()=>SK,WebGLRenderTarget:()=>CJ,WebGLCubeRenderTarget:()=>zZ,WebGLCoordinateSystem:()=>vW,WebGLArrayRenderTarget:()=>wX,WebGL3DRenderTarget:()=>SX,VideoTexture:()=>dW,VideoFrameTexture:()=>xX,VectorKeyframeTrack:()=>EZ,Vector4:()=>HJ,Vector3:()=>C,Vector2:()=>J0,VSMShadowMap:()=>x6,UnsignedShortType:()=>k7,UnsignedShort5551Type:()=>i$,UnsignedShort4444Type:()=>s$,UnsignedIntType:()=>e9,UnsignedInt5999Type:()=>DX,UnsignedInt248Type:()=>e8,UnsignedInt101111Type:()=>OX,UnsignedByteType:()=>h9,UniformsUtils:()=>cX,UniformsLib:()=>C0,UniformsGroup:()=>GY,Uniform:()=>zK,Uint8ClampedBufferAttribute:()=>fX,Uint8BufferAttribute:()=>vX,Uint32BufferAttribute:()=>hQ,Uint16BufferAttribute:()=>bQ,UVMapping:()=>p5,TubeGeometry:()=>KZ,TrianglesDrawMode:()=>$G,TriangleStripDrawMode:()=>WG,TriangleFanDrawMode:()=>KG,Triangle:()=>f9,TorusKnotGeometry:()=>WZ,TorusGeometry:()=>$Z,TimestampQuery:()=>pG,Timer:()=>VK,TextureUtils:()=>jY,TextureSource:()=>y9,TextureLoader:()=>qZ,Texture:()=>wJ,TetrahedronGeometry:()=>ZZ,TangentSpaceNormalMap:()=>CW,TOUCH:()=>v5,SubtractiveBlending:()=>y$,SubtractEquation:()=>yH,StringKeyframeTrack:()=>y8,StreamReadUsage:()=>vG,StreamDrawUsage:()=>wG,StreamCopyUsage:()=>bG,StereoCamera:()=>QY,StaticReadUsage:()=>SG,StaticDrawUsage:()=>TG,StaticCopyUsage:()=>fG,SrcColorFactor:()=>mH,SrcAlphaSaturateFactor:()=>oH,SrcAlphaFactor:()=>dH,SpriteMaterial:()=>xQ,Sprite:()=>bW,SpotLightHelper:()=>MY,SpotLight:()=>GK,SplineCurve:()=>rQ,SphericalHarmonics3:()=>DZ,Spherical:()=>FY,SphereGeometry:()=>W6,Sphere:()=>mJ,Source:()=>TX,SkinnedMesh:()=>xW,SkeletonHelper:()=>RY,Skeleton:()=>gQ,ShortType:()=>qX,ShapeUtils:()=>F9,ShapePath:()=>wY,ShapeGeometry:()=>QZ,Shape:()=>v8,ShadowMaterial:()=>rW,ShaderMaterial:()=>rJ,ShaderLib:()=>Z8,ShaderChunk:()=>YJ,Scene:()=>Z6,SRGBTransfer:()=>zJ,SRGBColorSpace:()=>SQ,SIGNED_RG11_EAC_Format:()=>XW,SIGNED_RED_RGTC1_Format:()=>AW,SIGNED_RED_GREEN_RGTC2_Format:()=>kW,SIGNED_R11_EAC_Format:()=>HW,RingGeometry:()=>JZ,ReverseSubtractEquation:()=>bH,ReplaceStencilOp:()=>DG,RepeatWrapping:()=>GX,RenderTarget3D:()=>UY,RenderTarget:()=>vQ,RenderObjectRefreshType:()=>dG,ReinhardToneMapping:()=>p$,RedIntegerFormat:()=>o$,RedFormat:()=>_Q,RectAreaLight:()=>qK,Raycaster:()=>RZ,Ray:()=>$6,RawShaderMaterial:()=>HZ,RGIntegerFormat:()=>a$,RGFormat:()=>Q6,RGDepthPacking:()=>UG,RGB_S3TC_DXT1_Format:()=>PQ,RGB_PVRTC_4BPPV1_Format:()=>t$,RGB_PVRTC_2BPPV1_Format:()=>e$,RGB_ETC2_Format:()=>$W,RGB_ETC1_Format:()=>ZW,RGB_BPTC_UNSIGNED_Format:()=>_W,RGB_BPTC_SIGNED_Format:()=>zW,RGBIntegerFormat:()=>u5,RGBFormat:()=>RX,RGBDepthPacking:()=>YG,RGBA_S3TC_DXT5_Format:()=>CQ,RGBA_S3TC_DXT3_Format:()=>kQ,RGBA_S3TC_DXT1_Format:()=>AQ,RGBA_PVRTC_4BPPV1_Format:()=>JW,RGBA_PVRTC_2BPPV1_Format:()=>QW,RGBA_ETC2_EAC_Format:()=>WW,RGBA_BPTC_Format:()=>IW,RGBA_ASTC_8x8_Format:()=>DW,RGBA_ASTC_8x6_Format:()=>qW,RGBA_ASTC_8x5_Format:()=>FW,RGBA_ASTC_6x6_Format:()=>EW,RGBA_ASTC_6x5_Format:()=>NW,RGBA_ASTC_5x5_Format:()=>GW,RGBA_ASTC_5x4_Format:()=>UW,RGBA_ASTC_4x4_Format:()=>YW,RGBA_ASTC_12x12_Format:()=>BW,RGBA_ASTC_12x10_Format:()=>LW,RGBA_ASTC_10x8_Format:()=>RW,RGBA_ASTC_10x6_Format:()=>MW,RGBA_ASTC_10x5_Format:()=>OW,RGBA_ASTC_10x10_Format:()=>VW,RGBAIntegerFormat:()=>r$,RGBAFormat:()=>x9,RGBADepthPacking:()=>XG,RG11_EAC_Format:()=>TQ,REVISION:()=>wH,RED_RGTC1_Format:()=>PW,RED_GREEN_RGTC2_Format:()=>wQ,R11_EAC_Format:()=>KW,QuaternionLinearInterpolant:()=>YK,QuaternionKeyframeTrack:()=>l7,Quaternion:()=>jJ,QuadraticBezierCurve3:()=>aQ,QuadraticBezierCurve:()=>oQ,PropertyMixer:()=>BK,PropertyBinding:()=>DJ,PositionalAudio:()=>$Y,PolyhedronGeometry:()=>j8,PolarGridHelper:()=>IY,PointsMaterial:()=>mQ,Points:()=>lW,PointLightHelper:()=>VY,PointLight:()=>NK,PlaneHelper:()=>kY,PlaneGeometry:()=>n6,Plane:()=>A9,PerspectiveCamera:()=>pJ,Path:()=>f6,PMREMGenerator:()=>IZ,PCFSoftShadowMap:()=>vH,PCFShadowMap:()=>z7,OrthographicCamera:()=>M8,OneMinusSrcColorFactor:()=>lH,OneMinusSrcAlphaFactor:()=>uH,OneMinusDstColorFactor:()=>iH,OneMinusDstAlphaFactor:()=>nH,OneMinusConstantColorFactor:()=>rH,OneMinusConstantAlphaFactor:()=>eH,OneFactor:()=>gH,OctahedronGeometry:()=>g7,ObjectSpaceNormalMap:()=>VX,ObjectLoader:()=>tX,Object3D:()=>BJ,NumberKeyframeTrack:()=>m7,NotEqualStencilFunc:()=>AG,NotEqualDepth:()=>HX,NotEqualCompare:()=>_X,NormalRGPacking:()=>NG,NormalGAPacking:()=>EG,NormalBlending:()=>_7,NormalAnimationBlendMode:()=>QG,NoToneMapping:()=>k9,NoNormalPacking:()=>GG,NoColorSpace:()=>p9,NoBlending:()=>b9,NeverStencilFunc:()=>BG,NeverDepth:()=>JX,NeverCompare:()=>LX,NeutralToneMapping:()=>u$,NearestMipmapNearestFilter:()=>zQ,NearestMipmapLinearFilter:()=>c$,NearestMipMapNearestFilter:()=>g5,NearestMipMapLinearFilter:()=>m5,NearestFilter:()=>J9,MultiplyOperation:()=>XX,MultiplyBlending:()=>b$,MixOperation:()=>YX,MirroredRepeatWrapping:()=>NX,MinEquation:()=>hH,MeshToonMaterial:()=>JK,MeshStandardMaterial:()=>XZ,MeshPhysicalMaterial:()=>tW,MeshPhongMaterial:()=>eW,MeshNormalMaterial:()=>QK,MeshMatcapMaterial:()=>$K,MeshLambertMaterial:()=>ZK,MeshDistanceMaterial:()=>UZ,MeshDepthMaterial:()=>YZ,MeshBasicMaterial:()=>S8,Mesh:()=>FJ,MaxEquation:()=>xH,Matrix4:()=>u0,Matrix3:()=>JJ,Matrix2:()=>DY,MathUtils:()=>l6,MaterialLoader:()=>OZ,MaterialBlending:()=>b5,Material:()=>cJ,MOUSE:()=>j5,LoopRepeat:()=>n5,LoopPingPong:()=>s5,LoopOnce:()=>c5,LoadingManager:()=>FZ,LoaderUtils:()=>BQ,Loader:()=>U9,LinearTransfer:()=>TW,LinearToneMapping:()=>x$,LinearSRGBColorSpace:()=>C7,LinearMipmapNearestFilter:()=>EX,LinearMipmapLinearFilter:()=>m6,LinearMipMapNearestFilter:()=>l5,LinearMipMapLinearFilter:()=>d5,LinearInterpolant:()=>GZ,LinearFilter:()=>dJ,LineSegments:()=>m9,LineLoop:()=>mW,LineDashedMaterial:()=>WK,LineCurve3:()=>iW,LineCurve:()=>iQ,LineBasicMaterial:()=>Q9,Line3:()=>OY,Line:()=>F8,LightShadow:()=>d7,LightProbe:()=>DK,Light:()=>O8,LessStencilFunc:()=>IG,LessEqualStencilFunc:()=>_G,LessEqualDepth:()=>h$,LessEqualCompare:()=>T7,LessDepth:()=>ZX,LessCompare:()=>BX,Layers:()=>j7,LatheGeometry:()=>eQ,LOD:()=>hW,KeyframeTrack:()=>B9,KeepStencilOp:()=>qG,InvertStencilOp:()=>LG,InterpolationSamplingType:()=>gG,InterpolationSamplingMode:()=>mG,InterpolateSmooth:()=>a5,InterpolateLinear:()=>o5,InterpolateDiscrete:()=>i5,InterpolateBezier:()=>r5,Interpolant:()=>K6,InterleavedBufferAttribute:()=>r8,InterleavedBuffer:()=>f7,IntType:()=>n$,Int8BufferAttribute:()=>jX,Int32BufferAttribute:()=>bX,Int16BufferAttribute:()=>yX,InstancedMesh:()=>pW,InstancedInterleavedBuffer:()=>OK,InstancedBufferGeometry:()=>R8,InstancedBufferAttribute:()=>L9,IncrementWrapStencilOp:()=>RG,IncrementStencilOp:()=>OG,ImageUtils:()=>yW,ImageLoader:()=>h6,ImageBitmapLoader:()=>eX,IcosahedronGeometry:()=>tQ,HemisphereLightHelper:()=>LY,HemisphereLight:()=>UK,HalfFloatType:()=>D9,HTMLTexture:()=>lX,Group:()=>gJ,GridHelper:()=>BY,GreaterStencilFunc:()=>PG,GreaterEqualStencilFunc:()=>kG,GreaterEqualDepth:()=>WX,GreaterEqualCompare:()=>wW,GreaterDepth:()=>KX,GreaterCompare:()=>zX,GLSL3:()=>J8,GLSL1:()=>hG,GLBufferAttribute:()=>NY,FrustumArray:()=>y7,Frustum:()=>T8,FrontSide:()=>p6,FramebufferTexture:()=>pX,FogExp2:()=>fQ,Fog:()=>yQ,FloatType:()=>C9,Float32BufferAttribute:()=>q0,Float16BufferAttribute:()=>hX,FileLoader:()=>t9,ExtrudeGeometry:()=>c6,ExternalTexture:()=>dQ,EventDispatcher:()=>T9,Euler:()=>q9,EquirectangularRefractionMapping:()=>A7,EquirectangularReflectionMapping:()=>P7,EqualStencilFunc:()=>zG,EqualDepth:()=>$X,EqualCompare:()=>IX,EllipseCurve:()=>p7,EdgesGeometry:()=>uW,DynamicReadUsage:()=>jG,DynamicDrawUsage:()=>jW,DynamicCopyUsage:()=>yG,DstColorFactor:()=>sH,DstAlphaFactor:()=>cH,DoubleSide:()=>aJ,DodecahedronGeometry:()=>nQ,DiscreteInterpolant:()=>HK,DirectionalLightHelper:()=>zY,DirectionalLight:()=>EK,DetachedBindMode:()=>x5,DepthTexture:()=>Q8,DepthStencilFormat:()=>q8,DepthFormat:()=>J6,DefaultLoadingManager:()=>sX,DecrementWrapStencilOp:()=>VG,DecrementStencilOp:()=>MG,DataUtils:()=>n7,DataTextureLoader:()=>rX,DataTexture:()=>X9,DataArrayTexture:()=>w7,Data3DTexture:()=>S7,Cylindrical:()=>qY,CylinderGeometry:()=>h7,CustomToneMapping:()=>l$,CustomBlending:()=>fH,CurvePath:()=>oW,Curve:()=>w9,CullFaceNone:()=>SH,CullFaceFrontBack:()=>f5,CullFaceFront:()=>jH,CullFaceBack:()=>v$,CubicInterpolant:()=>KK,CubicBezierCurve3:()=>sW,CubicBezierCurve:()=>sQ,CubeTextureLoader:()=>aX,CubeTexture:()=>d6,CubeRefractionMapping:()=>w8,CubeReflectionMapping:()=>t8,CubeDepthTexture:()=>lQ,CubeCamera:()=>c7,Controls:()=>SY,ConstantColorFactor:()=>aH,ConstantAlphaFactor:()=>tH,ConeGeometry:()=>x7,CompressedTextureLoader:()=>oX,CompressedTexture:()=>b7,CompressedCubeTexture:()=>mX,CompressedArrayTexture:()=>gX,Compatibility:()=>lG,ColorManagement:()=>NJ,ColorKeyframeTrack:()=>NZ,Color:()=>S0,Clock:()=>EY,ClampToEdgeWrapping:()=>IQ,CircleGeometry:()=>cQ,CineonToneMapping:()=>g$,CatmullRomCurve3:()=>nW,CapsuleGeometry:()=>uQ,CanvasTexture:()=>u6,CameraHelper:()=>_Y,Camera:()=>u7,Cache:()=>r9,ByteType:()=>FX,BufferGeometryLoader:()=>MK,BufferGeometry:()=>i0,BufferAttribute:()=>EJ,BoxHelper:()=>PY,BoxGeometry:()=>D8,Box3Helper:()=>AY,Box3:()=>oJ,Box2:()=>_K,BooleanKeyframeTrack:()=>f8,Bone:()=>pQ,BezierInterpolant:()=>XK,BatchedMesh:()=>gW,BasicShadowMap:()=>y5,BasicDepthPacking:()=>HG,BackSide:()=>eJ,AxesHelper:()=>TY,AudioLoader:()=>JY,AudioListener:()=>ZY,AudioContext:()=>MZ,AudioAnalyser:()=>WY,Audio:()=>LK,AttachedBindMode:()=>h5,ArrowHelper:()=>CY,ArrayCamera:()=>RK,ArcCurve:()=>cW,AnimationUtils:()=>nX,AnimationObjectGroup:()=>XY,AnimationMixer:()=>YY,AnimationLoader:()=>iX,AnimationClip:()=>b6,AnimationAction:()=>IK,AmbientLight:()=>FK,AlwaysStencilFunc:()=>CG,AlwaysDepth:()=>QX,AlwaysCompare:()=>SW,AlphaFormat:()=>MX,AgXToneMapping:()=>d$,AdditiveBlending:()=>f$,AdditiveAnimationBlendMode:()=>ZG,AddOperation:()=>UX,AddEquation:()=>g6,ACESFilmicToneMapping:()=>m$});var wH="188",j5={LEFT:0,MIDDLE:1,RIGHT:2,ROTATE:0,DOLLY:1,PAN:2},v5={ROTATE:0,PAN:1,DOLLY_PAN:2,DOLLY_ROTATE:3},SH=0,v$=1,jH=2,f5=3,y5=0,z7=1,vH=2,x6=3,p6=0,eJ=1,aJ=2,b9=0,_7=1,f$=2,y$=3,b$=4,fH=5,b5=6,g6=100,yH=101,bH=102,hH=103,xH=104,pH=200,gH=201,mH=202,lH=203,dH=204,uH=205,cH=206,nH=207,sH=208,iH=209,oH=210,aH=211,rH=212,tH=213,eH=214,JX=0,QX=1,ZX=2,h$=3,$X=4,WX=5,KX=6,HX=7,XX=0,YX=1,UX=2,k9=0,x$=1,p$=2,g$=3,m$=4,l$=5,d$=6,u$=7,h5="attached",x5="detached",p5=300,t8=301,w8=302,P7=303,A7=304,GX=1000,IQ=1001,NX=1002,J9=1003,zQ=1004,g5=1004,c$=1005,m5=1005,dJ=1006,EX=1007,l5=1007,m6=1008,d5=1008,h9=1009,FX=1010,qX=1011,k7=1012,n$=1013,e9=1014,C9=1015,D9=1016,s$=1017,i$=1018,e8=1020,DX=35902,OX=35899,MX=1021,RX=1022,x9=1023,J6=1026,q8=1027,_Q=1028,o$=1029,Q6=1030,a$=1031,u5=1032,r$=1033,PQ=33776,AQ=33777,kQ=33778,CQ=33779,t$=35840,e$=35841,JW=35842,QW=35843,ZW=36196,$W=37492,WW=37496,KW=37488,HW=37489,TQ=37490,XW=37491,YW=37808,UW=37809,GW=37810,NW=37811,EW=37812,FW=37813,qW=37814,DW=37815,OW=37816,MW=37817,RW=37818,VW=37819,LW=37820,BW=37821,IW=36492,zW=36494,_W=36495,PW=36283,AW=36284,wQ=36285,kW=36286,c5=2200,n5=2201,s5=2202,i5=2300,o5=2301,a5=2302,r5=2303,t5=2400,e5=2401,JG=2402,QG=2500,ZG=2501,$G=0,WG=1,KG=2,HG=3200,XG=3201,YG=3202,UG=3203,CW=0,VX=1,p9="",SQ="srgb",C7="srgb-linear",TW="linear",zJ="srgb",GG="",NG="rg",EG="ga",FG=0,qG=7680,DG=7681,OG=7682,MG=7683,RG=34055,VG=34056,LG=5386,BG=512,IG=513,zG=514,_G=515,PG=516,AG=517,kG=518,CG=519,LX=512,BX=513,IX=514,T7=515,zX=516,_X=517,wW=518,SW=519,TG=35044,jW=35048,wG=35040,SG=35045,jG=35049,vG=35041,fG=35046,yG=35050,bG=35042,hG="100",J8="300 es",vW=2000,xG=2001,pG={COMPUTE:"compute",RENDER:"render"},gG={PERSPECTIVE:"perspective",LINEAR:"linear",FLAT:"flat"},mG={NORMAL:"normal",CENTROID:"centroid",SAMPLE:"sample",FIRST:"first",EITHER:"either"},lG={TEXTURE_COMPARE:"depthTextureCompare"},dG={NONE:0,SHARED:1,FULL:2};function oE(J){for(let Q=J.length-1;Q>=0;--Q)if(J[Q]>=65535)return!0;return!1}function FU(J,Q){let Z=J.length;J.push(Q);while(Z>0){let $=Z-1>>1;if(J[$]<=Q)break;J[Z]=J[$],Z=$}J[Z]=Q}function qU(J){let Q=J[0],Z=J.pop(),$=J.length;if($===0)return Q;let W=0,K;while((K=2*W+1)<$){if(K+1<$&&J[K+1]<J[K])K++;if(J[K]>=Z)break;J[W]=J[K],W=K}return J[W]=Z,Q}var uG={Int8Array,Uint8Array,Uint8ClampedArray,Int16Array,Uint16Array,Int32Array,Uint32Array,Float32Array,Float64Array};if(typeof Float16Array<"u")uG.Float16Array=Float16Array;function M7(J,Q){return new uG[J](Q)}function cG(J){return ArrayBuffer.isView(J)&&!(J instanceof DataView)}function L7(J){return document.createElementNS("http://www.w3.org/1999/xhtml",J)}function PX(){let J=L7("canvas");return J.style.display="block",J}var DU={},a8=null;function nG(J){a8=J}function sG(){return a8}function B7(...J){let Q="THREE."+J.shift();if(a8)a8("log",Q,...J);else console.log(Q,...J)}function iG(J){let Q=J[0];if(typeof Q==="string"&&Q.startsWith("TSL:")){let Z=J[1];if(Z&&Z.isStackTrace)J[0]+=" "+Z.getLocation();else J[1]='Stack trace not available. Enable "THREE.Node.captureStackTrace" to capture stack traces.'}return J}function k0(...J){J=iG(J);let Q="THREE."+J.shift();if(a8)a8("warn",Q,...J);else{let Z=J[0];if(Z&&Z.isStackTrace)console.warn(Z.getError(Q));else console.warn(Q,...J)}}function m0(...J){J=iG(J);let Q="THREE."+J.shift();if(a8)a8("error",Q,...J);else{let Z=J[0];if(Z&&Z.isStackTrace)console.error(Z.getError(Q));else console.error(Q,...J)}}function tJ(...J){let Q=J.join(" ");if(Q in DU)return;DU[Q]=!0,k0(...J)}function oG(J,Q,Z){return new Promise(function($,W){function K(){switch(J.clientWaitSync(Q,J.SYNC_FLUSH_COMMANDS_BIT,0)){case J.WAIT_FAILED:W();break;case J.TIMEOUT_EXPIRED:setTimeout(K,Z);break;default:$()}}setTimeout(K,Z)})}var aG={[0]:0,[2]:6,[4]:4,[3]:5,[1]:1,[6]:2,[7]:7,[5]:3};class T9{addEventListener(J,Q){if(this._listeners===void 0)this._listeners={};let Z=this._listeners;if(Z[J]===void 0)Z[J]=[];if(Z[J].indexOf(Q)===-1)Z[J].push(Q)}hasEventListener(J,Q){let Z=this._listeners;if(Z===void 0)return!1;return Z[J]!==void 0&&Z[J].indexOf(Q)!==-1}removeEventListener(J,Q){let Z=this._listeners;if(Z===void 0)return;let $=Z[J];if($!==void 0){let W=$.indexOf(Q);if(W!==-1)$.splice(W,1)}}dispatchEvent(J){let Q=this._listeners;if(Q===void 0)return;let Z=Q[J.type];if(Z!==void 0){J.target=this;let $=Z.slice(0);for(let W=0,K=$.length;W<K;W++)$[W].call(this,J);J.target=null}}}var W9=["00","01","02","03","04","05","06","07","08","09","0a","0b","0c","0d","0e","0f","10","11","12","13","14","15","16","17","18","19","1a","1b","1c","1d","1e","1f","20","21","22","23","24","25","26","27","28","29","2a","2b","2c","2d","2e","2f","30","31","32","33","34","35","36","37","38","39","3a","3b","3c","3d","3e","3f","40","41","42","43","44","45","46","47","48","49","4a","4b","4c","4d","4e","4f","50","51","52","53","54","55","56","57","58","59","5a","5b","5c","5d","5e","5f","60","61","62","63","64","65","66","67","68","69","6a","6b","6c","6d","6e","6f","70","71","72","73","74","75","76","77","78","79","7a","7b","7c","7d","7e","7f","80","81","82","83","84","85","86","87","88","89","8a","8b","8c","8d","8e","8f","90","91","92","93","94","95","96","97","98","99","9a","9b","9c","9d","9e","9f","a0","a1","a2","a3","a4","a5","a6","a7","a8","a9","aa","ab","ac","ad","ae","af","b0","b1","b2","b3","b4","b5","b6","b7","b8","b9","ba","bb","bc","bd","be","bf","c0","c1","c2","c3","c4","c5","c6","c7","c8","c9","ca","cb","cc","cd","ce","cf","d0","d1","d2","d3","d4","d5","d6","d7","d8","d9","da","db","dc","dd","de","df","e0","e1","e2","e3","e4","e5","e6","e7","e8","e9","ea","eb","ec","ed","ee","ef","f0","f1","f2","f3","f4","f5","f6","f7","f8","f9","fa","fb","fc","fd","fe","ff"],OU=1234567,j6=Math.PI/180,v6=180/Math.PI;function g9(){let J=Math.random()*4294967295|0,Q=Math.random()*4294967295|0,Z=Math.random()*4294967295|0,$=Math.random()*4294967295|0;return(W9[J&255]+W9[J>>8&255]+W9[J>>16&255]+W9[J>>24&255]+"-"+W9[Q&255]+W9[Q>>8&255]+"-"+W9[Q>>16&15|64]+W9[Q>>24&255]+"-"+W9[Z&63|128]+W9[Z>>8&255]+"-"+W9[Z>>16&255]+W9[Z>>24&255]+W9[$&255]+W9[$>>8&255]+W9[$>>16&255]+W9[$>>24&255]).toLowerCase()}function a0(J,Q,Z){return Math.max(Q,Math.min(Z,J))}function AX(J,Q){return(J%Q+Q)%Q}function aE(J,Q,Z,$,W){return $+(J-Q)*(W-$)/(Z-Q)}function rE(J,Q,Z){if(J!==Q)return(Z-J)/(Q-J);else return 0}function DQ(J,Q,Z){return(1-Z)*J+Z*Q}function tE(J,Q,Z,$){return DQ(J,Q,1-Math.exp(-Z*$))}function eE(J,Q=1){return Q-Math.abs(AX(J,Q*2)-Q)}function JF(J,Q,Z){if(J<=Q)return 0;if(J>=Z)return 1;return J=(J-Q)/(Z-Q),J*J*(3-2*J)}function QF(J,Q,Z){if(J<=Q)return 0;if(J>=Z)return 1;return J=(J-Q)/(Z-Q),J*J*J*(J*(J*6-15)+10)}function ZF(J,Q){return J+Math.floor(Math.random()*(Q-J+1))}function $F(J,Q){return J+Math.random()*(Q-J)}function WF(J){return J*(0.5-Math.random())}function KF(J){if(J!==void 0)OU=J;let Q=OU+=1831565813;return Q=Math.imul(Q^Q>>>15,Q|1),Q^=Q+Math.imul(Q^Q>>>7,Q|61),((Q^Q>>>14)>>>0)/4294967296}function HF(J){return J*j6}function XF(J){return J*v6}function YF(J){return J>0&&Number.isInteger(J)&&2**Math.round(Math.log2(J))===J}function UF(J){return Math.pow(2,Math.ceil(Math.log2(J)))}function jQ(J){return Math.pow(2,Math.floor(Math.log2(J)))}function GF(J,Q,Z,$,W){let{cos:K,sin:H}=Math,X=K(Z/2),Y=H(Z/2),U=K((Q+$)/2),E=H((Q+$)/2),G=K((Q-$)/2),N=H((Q-$)/2),F=K(($-Q)/2),q=H(($-Q)/2);switch(W){case"XYX":J.set(X*E,Y*G,Y*N,X*U);break;case"YZY":J.set(Y*N,X*E,Y*G,X*U);break;case"ZXZ":J.set(Y*G,Y*N,X*E,X*U);break;case"XZX":J.set(X*E,Y*q,Y*F,X*U);break;case"YXY":J.set(Y*F,X*E,Y*q,X*U);break;case"ZYZ":J.set(Y*q,Y*F,X*E,X*U);break;default:k0("MathUtils: .setQuaternionFromProperEuler() encountered an unknown order: "+W)}}function fW(J){switch(J.constructor){case Uint32Array:return 4294967295;case Uint16Array:return 65535;case Uint8Array:case Uint8ClampedArray:return 255;case Int32Array:return 2147483647;case Int16Array:return 32767;case Int8Array:return 127;default:return}}function kX(J,Q){if(Q.constructor===Float32Array||typeof Float16Array<"u"&&Q.constructor===Float16Array)return J;let Z=fW(Q);if(Z===void 0)throw Error("THREE.MathUtils: Invalid component type.");return Math.max(J/Z,-1)}function CX(J,Q){if(Q.constructor===Float32Array||typeof Float16Array<"u"&&Q.constructor===Float16Array)return J;let Z=fW(Q);if(Z===void 0)throw Error("THREE.MathUtils: Invalid component type.");return Math.round(J*Z)}var l6={DEG2RAD:j6,RAD2DEG:v6,generateUUID:g9,clamp:a0,euclideanModulo:AX,mapLinear:aE,inverseLerp:rE,lerp:DQ,damp:tE,pingpong:eE,smoothstep:JF,smootherstep:QF,randInt:ZF,randFloat:$F,randFloatSpread:WF,seededRandom:KF,degToRad:HF,radToDeg:XF,isPowerOfTwo:YF,ceilPowerOfTwo:UF,floorPowerOfTwo:jQ,setQuaternionFromProperEuler:GF,normalize:CX,denormalize:kX};class J0{static{this.prototype.isVector2=!0}constructor(J=0,Q=0){this.x=J,this.y=Q}get width(){return this.x}set width(J){this.x=J}get height(){return this.y}set height(J){this.y=J}set(J,Q){return this.x=J,this.y=Q,this}setScalar(J){return this.x=J,this.y=J,this}setX(J){return this.x=J,this}setY(J){return this.y=J,this}setComponent(J,Q){switch(J){case 0:this.x=Q;break;case 1:this.y=Q;break;default:throw Error("THREE.Vector2: index is out of range: "+J)}return this}getComponent(J){switch(J){case 0:return this.x;case 1:return this.y;default:throw Error("THREE.Vector2: index is out of range: "+J)}}clone(){return new this.constructor(this.x,this.y)}copy(J){return this.x=J.x,this.y=J.y,this}add(J){return this.x+=J.x,this.y+=J.y,this}addScalar(J){return this.x+=J,this.y+=J,this}addVectors(J,Q){return this.x=J.x+Q.x,this.y=J.y+Q.y,this}addScaledVector(J,Q){return this.x+=J.x*Q,this.y+=J.y*Q,this}sub(J){return this.x-=J.x,this.y-=J.y,this}subScalar(J){return this.x-=J,this.y-=J,this}subVectors(J,Q){return this.x=J.x-Q.x,this.y=J.y-Q.y,this}multiply(J){return this.x*=J.x,this.y*=J.y,this}multiplyScalar(J){return this.x*=J,this.y*=J,this}divide(J){return this.x/=J.x,this.y/=J.y,this}divideScalar(J){return this.multiplyScalar(1/J)}applyMatrix3(J){let Q=this.x,Z=this.y,$=J.elements;return this.x=$[0]*Q+$[3]*Z+$[6],this.y=$[1]*Q+$[4]*Z+$[7],this}min(J){return this.x=Math.min(this.x,J.x),this.y=Math.min(this.y,J.y),this}max(J){return this.x=Math.max(this.x,J.x),this.y=Math.max(this.y,J.y),this}clamp(J,Q){return this.x=a0(this.x,J.x,Q.x),this.y=a0(this.y,J.y,Q.y),this}clampScalar(J,Q){return this.x=a0(this.x,J,Q),this.y=a0(this.y,J,Q),this}clampLength(J,Q){let Z=this.length();return this.divideScalar(Z||1).multiplyScalar(a0(Z,J,Q))}floor(){return this.x=Math.floor(this.x),this.y=Math.floor(this.y),this}ceil(){return this.x=Math.ceil(this.x),this.y=Math.ceil(this.y),this}round(){return this.x=Math.round(this.x),this.y=Math.round(this.y),this}roundToZero(){return this.x=Math.trunc(this.x),this.y=Math.trunc(this.y),this}negate(){return this.x=-this.x,this.y=-this.y,this}dot(J){return this.x*J.x+this.y*J.y}cross(J){return this.x*J.y-this.y*J.x}lengthSq(){return this.x*this.x+this.y*this.y}length(){return Math.sqrt(this.x*this.x+this.y*this.y)}manhattanLength(){return Math.abs(this.x)+Math.abs(this.y)}normalize(){return this.divideScalar(this.length()||1)}angle(){return Math.atan2(-this.y,-this.x)+Math.PI}angleTo(J){let Q=Math.sqrt(this.lengthSq()*J.lengthSq());if(Q===0)return Math.PI/2;let Z=this.dot(J)/Q;return Math.acos(a0(Z,-1,1))}distanceTo(J){return Math.sqrt(this.distanceToSquared(J))}distanceToSquared(J){let Q=this.x-J.x,Z=this.y-J.y;return Q*Q+Z*Z}manhattanDistanceTo(J){return Math.abs(this.x-J.x)+Math.abs(this.y-J.y)}setLength(J){return this.normalize().multiplyScalar(J)}lerp(J,Q){return this.x+=(J.x-this.x)*Q,this.y+=(J.y-this.y)*Q,this}lerpVectors(J,Q,Z){return this.x=J.x+(Q.x-J.x)*Z,this.y=J.y+(Q.y-J.y)*Z,this}equals(J){return J.x===this.x&&J.y===this.y}fromArray(J,Q=0){return this.x=J[Q],this.y=J[Q+1],this}toArray(J=[],Q=0){return J[Q]=this.x,J[Q+1]=this.y,J}fromBufferAttribute(J,Q){return this.x=J.getX(Q),this.y=J.getY(Q),this}rotateAround(J,Q){let Z=Math.cos(Q),$=Math.sin(Q),W=this.x-J.x,K=this.y-J.y;return this.x=W*Z-K*$+J.x,this.y=W*$+K*Z+J.y,this}random(){return this.x=Math.random(),this.y=Math.random(),this}*[Symbol.iterator](){yield this.x,yield this.y}}class jJ{constructor(J=0,Q=0,Z=0,$=1){this.isQuaternion=!0,this._x=J,this._y=Q,this._z=Z,this._w=$}static slerpFlat(J,Q,Z,$,W,K,H){let X=Z[$+0],Y=Z[$+1],U=Z[$+2],E=Z[$+3],G=W[K+0],N=W[K+1],F=W[K+2],q=W[K+3];if(E!==q||X!==G||Y!==N||U!==F){let R=X*G+Y*N+U*F+E*q;if(R<0)G=-G,N=-N,F=-F,q=-q,R=-R;let O=1-H;if(R<0.9995){let D=Math.acos(R),V=Math.sin(D);O=Math.sin(O*D)/V,H=Math.sin(H*D)/V,X=X*O+G*H,Y=Y*O+N*H,U=U*O+F*H,E=E*O+q*H}else{X=X*O+G*H,Y=Y*O+N*H,U=U*O+F*H,E=E*O+q*H;let D=1/Math.sqrt(X*X+Y*Y+U*U+E*E);X*=D,Y*=D,U*=D,E*=D}}J[Q]=X,J[Q+1]=Y,J[Q+2]=U,J[Q+3]=E}static multiplyQuaternionsFlat(J,Q,Z,$,W,K){let H=Z[$],X=Z[$+1],Y=Z[$+2],U=Z[$+3],E=W[K],G=W[K+1],N=W[K+2],F=W[K+3];return J[Q]=H*F+U*E+X*N-Y*G,J[Q+1]=X*F+U*G+Y*E-H*N,J[Q+2]=Y*F+U*N+H*G-X*E,J[Q+3]=U*F-H*E-X*G-Y*N,J}get x(){return this._x}set x(J){this._x=J,this._onChangeCallback()}get y(){return this._y}set y(J){this._y=J,this._onChangeCallback()}get z(){return this._z}set z(J){this._z=J,this._onChangeCallback()}get w(){return this._w}set w(J){this._w=J,this._onChangeCallback()}set(J,Q,Z,$){return this._x=J,this._y=Q,this._z=Z,this._w=$,this._onChangeCallback(),this}clone(){return new this.constructor(this._x,this._y,this._z,this._w)}copy(J){return this._x=J.x,this._y=J.y,this._z=J.z,this._w=J.w,this._onChangeCallback(),this}setFromEuler(J,Q=!0){let{_x:Z,_y:$,_z:W,_order:K}=J,H=Math.cos,X=Math.sin,Y=H(Z/2),U=H($/2),E=H(W/2),G=X(Z/2),N=X($/2),F=X(W/2);switch(K){case"XYZ":this._x=G*U*E+Y*N*F,this._y=Y*N*E-G*U*F,this._z=Y*U*F+G*N*E,this._w=Y*U*E-G*N*F;break;case"YXZ":this._x=G*U*E+Y*N*F,this._y=Y*N*E-G*U*F,this._z=Y*U*F-G*N*E,this._w=Y*U*E+G*N*F;break;case"ZXY":this._x=G*U*E-Y*N*F,this._y=Y*N*E+G*U*F,this._z=Y*U*F+G*N*E,this._w=Y*U*E-G*N*F;break;case"ZYX":this._x=G*U*E-Y*N*F,this._y=Y*N*E+G*U*F,this._z=Y*U*F-G*N*E,this._w=Y*U*E+G*N*F;break;case"YZX":this._x=G*U*E+Y*N*F,this._y=Y*N*E+G*U*F,this._z=Y*U*F-G*N*E,this._w=Y*U*E-G*N*F;break;case"XZY":this._x=G*U*E-Y*N*F,this._y=Y*N*E-G*U*F,this._z=Y*U*F+G*N*E,this._w=Y*U*E+G*N*F;break;default:k0("Quaternion: .setFromEuler() encountered an unknown order: "+K)}if(Q===!0)this._onChangeCallback();return this}setFromAxisAngle(J,Q){let Z=Q/2,$=Math.sin(Z);return this._x=J.x*$,this._y=J.y*$,this._z=J.z*$,this._w=Math.cos(Z),this._onChangeCallback(),this}setFromRotationMatrix(J){let Q=J.elements,Z=Q[0],$=Q[4],W=Q[8],K=Q[1],H=Q[5],X=Q[9],Y=Q[2],U=Q[6],E=Q[10],G=Z+H+E;if(G>0){let N=0.5/Math.sqrt(G+1);this._w=0.25/N,this._x=(U-X)*N,this._y=(W-Y)*N,this._z=(K-$)*N}else if(Z>H&&Z>E){let N=2*Math.sqrt(1+Z-H-E);this._w=(U-X)/N,this._x=0.25*N,this._y=($+K)/N,this._z=(W+Y)/N}else if(H>E){let N=2*Math.sqrt(1+H-Z-E);this._w=(W-Y)/N,this._x=($+K)/N,this._y=0.25*N,this._z=(X+U)/N}else{let N=2*Math.sqrt(1+E-Z-H);this._w=(K-$)/N,this._x=(W+Y)/N,this._y=(X+U)/N,this._z=0.25*N}return this._onChangeCallback(),this}setFromUnitVectors(J,Q){let Z=J.dot(Q)+1;if(Z<0.00000001)if(Z=0,Math.abs(J.x)>Math.abs(J.z))this._x=-J.y,this._y=J.x,this._z=0,this._w=Z;else this._x=0,this._y=-J.z,this._z=J.y,this._w=Z;else this._x=J.y*Q.z-J.z*Q.y,this._y=J.z*Q.x-J.x*Q.z,this._z=J.x*Q.y-J.y*Q.x,this._w=Z;return this.normalize()}angleTo(J){return 2*Math.acos(Math.abs(a0(this.dot(J),-1,1)))}rotateTowards(J,Q){let Z=this.angleTo(J);if(Z===0)return this;let $=Math.min(1,Q/Z);return this.slerp(J,$),this}identity(){return this.set(0,0,0,1)}invert(){return this.conjugate()}conjugate(){return this._x*=-1,this._y*=-1,this._z*=-1,this._onChangeCallback(),this}dot(J){return this._x*J._x+this._y*J._y+this._z*J._z+this._w*J._w}lengthSq(){return this._x*this._x+this._y*this._y+this._z*this._z+this._w*this._w}length(){return Math.sqrt(this._x*this._x+this._y*this._y+this._z*this._z+this._w*this._w)}normalize(){let J=this.length();if(J===0)this._x=0,this._y=0,this._z=0,this._w=1;else J=1/J,this._x=this._x*J,this._y=this._y*J,this._z=this._z*J,this._w=this._w*J;return this._onChangeCallback(),this}multiply(J){return this.multiplyQuaternions(this,J)}premultiply(J){return this.multiplyQuaternions(J,this)}multiplyQuaternions(J,Q){let{_x:Z,_y:$,_z:W,_w:K}=J,H=Q._x,X=Q._y,Y=Q._z,U=Q._w;return this._x=Z*U+K*H+$*Y-W*X,this._y=$*U+K*X+W*H-Z*Y,this._z=W*U+K*Y+Z*X-$*H,this._w=K*U-Z*H-$*X-W*Y,this._onChangeCallback(),this}slerp(J,Q){let{_x:Z,_y:$,_z:W,_w:K}=J,H=this.dot(J);if(H<0)Z=-Z,$=-$,W=-W,K=-K,H=-H;let X=1-Q;if(H<0.9995){let Y=Math.acos(H),U=Math.sin(Y);X=Math.sin(X*Y)/U,Q=Math.sin(Q*Y)/U,this._x=this._x*X+Z*Q,this._y=this._y*X+$*Q,this._z=this._z*X+W*Q,this._w=this._w*X+K*Q,this._onChangeCallback()}else this._x=this._x*X+Z*Q,this._y=this._y*X+$*Q,this._z=this._z*X+W*Q,this._w=this._w*X+K*Q,this.normalize();return this}slerpQuaternions(J,Q,Z){return this.copy(J).slerp(Q,Z)}random(){let J=2*Math.PI*Math.random(),Q=2*Math.PI*Math.random(),Z=Math.random(),$=Math.sqrt(1-Z),W=Math.sqrt(Z);return this.set($*Math.sin(J),$*Math.cos(J),W*Math.sin(Q),W*Math.cos(Q))}equals(J){return J._x===this._x&&J._y===this._y&&J._z===this._z&&J._w===this._w}fromArray(J,Q=0){return this._x=J[Q],this._y=J[Q+1],this._z=J[Q+2],this._w=J[Q+3],this._onChangeCallback(),this}toArray(J=[],Q=0){return J[Q]=this._x,J[Q+1]=this._y,J[Q+2]=this._z,J[Q+3]=this._w,J}fromBufferAttribute(J,Q){return this._x=J.getX(Q),this._y=J.getY(Q),this._z=J.getZ(Q),this._w=J.getW(Q),this._onChangeCallback(),this}toJSON(){return this.toArray()}_onChange(J){return this._onChangeCallback=J,this}_onChangeCallback(){}*[Symbol.iterator](){yield this._x,yield this._y,yield this._z,yield this._w}}class C{static{this.prototype.isVector3=!0}constructor(J=0,Q=0,Z=0){this.x=J,this.y=Q,this.z=Z}set(J,Q,Z){if(Z===void 0)Z=this.z;return this.x=J,this.y=Q,this.z=Z,this}setScalar(J){return this.x=J,this.y=J,this.z=J,this}setX(J){return this.x=J,this}setY(J){return this.y=J,this}setZ(J){return this.z=J,this}setComponent(J,Q){switch(J){case 0:this.x=Q;break;case 1:this.y=Q;break;case 2:this.z=Q;break;default:throw Error("THREE.Vector3: index is out of range: "+J)}return this}getComponent(J){switch(J){case 0:return this.x;case 1:return this.y;case 2:return this.z;default:throw Error("THREE.Vector3: index is out of range: "+J)}}clone(){return new this.constructor(this.x,this.y,this.z)}copy(J){return this.x=J.x,this.y=J.y,this.z=J.z,this}add(J){return this.x+=J.x,this.y+=J.y,this.z+=J.z,this}addScalar(J){return this.x+=J,this.y+=J,this.z+=J,this}addVectors(J,Q){return this.x=J.x+Q.x,this.y=J.y+Q.y,this.z=J.z+Q.z,this}addScaledVector(J,Q){return this.x+=J.x*Q,this.y+=J.y*Q,this.z+=J.z*Q,this}sub(J){return this.x-=J.x,this.y-=J.y,this.z-=J.z,this}subScalar(J){return this.x-=J,this.y-=J,this.z-=J,this}subVectors(J,Q){return this.x=J.x-Q.x,this.y=J.y-Q.y,this.z=J.z-Q.z,this}multiply(J){return this.x*=J.x,this.y*=J.y,this.z*=J.z,this}multiplyScalar(J){return this.x*=J,this.y*=J,this.z*=J,this}multiplyVectors(J,Q){return this.x=J.x*Q.x,this.y=J.y*Q.y,this.z=J.z*Q.z,this}applyEuler(J){return this.applyQuaternion(MU.setFromEuler(J))}applyAxisAngle(J,Q){return this.applyQuaternion(MU.setFromAxisAngle(J,Q))}applyMatrix3(J){let Q=this.x,Z=this.y,$=this.z,W=J.elements;return this.x=W[0]*Q+W[3]*Z+W[6]*$,this.y=W[1]*Q+W[4]*Z+W[7]*$,this.z=W[2]*Q+W[5]*Z+W[8]*$,this}applyNormalMatrix(J){return this.applyMatrix3(J).normalize()}applyMatrix4(J){let Q=this.x,Z=this.y,$=this.z,W=J.elements,K=1/(W[3]*Q+W[7]*Z+W[11]*$+W[15]);return this.x=(W[0]*Q+W[4]*Z+W[8]*$+W[12])*K,this.y=(W[1]*Q+W[5]*Z+W[9]*$+W[13])*K,this.z=(W[2]*Q+W[6]*Z+W[10]*$+W[14])*K,this}applyQuaternion(J){let Q=this.x,Z=this.y,$=this.z,W=J.x,K=J.y,H=J.z,X=J.w,Y=2*(K*$-H*Z),U=2*(H*Q-W*$),E=2*(W*Z-K*Q);return this.x=Q+X*Y+K*E-H*U,this.y=Z+X*U+H*Y-W*E,this.z=$+X*E+W*U-K*Y,this}project(J){return this.applyMatrix4(J.matrixWorldInverse).applyMatrix4(J.projectionMatrix)}unproject(J){return this.applyMatrix4(J.projectionMatrixInverse).applyMatrix4(J.matrixWorld)}transformDirection(J){let Q=this.x,Z=this.y,$=this.z,W=J.elements;return this.x=W[0]*Q+W[4]*Z+W[8]*$,this.y=W[1]*Q+W[5]*Z+W[9]*$,this.z=W[2]*Q+W[6]*Z+W[10]*$,this.normalize()}divide(J){return this.x/=J.x,this.y/=J.y,this.z/=J.z,this}divideScalar(J){return this.multiplyScalar(1/J)}min(J){return this.x=Math.min(this.x,J.x),this.y=Math.min(this.y,J.y),this.z=Math.min(this.z,J.z),this}max(J){return this.x=Math.max(this.x,J.x),this.y=Math.max(this.y,J.y),this.z=Math.max(this.z,J.z),this}clamp(J,Q){return this.x=a0(this.x,J.x,Q.x),this.y=a0(this.y,J.y,Q.y),this.z=a0(this.z,J.z,Q.z),this}clampScalar(J,Q){return this.x=a0(this.x,J,Q),this.y=a0(this.y,J,Q),this.z=a0(this.z,J,Q),this}clampLength(J,Q){let Z=this.length();return this.divideScalar(Z||1).multiplyScalar(a0(Z,J,Q))}floor(){return this.x=Math.floor(this.x),this.y=Math.floor(this.y),this.z=Math.floor(this.z),this}ceil(){return this.x=Math.ceil(this.x),this.y=Math.ceil(this.y),this.z=Math.ceil(this.z),this}round(){return this.x=Math.round(this.x),this.y=Math.round(this.y),this.z=Math.round(this.z),this}roundToZero(){return this.x=Math.trunc(this.x),this.y=Math.trunc(this.y),this.z=Math.trunc(this.z),this}negate(){return this.x=-this.x,this.y=-this.y,this.z=-this.z,this}dot(J){return this.x*J.x+this.y*J.y+this.z*J.z}lengthSq(){return this.x*this.x+this.y*this.y+this.z*this.z}length(){return Math.sqrt(this.x*this.x+this.y*this.y+this.z*this.z)}manhattanLength(){return Math.abs(this.x)+Math.abs(this.y)+Math.abs(this.z)}normalize(){return this.divideScalar(this.length()||1)}setLength(J){return this.normalize().multiplyScalar(J)}lerp(J,Q){return this.x+=(J.x-this.x)*Q,this.y+=(J.y-this.y)*Q,this.z+=(J.z-this.z)*Q,this}lerpVectors(J,Q,Z){return this.x=J.x+(Q.x-J.x)*Z,this.y=J.y+(Q.y-J.y)*Z,this.z=J.z+(Q.z-J.z)*Z,this}cross(J){return this.crossVectors(this,J)}crossVectors(J,Q){let{x:Z,y:$,z:W}=J,K=Q.x,H=Q.y,X=Q.z;return this.x=$*X-W*H,this.y=W*K-Z*X,this.z=Z*H-$*K,this}projectOnVector(J){let Q=J.lengthSq();if(Q===0)return this.set(0,0,0);let Z=J.dot(this)/Q;return this.copy(J).multiplyScalar(Z)}projectOnPlane(J){return mK.copy(this).projectOnVector(J),this.sub(mK)}reflect(J){return this.sub(mK.copy(J).multiplyScalar(2*this.dot(J)))}angleTo(J){let Q=Math.sqrt(this.lengthSq()*J.lengthSq());if(Q===0)return Math.PI/2;let Z=this.dot(J)/Q;return Math.acos(a0(Z,-1,1))}distanceTo(J){return Math.sqrt(this.distanceToSquared(J))}distanceToSquared(J){let Q=this.x-J.x,Z=this.y-J.y,$=this.z-J.z;return Q*Q+Z*Z+$*$}manhattanDistanceTo(J){return Math.abs(this.x-J.x)+Math.abs(this.y-J.y)+Math.abs(this.z-J.z)}setFromSpherical(J){return this.setFromSphericalCoords(J.radius,J.phi,J.theta)}setFromSphericalCoords(J,Q,Z){let $=Math.sin(Q)*J;return this.x=$*Math.sin(Z),this.y=Math.cos(Q)*J,this.z=$*Math.cos(Z),this}setFromCylindrical(J){return this.setFromCylindricalCoords(J.radius,J.theta,J.y)}setFromCylindricalCoords(J,Q,Z){return this.x=J*Math.sin(Q),this.y=Z,this.z=J*Math.cos(Q),this}setFromMatrixPosition(J){let Q=J.elements;return this.x=Q[12],this.y=Q[13],this.z=Q[14],this}setFromMatrixScale(J){let Q=this.setFromMatrixColumn(J,0).length(),Z=this.setFromMatrixColumn(J,1).length(),$=this.setFromMatrixColumn(J,2).length();return this.x=Q,this.y=Z,this.z=$,this}setFromMatrixColumn(J,Q){return this.fromArray(J.elements,Q*4)}setFromMatrix3Column(J,Q){return this.fromArray(J.elements,Q*3)}setFromEuler(J){return this.x=J._x,this.y=J._y,this.z=J._z,this}setFromColor(J){return this.x=J.r,this.y=J.g,this.z=J.b,this}equals(J){return J.x===this.x&&J.y===this.y&&J.z===this.z}fromArray(J,Q=0){return this.x=J[Q],this.y=J[Q+1],this.z=J[Q+2],this}toArray(J=[],Q=0){return J[Q]=this.x,J[Q+1]=this.y,J[Q+2]=this.z,J}fromBufferAttribute(J,Q){return this.x=J.getX(Q),this.y=J.getY(Q),this.z=J.getZ(Q),this}random(){return this.x=Math.random(),this.y=Math.random(),this.z=Math.random(),this}randomDirection(){let J=Math.random()*Math.PI*2,Q=Math.random()*2-1,Z=Math.sqrt(1-Q*Q);return this.x=Z*Math.cos(J),this.y=Q,this.z=Z*Math.sin(J),this}*[Symbol.iterator](){yield this.x,yield this.y,yield this.z}}var mK=new C,MU=new jJ;class JJ{static{this.prototype.isMatrix3=!0}constructor(J,Q,Z,$,W,K,H,X,Y){if(this.elements=[1,0,0,0,1,0,0,0,1],J!==void 0)this.set(J,Q,Z,$,W,K,H,X,Y)}set(J,Q,Z,$,W,K,H,X,Y){let U=this.elements;return U[0]=J,U[1]=$,U[2]=H,U[3]=Q,U[4]=W,U[5]=X,U[6]=Z,U[7]=K,U[8]=Y,this}identity(){return this.set(1,0,0,0,1,0,0,0,1),this}copy(J){let Q=this.elements,Z=J.elements;return Q[0]=Z[0],Q[1]=Z[1],Q[2]=Z[2],Q[3]=Z[3],Q[4]=Z[4],Q[5]=Z[5],Q[6]=Z[6],Q[7]=Z[7],Q[8]=Z[8],this}extractBasis(J,Q,Z){return J.setFromMatrix3Column(this,0),Q.setFromMatrix3Column(this,1),Z.setFromMatrix3Column(this,2),this}setFromMatrix4(J){let Q=J.elements;return this.set(Q[0],Q[4],Q[8],Q[1],Q[5],Q[9],Q[2],Q[6],Q[10]),this}multiply(J){return this.multiplyMatrices(this,J)}premultiply(J){return this.multiplyMatrices(J,this)}multiplyMatrices(J,Q){let Z=J.elements,$=Q.elements,W=this.elements,K=Z[0],H=Z[3],X=Z[6],Y=Z[1],U=Z[4],E=Z[7],G=Z[2],N=Z[5],F=Z[8],q=$[0],R=$[3],O=$[6],D=$[1],V=$[4],L=$[7],B=$[2],_=$[5],k=$[8];return W[0]=K*q+H*D+X*B,W[3]=K*R+H*V+X*_,W[6]=K*O+H*L+X*k,W[1]=Y*q+U*D+E*B,W[4]=Y*R+U*V+E*_,W[7]=Y*O+U*L+E*k,W[2]=G*q+N*D+F*B,W[5]=G*R+N*V+F*_,W[8]=G*O+N*L+F*k,this}multiplyScalar(J){let Q=this.elements;return Q[0]*=J,Q[3]*=J,Q[6]*=J,Q[1]*=J,Q[4]*=J,Q[7]*=J,Q[2]*=J,Q[5]*=J,Q[8]*=J,this}determinant(){let J=this.elements,Q=J[0],Z=J[1],$=J[2],W=J[3],K=J[4],H=J[5],X=J[6],Y=J[7],U=J[8];return Q*K*U-Q*H*Y-Z*W*U+Z*H*X+$*W*Y-$*K*X}invert(){let J=this.elements,Q=J[0],Z=J[1],$=J[2],W=J[3],K=J[4],H=J[5],X=J[6],Y=J[7],U=J[8],E=U*K-H*Y,G=H*X-U*W,N=Y*W-K*X,F=Q*E+Z*G+$*N;if(F===0)return this.set(0,0,0,0,0,0,0,0,0);let q=1/F;return J[0]=E*q,J[1]=($*Y-U*Z)*q,J[2]=(H*Z-$*K)*q,J[3]=G*q,J[4]=(U*Q-$*X)*q,J[5]=($*W-H*Q)*q,J[6]=N*q,J[7]=(Z*X-Y*Q)*q,J[8]=(K*Q-Z*W)*q,this}transpose(){let J,Q=this.elements;return J=Q[1],Q[1]=Q[3],Q[3]=J,J=Q[2],Q[2]=Q[6],Q[6]=J,J=Q[5],Q[5]=Q[7],Q[7]=J,this}getNormalMatrix(J){return this.setFromMatrix4(J).invert().transpose()}transposeIntoArray(J){let Q=this.elements;return J[0]=Q[0],J[1]=Q[3],J[2]=Q[6],J[3]=Q[1],J[4]=Q[4],J[5]=Q[7],J[6]=Q[2],J[7]=Q[5],J[8]=Q[8],this}setUvTransform(J,Q,Z,$,W,K,H){let X=Math.cos(W),Y=Math.sin(W);return this.set(Z*X,Z*Y,-Z*(X*K+Y*H)+K+J,-$*Y,$*X,-$*(-Y*K+X*H)+H+Q,0,0,1),this}scale(J,Q){return tJ("Matrix3: .scale() is deprecated. Use .makeScale() instead."),this.premultiply(lK.makeScale(J,Q)),this}rotate(J){return tJ("Matrix3: .rotate() is deprecated. Use .makeRotation() instead."),this.premultiply(lK.makeRotation(-J)),this}translate(J,Q){return tJ("Matrix3: .translate() is deprecated. Use .makeTranslation() instead."),this.premultiply(lK.makeTranslation(J,Q)),this}makeTranslation(J,Q){if(J.isVector2)this.set(1,0,J.x,0,1,J.y,0,0,1);else this.set(1,0,J,0,1,Q,0,0,1);return this}makeRotation(J){let Q=Math.cos(J),Z=Math.sin(J);return this.set(Q,-Z,0,Z,Q,0,0,0,1),this}makeScale(J,Q){return this.set(J,0,0,0,Q,0,0,0,1),this}equals(J){let Q=this.elements,Z=J.elements;for(let $=0;$<9;$++)if(Q[$]!==Z[$])return!1;return!0}fromArray(J,Q=0){for(let Z=0;Z<9;Z++)this.elements[Z]=J[Z+Q];return this}toArray(J=[],Q=0){let Z=this.elements;return J[Q]=Z[0],J[Q+1]=Z[1],J[Q+2]=Z[2],J[Q+3]=Z[3],J[Q+4]=Z[4],J[Q+5]=Z[5],J[Q+6]=Z[6],J[Q+7]=Z[7],J[Q+8]=Z[8],J}clone(){return new this.constructor().fromArray(this.elements)}}var lK=new JJ,RU=new JJ().set(0.4123908,0.3575843,0.1804808,0.212639,0.7151687,0.0721923,0.0193308,0.1191948,0.9505322),VU=new JJ().set(3.2409699,-1.5373832,-0.4986108,-0.9692436,1.8759675,0.0415551,0.0556301,-0.203977,1.0569715);function NF(){let J={enabled:!0,workingColorSpace:"srgb-linear",spaces:{},convert:function(W,K,H){if(this.enabled===!1||K===H||!K||!H)return W;if(this.spaces[K].transfer==="srgb")W.r=C8(W.r),W.g=C8(W.g),W.b=C8(W.b);if(this.spaces[K].primaries!==this.spaces[H].primaries)W.applyMatrix3(this.spaces[K].toXYZ),W.applyMatrix3(this.spaces[H].fromXYZ);if(this.spaces[H].transfer==="srgb")W.r=V7(W.r),W.g=V7(W.g),W.b=V7(W.b);return W},workingToColorSpace:function(W,K){return this.convert(W,this.workingColorSpace,K)},colorSpaceToWorking:function(W,K){return this.convert(W,K,this.workingColorSpace)},getPrimaries:function(W){return this.spaces[W].primaries},getTransfer:function(W){if(W==="")return"linear";return this.spaces[W].transfer},getToneMappingMode:function(W){return this.spaces[W].outputColorSpaceConfig.toneMappingMode||"standard"},getLuminanceCoefficients:function(W,K=this.workingColorSpace){return W.fromArray(this.spaces[K].luminanceCoefficients)},define:function(W){Object.assign(this.spaces,W)},_getMatrix:function(W,K,H){return W.copy(this.spaces[H].fromXYZ).multiply(this.spaces[K].toXYZ)},_getDrawingBufferColorSpace:function(W){return this.spaces[W].outputColorSpaceConfig.drawingBufferColorSpace},_getUnpackColorSpace:function(W=this.workingColorSpace){return this.spaces[W].workingColorSpaceConfig.unpackColorSpace}},Q=[0.64,0.33,0.3,0.6,0.15,0.06],Z=[0.2126,0.7152,0.0722],$=[0.3127,0.329];return J.define({["srgb-linear"]:{primaries:Q,whitePoint:$,transfer:"linear",toXYZ:RU,fromXYZ:VU,luminanceCoefficients:Z,workingColorSpaceConfig:{unpackColorSpace:"srgb"},outputColorSpaceConfig:{drawingBufferColorSpace:"srgb"}},["srgb"]:{primaries:Q,whitePoint:$,transfer:"srgb",toXYZ:RU,fromXYZ:VU,luminanceCoefficients:Z,outputColorSpaceConfig:{drawingBufferColorSpace:"srgb"}}}),J}var NJ=NF();function C8(J){return J<0.04045?J*0.0773993808:Math.pow(J*0.9478672986+0.0521327014,2.4)}function V7(J){return J<0.0031308?J*12.92:1.055*Math.pow(J,0.41666)-0.055}var r6;class yW{static getDataURL(J,Q="image/png"){if(/^data:/i.test(J.src))return J.src;if(typeof HTMLCanvasElement>"u")return J.src;let Z;if(J instanceof HTMLCanvasElement)Z=J;else{if(r6===void 0)r6=L7("canvas");r6.width=J.width,r6.height=J.height;let $=r6.getContext("2d");if(J instanceof ImageData)$.putImageData(J,0,0);else $.drawImage(J,0,0,J.width,J.height);Z=r6}return Z.toDataURL(Q)}static sRGBToLinear(J){if(typeof HTMLImageElement<"u"&&J instanceof HTMLImageElement||typeof HTMLCanvasElement<"u"&&J instanceof HTMLCanvasElement||typeof ImageBitmap<"u"&&J instanceof ImageBitmap){let Q=L7("canvas");Q.width=J.width,Q.height=J.height;let Z=Q.getContext("2d");Z.drawImage(J,0,0,J.width,J.height);let $=Z.getImageData(0,0,J.width,J.height),W=$.data;for(let K=0;K<W.length;K++)W[K]=C8(W[K]/255)*255;return Z.putImageData($,0,0),Q}else if(J.data){let Q=J.data.slice(0);for(let Z=0;Z<Q.length;Z++)if(Q instanceof Uint8Array||Q instanceof Uint8ClampedArray)Q[Z]=Math.floor(C8(Q[Z]/255)*255);else Q[Z]=C8(Q[Z]);return{data:Q,width:J.width,height:J.height}}else return k0("ImageUtils.sRGBToLinear(): Unsupported image type. No color space conversion applied."),J}}var EF=0;class y9{constructor(J=null){this.isTextureSource=!0,Object.defineProperty(this,"id",{value:EF++}),this.uuid=g9(),this.data=J,this.dataReady=!0,this.version=0}getSize(J){let Q=this.data;if(typeof HTMLVideoElement<"u"&&Q instanceof HTMLVideoElement)J.set(Q.videoWidth,Q.videoHeight,0);else if(typeof VideoFrame<"u"&&Q instanceof VideoFrame)J.set(Q.displayWidth,Q.displayHeight,0);else if(Q!==null)J.set(Q.width||0,Q.height||0,Q.depth||0);else J.set(0,0,0);return J}set needsUpdate(J){if(J===!0)this.version++}toJSON(J){let Q=J===void 0||typeof J==="string";if(!Q&&J.images[this.uuid]!==void 0)return J.images[this.uuid];let Z={uuid:this.uuid,url:""},$=this.data;if($!==null){let W;if(Array.isArray($)){W=[];for(let K=0,H=$.length;K<H;K++)if($[K].isDataTexture)W.push(dK($[K].image));else W.push(dK($[K]))}else W=dK($);Z.url=W}if(!Q)J.images[this.uuid]=Z;return Z}}function dK(J){if(typeof HTMLImageElement<"u"&&J instanceof HTMLImageElement||typeof HTMLCanvasElement<"u"&&J instanceof HTMLCanvasElement||typeof ImageBitmap<"u"&&J instanceof ImageBitmap)return yW.getDataURL(J);else if(J.data)return{data:Array.from(J.data),width:J.width,height:J.height,type:J.data.constructor.name};else return k0("Texture: Unable to serialize Texture."),{}}class TX extends y9{constructor(J=null){tJ('Source: "Source" has been renamed to "TextureSource". Please update your code to use "THREE.TextureSource" instead.');super(J);this.isSource=!0}}var FF=0,uK=new C;class wJ extends T9{constructor(J=wJ.DEFAULT_IMAGE,Q=wJ.DEFAULT_MAPPING,Z=1001,$=1001,W=1006,K=1008,H=1023,X=1009,Y=wJ.DEFAULT_ANISOTROPY,U=""){super();this.isTexture=!0,Object.defineProperty(this,"id",{value:FF++}),this.uuid=g9(),this.name="",this.source=new y9(J),this.mipmaps=[],this.mapping=Q,this.channel=0,this.wrapS=Z,this.wrapT=$,this.magFilter=W,this.minFilter=K,this.anisotropy=Y,this.format=H,this.internalFormat=null,this.type=X,this.offset=new J0(0,0),this.repeat=new J0(1,1),this.center=new J0(0,0),this.rotation=0,this.matrixAutoUpdate=!0,this.matrix=new JJ,this.generateMipmaps=!0,this.mipmapsAutoUpdate=!0,this.premultiplyAlpha=!1,this.flipY=!0,this.unpackAlignment=4,this.colorSpace=U,this.userData={},this.updateRanges=[],this.version=0,this.onUpdate=null,this.renderTarget=null,this.isRenderTargetTexture=!1,this.isArrayTexture=J&&J.depth&&J.depth>1?!0:!1,this.pmremVersion=0,this.isPMREMTexture=!1,this.normalized=!1}get width(){return this.source.getSize(uK).x}get height(){return this.source.getSize(uK).y}get depth(){return this.source.getSize(uK).z}get image(){return this.source.data}set image(J){this.source.data=J}updateMatrix(){this.matrix.setUvTransform(this.offset.x,this.offset.y,this.repeat.x,this.repeat.y,this.rotation,this.center.x,this.center.y)}addUpdateRange(J,Q){this.updateRanges.push({start:J,count:Q})}clearUpdateRanges(){this.updateRanges.length=0}clone(){return new this.constructor().copy(this)}copy(J){return this.name=J.name,this.source=J.source,this.mipmaps=J.mipmaps.slice(0),this.mapping=J.mapping,this.channel=J.channel,this.wrapS=J.wrapS,this.wrapT=J.wrapT,this.magFilter=J.magFilter,this.minFilter=J.minFilter,this.anisotropy=J.anisotropy,this.format=J.format,this.internalFormat=J.internalFormat,this.type=J.type,this.normalized=J.normalized,this.offset.copy(J.offset),this.repeat.copy(J.repeat),this.center.copy(J.center),this.rotation=J.rotation,this.matrixAutoUpdate=J.matrixAutoUpdate,this.matrix.copy(J.matrix),this.generateMipmaps=J.generateMipmaps,this.mipmapsAutoUpdate=J.mipmapsAutoUpdate,this.premultiplyAlpha=J.premultiplyAlpha,this.flipY=J.flipY,this.unpackAlignment=J.unpackAlignment,this.colorSpace=J.colorSpace,this.renderTarget=J.renderTarget,this.isRenderTargetTexture=J.isRenderTargetTexture,this.isPMREMTexture=J.isPMREMTexture,this.isArrayTexture=J.isArrayTexture,this.userData=JSON.parse(JSON.stringify(J.userData)),this.needsUpdate=!0,this}setValues(J){for(let Q in J){let Z=J[Q];if(Z===void 0){k0(`Texture.setValues(): parameter '${Q}' has value of undefined.`);continue}let $=this[Q];if($===void 0){k0(`Texture.setValues(): property '${Q}' does not exist.`);continue}if($&&Z&&($.isVector2&&Z.isVector2))$.copy(Z);else if($&&Z&&($.isVector3&&Z.isVector3))$.copy(Z);else if($&&Z&&($.isMatrix3&&Z.isMatrix3))$.copy(Z);else this[Q]=Z}}toJSON(J){let Q=J===void 0||typeof J==="string";if(!Q&&J.textures[this.uuid]!==void 0)return J.textures[this.uuid];let Z={metadata:{version:4.7,type:"Texture",generator:"Texture.toJSON"},uuid:this.uuid,name:this.name,image:this.source.toJSON(J).uuid,mapping:this.mapping,channel:this.channel,repeat:[this.repeat.x,this.repeat.y],offset:[this.offset.x,this.offset.y],center:[this.center.x,this.center.y],rotation:this.rotation,wrap:[this.wrapS,this.wrapT],format:this.format,internalFormat:this.internalFormat,type:this.type,normalized:this.normalized,colorSpace:this.colorSpace,minFilter:this.minFilter,magFilter:this.magFilter,anisotropy:this.anisotropy,flipY:this.flipY,generateMipmaps:this.generateMipmaps,mipmapsAutoUpdate:this.mipmapsAutoUpdate,premultiplyAlpha:this.premultiplyAlpha,unpackAlignment:this.unpackAlignment};if(Object.keys(this.userData).length>0)Z.userData=this.userData;if(!Q)J.textures[this.uuid]=Z;return Z}dispose(){this.dispatchEvent({type:"dispose"})}transformUv(J){if(this.mapping!==300)return J;if(J.applyMatrix3(this.matrix),J.x<0||J.x>1)switch(this.wrapS){case 1000:J.x=J.x-Math.floor(J.x);break;case 1001:J.x=J.x<0?0:1;break;case 1002:if(Math.abs(Math.floor(J.x)%2)===1)J.x=Math.ceil(J.x)-J.x;else J.x=J.x-Math.floor(J.x);break}if(J.y<0||J.y>1)switch(this.wrapT){case 1000:J.y=J.y-Math.floor(J.y);break;case 1001:J.y=J.y<0?0:1;break;case 1002:if(Math.abs(Math.floor(J.y)%2)===1)J.y=Math.ceil(J.y)-J.y;else J.y=J.y-Math.floor(J.y);break}if(this.flipY)J.y=1-J.y;return J}set needsUpdate(J){if(J===!0)this.version++,this.source.needsUpdate=!0}set needsPMREMUpdate(J){if(J===!0)this.pmremVersion++}}wJ.DEFAULT_IMAGE=null;wJ.DEFAULT_MAPPING=300;wJ.DEFAULT_ANISOTROPY=1;class HJ{static{this.prototype.isVector4=!0}constructor(J=0,Q=0,Z=0,$=1){this.x=J,this.y=Q,this.z=Z,this.w=$}get width(){return this.z}set width(J){this.z=J}get height(){return this.w}set height(J){this.w=J}set(J,Q,Z,$){return this.x=J,this.y=Q,this.z=Z,this.w=$,this}setScalar(J){return this.x=J,this.y=J,this.z=J,this.w=J,this}setX(J){return this.x=J,this}setY(J){return this.y=J,this}setZ(J){return this.z=J,this}setW(J){return this.w=J,this}setComponent(J,Q){switch(J){case 0:this.x=Q;break;case 1:this.y=Q;break;case 2:this.z=Q;break;case 3:this.w=Q;break;default:throw Error("THREE.Vector4: index is out of range: "+J)}return this}getComponent(J){switch(J){case 0:return this.x;case 1:return this.y;case 2:return this.z;case 3:return this.w;default:throw Error("THREE.Vector4: index is out of range: "+J)}}clone(){return new this.constructor(this.x,this.y,this.z,this.w)}copy(J){return this.x=J.x,this.y=J.y,this.z=J.z,this.w=J.w!==void 0?J.w:1,this}add(J){return this.x+=J.x,this.y+=J.y,this.z+=J.z,this.w+=J.w,this}addScalar(J){return this.x+=J,this.y+=J,this.z+=J,this.w+=J,this}addVectors(J,Q){return this.x=J.x+Q.x,this.y=J.y+Q.y,this.z=J.z+Q.z,this.w=J.w+Q.w,this}addScaledVector(J,Q){return this.x+=J.x*Q,this.y+=J.y*Q,this.z+=J.z*Q,this.w+=J.w*Q,this}sub(J){return this.x-=J.x,this.y-=J.y,this.z-=J.z,this.w-=J.w,this}subScalar(J){return this.x-=J,this.y-=J,this.z-=J,this.w-=J,this}subVectors(J,Q){return this.x=J.x-Q.x,this.y=J.y-Q.y,this.z=J.z-Q.z,this.w=J.w-Q.w,this}multiply(J){return this.x*=J.x,this.y*=J.y,this.z*=J.z,this.w*=J.w,this}multiplyScalar(J){return this.x*=J,this.y*=J,this.z*=J,this.w*=J,this}applyMatrix4(J){let Q=this.x,Z=this.y,$=this.z,W=this.w,K=J.elements;return this.x=K[0]*Q+K[4]*Z+K[8]*$+K[12]*W,this.y=K[1]*Q+K[5]*Z+K[9]*$+K[13]*W,this.z=K[2]*Q+K[6]*Z+K[10]*$+K[14]*W,this.w=K[3]*Q+K[7]*Z+K[11]*$+K[15]*W,this}divide(J){return this.x/=J.x,this.y/=J.y,this.z/=J.z,this.w/=J.w,this}divideScalar(J){return this.multiplyScalar(1/J)}setAxisAngleFromQuaternion(J){let Q=a0(J.w,-1,1);this.w=2*Math.acos(Q);let Z=Math.sqrt(1-Q*Q);if(Z<0.0001)this.x=1,this.y=0,this.z=0;else this.x=J.x/Z,this.y=J.y/Z,this.z=J.z/Z;return this}setAxisAngleFromRotationMatrix(J){let Q,Z,$,W,K=0.01,H=0.1,X=J.elements,Y=X[0],U=X[4],E=X[8],G=X[1],N=X[5],F=X[9],q=X[2],R=X[6],O=X[10];if(Math.abs(U-G)<0.01&&Math.abs(E-q)<0.01&&Math.abs(F-R)<0.01){if(Math.abs(U+G)<0.1&&Math.abs(E+q)<0.1&&Math.abs(F+R)<0.1&&Math.abs(Y+N+O-3)<0.1)return this.set(1,0,0,0),this;Q=Math.PI;let V=(Y+1)/2,L=(N+1)/2,B=(O+1)/2,_=(U+G)/4,k=(E+q)/4,M=(F+R)/4;if(V>L&&V>B)if(V<0.01)Z=0,$=0.707106781,W=0.707106781;else Z=Math.sqrt(V),$=_/Z,W=k/Z;else if(L>B)if(L<0.01)Z=0.707106781,$=0,W=0.707106781;else $=Math.sqrt(L),Z=_/$,W=M/$;else if(B<0.01)Z=0.707106781,$=0.707106781,W=0;else W=Math.sqrt(B),Z=k/W,$=M/W;return this.set(Z,$,W,Q),this}let D=Math.sqrt((R-F)*(R-F)+(E-q)*(E-q)+(G-U)*(G-U));if(Math.abs(D)<0.001)D=1;return this.x=(R-F)/D,this.y=(E-q)/D,this.z=(G-U)/D,this.w=Math.acos((Y+N+O-1)/2),this}setFromMatrixPosition(J){let Q=J.elements;return this.x=Q[12],this.y=Q[13],this.z=Q[14],this.w=Q[15],this}min(J){return this.x=Math.min(this.x,J.x),this.y=Math.min(this.y,J.y),this.z=Math.min(this.z,J.z),this.w=Math.min(this.w,J.w),this}max(J){return this.x=Math.max(this.x,J.x),this.y=Math.max(this.y,J.y),this.z=Math.max(this.z,J.z),this.w=Math.max(this.w,J.w),this}clamp(J,Q){return this.x=a0(this.x,J.x,Q.x),this.y=a0(this.y,J.y,Q.y),this.z=a0(this.z,J.z,Q.z),this.w=a0(this.w,J.w,Q.w),this}clampScalar(J,Q){return this.x=a0(this.x,J,Q),this.y=a0(this.y,J,Q),this.z=a0(this.z,J,Q),this.w=a0(this.w,J,Q),this}clampLength(J,Q){let Z=this.length();return this.divideScalar(Z||1).multiplyScalar(a0(Z,J,Q))}floor(){return this.x=Math.floor(this.x),this.y=Math.floor(this.y),this.z=Math.floor(this.z),this.w=Math.floor(this.w),this}ceil(){return this.x=Math.ceil(this.x),this.y=Math.ceil(this.y),this.z=Math.ceil(this.z),this.w=Math.ceil(this.w),this}round(){return this.x=Math.round(this.x),this.y=Math.round(this.y),this.z=Math.round(this.z),this.w=Math.round(this.w),this}roundToZero(){return this.x=Math.trunc(this.x),this.y=Math.trunc(this.y),this.z=Math.trunc(this.z),this.w=Math.trunc(this.w),this}negate(){return this.x=-this.x,this.y=-this.y,this.z=-this.z,this.w=-this.w,this}dot(J){return this.x*J.x+this.y*J.y+this.z*J.z+this.w*J.w}lengthSq(){return this.x*this.x+this.y*this.y+this.z*this.z+this.w*this.w}length(){return Math.sqrt(this.x*this.x+this.y*this.y+this.z*this.z+this.w*this.w)}manhattanLength(){return Math.abs(this.x)+Math.abs(this.y)+Math.abs(this.z)+Math.abs(this.w)}normalize(){return this.divideScalar(this.length()||1)}setLength(J){return this.normalize().multiplyScalar(J)}lerp(J,Q){return this.x+=(J.x-this.x)*Q,this.y+=(J.y-this.y)*Q,this.z+=(J.z-this.z)*Q,this.w+=(J.w-this.w)*Q,this}lerpVectors(J,Q,Z){return this.x=J.x+(Q.x-J.x)*Z,this.y=J.y+(Q.y-J.y)*Z,this.z=J.z+(Q.z-J.z)*Z,this.w=J.w+(Q.w-J.w)*Z,this}equals(J){return J.x===this.x&&J.y===this.y&&J.z===this.z&&J.w===this.w}fromArray(J,Q=0){return this.x=J[Q],this.y=J[Q+1],this.z=J[Q+2],this.w=J[Q+3],this}toArray(J=[],Q=0){return J[Q]=this.x,J[Q+1]=this.y,J[Q+2]=this.z,J[Q+3]=this.w,J}fromBufferAttribute(J,Q){return this.x=J.getX(Q),this.y=J.getY(Q),this.z=J.getZ(Q),this.w=J.getW(Q),this}random(){return this.x=Math.random(),this.y=Math.random(),this.z=Math.random(),this.w=Math.random(),this}*[Symbol.iterator](){yield this.x,yield this.y,yield this.z,yield this.w}}class vQ extends T9{constructor(J=1,Q=1,Z={}){super();Z=Object.assign({generateMipmaps:!1,internalFormat:null,minFilter:1006,depthBuffer:!0,stencilBuffer:!1,resolveColorBuffer:!0,resolveDepthBuffer:!0,resolveStencilBuffer:!0,storeMultisampledColorBuffer:!0,storeMultisampledDepthBuffer:!0,storeMultisampledStencilBuffer:!0,depthTexture:null,samples:0,count:1,depth:1,multiview:!1,useArrayDepthTexture:!1},Z),this.isRenderTarget=!0,this.width=J,this.height=Q,this.depth=Z.depth,this.scissor=new HJ(0,0,J,Q),this.scissorTest=!1,this.viewport=new HJ(0,0,J,Q),this.textures=[];let $=Z.count;for(let W=0;W<$;W++)this.textures[W]=new wJ({width:J,height:Q,depth:Z.depth}),this.textures[W].isRenderTargetTexture=!0,this.textures[W].renderTarget=this;this._setTextureOptions(Z),this.depthBuffer=Z.depthBuffer,this.stencilBuffer=Z.stencilBuffer,this.resolveColorBuffer=Z.resolveColorBuffer,this.resolveDepthBuffer=Z.resolveDepthBuffer,this.resolveStencilBuffer=Z.resolveStencilBuffer,this.storeMultisampledColorBuffer=Z.storeMultisampledColorBuffer,this.storeMultisampledDepthBuffer=Z.storeMultisampledDepthBuffer,this.storeMultisampledStencilBuffer=Z.storeMultisampledStencilBuffer,this._depthTexture=null,this.depthTexture=Z.depthTexture,this.samples=Z.samples,this.multiview=Z.multiview,this.useArrayDepthTexture=Z.useArrayDepthTexture}_setTextureOptions(J={}){let Q={minFilter:1006,generateMipmaps:!1,flipY:!1,internalFormat:null};if(J.mapping!==void 0)Q.mapping=J.mapping;if(J.wrapS!==void 0)Q.wrapS=J.wrapS;if(J.wrapT!==void 0)Q.wrapT=J.wrapT;if(J.wrapR!==void 0)Q.wrapR=J.wrapR;if(J.magFilter!==void 0)Q.magFilter=J.magFilter;if(J.minFilter!==void 0)Q.minFilter=J.minFilter;if(J.format!==void 0)Q.format=J.format;if(J.type!==void 0)Q.type=J.type;if(J.anisotropy!==void 0)Q.anisotropy=J.anisotropy;if(J.colorSpace!==void 0)Q.colorSpace=J.colorSpace;if(J.flipY!==void 0)Q.flipY=J.flipY;if(J.generateMipmaps!==void 0)Q.generateMipmaps=J.generateMipmaps;if(J.mipmapsAutoUpdate!==void 0)Q.mipmapsAutoUpdate=J.mipmapsAutoUpdate;if(J.internalFormat!==void 0)Q.internalFormat=J.internalFormat;for(let Z=0;Z<this.textures.length;Z++)this.textures[Z].setValues(Q)}get texture(){return this.textures[0]}set texture(J){this.textures[0]=J}set depthTexture(J){if(this._depthTexture!==null&&this._depthTexture.renderTarget===this)this._depthTexture.renderTarget=null;if(J!==null&&J.renderTarget===null)J.renderTarget=this;this._depthTexture=J}get depthTexture(){return this._depthTexture}setSize(J,Q,Z=1){if(this.width!==J||this.height!==Q||this.depth!==Z){this.width=J,this.height=Q,this.depth=Z;for(let W=0,K=this.textures.length;W<K;W++){let H=this.textures[W],X=H.images?H.images[0]:H.image;if(X.width=J,X.height=Q,X.depth=Z,H.isData3DTexture!==!0)H.isArrayTexture=X.depth>1}let $=this._depthTexture;if(this.textures.length===0&&$!==null&&$.renderTarget===this)$.image.width=J,$.image.height=Q,$.image.depth=Z;this.dispose()}this.viewport.set(0,0,J,Q),this.scissor.set(0,0,J,Q)}clone(){return new this.constructor().copy(this)}copy(J){this.width=J.width,this.height=J.height,this.depth=J.depth,this.scissor.copy(J.scissor),this.scissorTest=J.scissorTest,this.viewport.copy(J.viewport),this.textures.length=0;for(let Q=0,Z=J.textures.length;Q<Z;Q++){this.textures[Q]=J.textures[Q].clone(),this.textures[Q].isRenderTargetTexture=!0,this.textures[Q].renderTarget=this;let $=Object.assign({},J.textures[Q].image);this.textures[Q].source=new y9($)}if(this.depthBuffer=J.depthBuffer,this.stencilBuffer=J.stencilBuffer,this.resolveColorBuffer=J.resolveColorBuffer,this.resolveDepthBuffer=J.resolveDepthBuffer,this.resolveStencilBuffer=J.resolveStencilBuffer,this.storeMultisampledColorBuffer=J.storeMultisampledColorBuffer,this.storeMultisampledDepthBuffer=J.storeMultisampledDepthBuffer,this.storeMultisampledStencilBuffer=J.storeMultisampledStencilBuffer,J.depthTexture!==null)if(J.depthTexture.renderTarget===J){let Q=J.depthTexture.clone();Q.renderTarget=null,this.depthTexture=Q}else this.depthTexture=J.depthTexture;else this.depthTexture=null;return this.samples=J.samples,this.multiview=J.multiview,this.useArrayDepthTexture=J.useArrayDepthTexture,this}dispose(){this.dispatchEvent({type:"dispose"})}}class CJ extends vQ{constructor(J=1,Q=1,Z={}){super(J,Q,Z);this.isWebGLRenderTarget=!0}}class w7 extends wJ{constructor(J=null,Q=1,Z=1,$=1){super(null);this.isDataArrayTexture=!0,this.image={data:J,width:Q,height:Z,depth:$},this.magFilter=1003,this.minFilter=1003,this.wrapR=1001,this.generateMipmaps=!1,this.flipY=!1,this.unpackAlignment=1,this.layerUpdates=new Set}copy(J){return super.copy(J),this.wrapR=J.wrapR,this}addLayerUpdate(J){this.layerUpdates.add(J)}clearLayerUpdates(){this.layerUpdates.clear()}}class wX extends CJ{constructor(J=1,Q=1,Z=1,$={}){super(J,Q,$);this.isWebGLArrayRenderTarget=!0,this.depth=Z,this.texture=new w7(null,J,Q,Z),this._setTextureOptions($),this.texture.isRenderTargetTexture=!0}}class S7 extends wJ{constructor(J=null,Q=1,Z=1,$=1){super(null);this.isData3DTexture=!0,this.image={data:J,width:Q,height:Z,depth:$},this.magFilter=1003,this.minFilter=1003,this.wrapR=1001,this.generateMipmaps=!1,this.flipY=!1,this.unpackAlignment=1}copy(J){return super.copy(J),this.wrapR=J.wrapR,this}}class SX extends CJ{constructor(J=1,Q=1,Z=1,$={}){super(J,Q,$);this.isWebGL3DRenderTarget=!0,this.depth=Z,this.texture=new S7(null,J,Q,Z),this._setTextureOptions($),this.texture.isRenderTargetTexture=!0}}class u0{static{this.prototype.isMatrix4=!0}constructor(J,Q,Z,$,W,K,H,X,Y,U,E,G,N,F,q,R){if(this.elements=[1,0,0,0,0,1,0,0,0,0,1,0,0,0,0,1],J!==void 0)this.set(J,Q,Z,$,W,K,H,X,Y,U,E,G,N,F,q,R)}set(J,Q,Z,$,W,K,H,X,Y,U,E,G,N,F,q,R){let O=this.elements;return O[0]=J,O[4]=Q,O[8]=Z,O[12]=$,O[1]=W,O[5]=K,O[9]=H,O[13]=X,O[2]=Y,O[6]=U,O[10]=E,O[14]=G,O[3]=N,O[7]=F,O[11]=q,O[15]=R,this}identity(){return this.set(1,0,0,0,0,1,0,0,0,0,1,0,0,0,0,1),this}clone(){return new u0().fromArray(this.elements)}copy(J){let Q=this.elements,Z=J.elements;return Q[0]=Z[0],Q[1]=Z[1],Q[2]=Z[2],Q[3]=Z[3],Q[4]=Z[4],Q[5]=Z[5],Q[6]=Z[6],Q[7]=Z[7],Q[8]=Z[8],Q[9]=Z[9],Q[10]=Z[10],Q[11]=Z[11],Q[12]=Z[12],Q[13]=Z[13],Q[14]=Z[14],Q[15]=Z[15],this}copyPosition(J){let Q=this.elements,Z=J.elements;return Q[12]=Z[12],Q[13]=Z[13],Q[14]=Z[14],this}setFromMatrix3(J){let Q=J.elements;return this.set(Q[0],Q[3],Q[6],0,Q[1],Q[4],Q[7],0,Q[2],Q[5],Q[8],0,0,0,0,1),this}extractBasis(J,Q,Z){if(this.determinantAffine()===0)return J.set(1,0,0),Q.set(0,1,0),Z.set(0,0,1),this;return J.setFromMatrixColumn(this,0),Q.setFromMatrixColumn(this,1),Z.setFromMatrixColumn(this,2),this}makeBasis(J,Q,Z){return this.set(J.x,Q.x,Z.x,0,J.y,Q.y,Z.y,0,J.z,Q.z,Z.z,0,0,0,0,1),this}extractRotation(J){if(J.determinantAffine()===0)return this.identity();let Q=this.elements,Z=J.elements,$=1/t6.setFromMatrixColumn(J,0).length(),W=1/t6.setFromMatrixColumn(J,1).length(),K=1/t6.setFromMatrixColumn(J,2).length();return Q[0]=Z[0]*$,Q[1]=Z[1]*$,Q[2]=Z[2]*$,Q[3]=0,Q[4]=Z[4]*W,Q[5]=Z[5]*W,Q[6]=Z[6]*W,Q[7]=0,Q[8]=Z[8]*K,Q[9]=Z[9]*K,Q[10]=Z[10]*K,Q[11]=0,Q[12]=0,Q[13]=0,Q[14]=0,Q[15]=1,this}makeRotationFromEuler(J){let Q=this.elements,Z=J.x,$=J.y,W=J.z,K=Math.cos(Z),H=Math.sin(Z),X=Math.cos($),Y=Math.sin($),U=Math.cos(W),E=Math.sin(W);if(J.order==="XYZ"){let G=K*U,N=K*E,F=H*U,q=H*E;Q[0]=X*U,Q[4]=-X*E,Q[8]=Y,Q[1]=N+F*Y,Q[5]=G-q*Y,Q[9]=-H*X,Q[2]=q-G*Y,Q[6]=F+N*Y,Q[10]=K*X}else if(J.order==="YXZ"){let G=X*U,N=X*E,F=Y*U,q=Y*E;Q[0]=G+q*H,Q[4]=F*H-N,Q[8]=K*Y,Q[1]=K*E,Q[5]=K*U,Q[9]=-H,Q[2]=N*H-F,Q[6]=q+G*H,Q[10]=K*X}else if(J.order==="ZXY"){let G=X*U,N=X*E,F=Y*U,q=Y*E;Q[0]=G-q*H,Q[4]=-K*E,Q[8]=F+N*H,Q[1]=N+F*H,Q[5]=K*U,Q[9]=q-G*H,Q[2]=-K*Y,Q[6]=H,Q[10]=K*X}else if(J.order==="ZYX"){let G=K*U,N=K*E,F=H*U,q=H*E;Q[0]=X*U,Q[4]=F*Y-N,Q[8]=G*Y+q,Q[1]=X*E,Q[5]=q*Y+G,Q[9]=N*Y-F,Q[2]=-Y,Q[6]=H*X,Q[10]=K*X}else if(J.order==="YZX"){let G=K*X,N=K*Y,F=H*X,q=H*Y;Q[0]=X*U,Q[4]=q-G*E,Q[8]=F*E+N,Q[1]=E,Q[5]=K*U,Q[9]=-H*U,Q[2]=-Y*U,Q[6]=N*E+F,Q[10]=G-q*E}else if(J.order==="XZY"){let G=K*X,N=K*Y,F=H*X,q=H*Y;Q[0]=X*U,Q[4]=-E,Q[8]=Y*U,Q[1]=G*E+q,Q[5]=K*U,Q[9]=N*E-F,Q[2]=F*E-N,Q[6]=H*U,Q[10]=q*E+G}return Q[3]=0,Q[7]=0,Q[11]=0,Q[12]=0,Q[13]=0,Q[14]=0,Q[15]=1,this}makeRotationFromQuaternion(J){return this.compose(qF,J,DF)}lookAt(J,Q,Z){let $=this.elements;if(_9.subVectors(J,Q),_9.lengthSq()===0)_9.z=1;if(_9.normalize(),c8.crossVectors(Z,_9),c8.lengthSq()===0){if(Math.abs(Z.z)===1)_9.x+=0.0001;else _9.z+=0.0001;_9.normalize(),c8.crossVectors(Z,_9)}return c8.normalize(),bZ.crossVectors(_9,c8),$[0]=c8.x,$[4]=bZ.x,$[8]=_9.x,$[1]=c8.y,$[5]=bZ.y,$[9]=_9.y,$[2]=c8.z,$[6]=bZ.z,$[10]=_9.z,this}multiply(J){return this.multiplyMatrices(this,J)}premultiply(J){return this.multiplyMatrices(J,this)}multiplyMatrices(J,Q){let Z=J.elements,$=Q.elements,W=this.elements,K=Z[0],H=Z[4],X=Z[8],Y=Z[12],U=Z[1],E=Z[5],G=Z[9],N=Z[13],F=Z[2],q=Z[6],R=Z[10],O=Z[14],D=Z[3],V=Z[7],L=Z[11],B=Z[15],_=$[0],k=$[4],M=$[8],I=$[12],A=$[1],j=$[5],S=$[9],v=$[13],f=$[2],y=$[6],m=$[10],s=$[14],h=$[3],e=$[7],c=$[11],i=$[15];return W[0]=K*_+H*A+X*f+Y*h,W[4]=K*k+H*j+X*y+Y*e,W[8]=K*M+H*S+X*m+Y*c,W[12]=K*I+H*v+X*s+Y*i,W[1]=U*_+E*A+G*f+N*h,W[5]=U*k+E*j+G*y+N*e,W[9]=U*M+E*S+G*m+N*c,W[13]=U*I+E*v+G*s+N*i,W[2]=F*_+q*A+R*f+O*h,W[6]=F*k+q*j+R*y+O*e,W[10]=F*M+q*S+R*m+O*c,W[14]=F*I+q*v+R*s+O*i,W[3]=D*_+V*A+L*f+B*h,W[7]=D*k+V*j+L*y+B*e,W[11]=D*M+V*S+L*m+B*c,W[15]=D*I+V*v+L*s+B*i,this}multiplyScalar(J){let Q=this.elements;return Q[0]*=J,Q[4]*=J,Q[8]*=J,Q[12]*=J,Q[1]*=J,Q[5]*=J,Q[9]*=J,Q[13]*=J,Q[2]*=J,Q[6]*=J,Q[10]*=J,Q[14]*=J,Q[3]*=J,Q[7]*=J,Q[11]*=J,Q[15]*=J,this}determinant(){let J=this.elements,Q=J[0],Z=J[4],$=J[8],W=J[12],K=J[1],H=J[5],X=J[9],Y=J[13],U=J[2],E=J[6],G=J[10],N=J[14],F=J[3],q=J[7],R=J[11],O=J[15],D=X*N-Y*G,V=H*N-Y*E,L=H*G-X*E,B=K*N-Y*U,_=K*G-X*U,k=K*E-H*U;return Q*(q*D-R*V+O*L)-Z*(F*D-R*B+O*_)+$*(F*V-q*B+O*k)-W*(F*L-q*_+R*k)}determinantAffine(){let J=this.elements,Q=J[0],Z=J[4],$=J[8],W=J[1],K=J[5],H=J[9],X=J[2],Y=J[6],U=J[10];return Q*(K*U-H*Y)-Z*(W*U-H*X)+$*(W*Y-K*X)}transpose(){let J=this.elements,Q;return Q=J[1],J[1]=J[4],J[4]=Q,Q=J[2],J[2]=J[8],J[8]=Q,Q=J[6],J[6]=J[9],J[9]=Q,Q=J[3],J[3]=J[12],J[12]=Q,Q=J[7],J[7]=J[13],J[13]=Q,Q=J[11],J[11]=J[14],J[14]=Q,this}setPosition(J,Q,Z){let $=this.elements;if(J.isVector3)$[12]=J.x,$[13]=J.y,$[14]=J.z;else $[12]=J,$[13]=Q,$[14]=Z;return this}invert(){let J=this.elements,Q=J[0],Z=J[1],$=J[2],W=J[3],K=J[4],H=J[5],X=J[6],Y=J[7],U=J[8],E=J[9],G=J[10],N=J[11],F=J[12],q=J[13],R=J[14],O=J[15],D=Q*H-Z*K,V=Q*X-$*K,L=Q*Y-W*K,B=Z*X-$*H,_=Z*Y-W*H,k=$*Y-W*X,M=U*q-E*F,I=U*R-G*F,A=U*O-N*F,j=E*R-G*q,S=E*O-N*q,v=G*O-N*R,f=D*v-V*S+L*j+B*A-_*I+k*M;if(f===0)return this.set(0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0);let y=1/f;return J[0]=(H*v-X*S+Y*j)*y,J[1]=($*S-Z*v-W*j)*y,J[2]=(q*k-R*_+O*B)*y,J[3]=(G*_-E*k-N*B)*y,J[4]=(X*A-K*v-Y*I)*y,J[5]=(Q*v-$*A+W*I)*y,J[6]=(R*L-F*k-O*V)*y,J[7]=(U*k-G*L+N*V)*y,J[8]=(K*S-H*A+Y*M)*y,J[9]=(Z*A-Q*S-W*M)*y,J[10]=(F*_-q*L+O*D)*y,J[11]=(E*L-U*_-N*D)*y,J[12]=(H*I-K*j-X*M)*y,J[13]=(Q*j-Z*I+$*M)*y,J[14]=(q*V-F*B-R*D)*y,J[15]=(U*B-E*V+G*D)*y,this}scale(J){let Q=this.elements,Z=J.x,$=J.y,W=J.z;return Q[0]*=Z,Q[4]*=$,Q[8]*=W,Q[1]*=Z,Q[5]*=$,Q[9]*=W,Q[2]*=Z,Q[6]*=$,Q[10]*=W,Q[3]*=Z,Q[7]*=$,Q[11]*=W,this}getMaxScaleOnAxis(){let J=this.elements,Q=J[0]*J[0]+J[1]*J[1]+J[2]*J[2],Z=J[4]*J[4]+J[5]*J[5]+J[6]*J[6],$=J[8]*J[8]+J[9]*J[9]+J[10]*J[10];return Math.sqrt(Math.max(Q,Z,$))}makeTranslation(J,Q,Z){if(J.isVector3)this.set(1,0,0,J.x,0,1,0,J.y,0,0,1,J.z,0,0,0,1);else this.set(1,0,0,J,0,1,0,Q,0,0,1,Z,0,0,0,1);return this}makeRotationX(J){let Q=Math.cos(J),Z=Math.sin(J);return this.set(1,0,0,0,0,Q,-Z,0,0,Z,Q,0,0,0,0,1),this}makeRotationY(J){let Q=Math.cos(J),Z=Math.sin(J);return this.set(Q,0,Z,0,0,1,0,0,-Z,0,Q,0,0,0,0,1),this}makeRotationZ(J){let Q=Math.cos(J),Z=Math.sin(J);return this.set(Q,-Z,0,0,Z,Q,0,0,0,0,1,0,0,0,0,1),this}makeRotationAxis(J,Q){let Z=Math.cos(Q),$=Math.sin(Q),W=1-Z,K=J.x,H=J.y,X=J.z,Y=W*K,U=W*H;return this.set(Y*K+Z,Y*H-$*X,Y*X+$*H,0,Y*H+$*X,U*H+Z,U*X-$*K,0,Y*X-$*H,U*X+$*K,W*X*X+Z,0,0,0,0,1),this}makeScale(J,Q,Z){return this.set(J,0,0,0,0,Q,0,0,0,0,Z,0,0,0,0,1),this}makeShear(J,Q,Z,$,W,K){return this.set(1,Z,W,0,J,1,K,0,Q,$,1,0,0,0,0,1),this}compose(J,Q,Z){let $=this.elements,W=Q._x,K=Q._y,H=Q._z,X=Q._w,Y=W+W,U=K+K,E=H+H,G=W*Y,N=W*U,F=W*E,q=K*U,R=K*E,O=H*E,D=X*Y,V=X*U,L=X*E,B=Z.x,_=Z.y,k=Z.z;return $[0]=(1-(q+O))*B,$[1]=(N+L)*B,$[2]=(F-V)*B,$[3]=0,$[4]=(N-L)*_,$[5]=(1-(G+O))*_,$[6]=(R+D)*_,$[7]=0,$[8]=(F+V)*k,$[9]=(R-D)*k,$[10]=(1-(G+q))*k,$[11]=0,$[12]=J.x,$[13]=J.y,$[14]=J.z,$[15]=1,this}decompose(J,Q,Z){let $=this.elements;J.x=$[12],J.y=$[13],J.z=$[14];let W=this.determinantAffine();if(W===0)return Z.set(1,1,1),Q.identity(),this;let K=t6.set($[0],$[1],$[2]).length(),H=t6.set($[4],$[5],$[6]).length(),X=t6.set($[8],$[9],$[10]).length();if(W<0)K=-K;n9.copy(this);let Y=1/K,U=1/H,E=1/X;return n9.elements[0]*=Y,n9.elements[1]*=Y,n9.elements[2]*=Y,n9.elements[4]*=U,n9.elements[5]*=U,n9.elements[6]*=U,n9.elements[8]*=E,n9.elements[9]*=E,n9.elements[10]*=E,Q.setFromRotationMatrix(n9),Z.x=K,Z.y=H,Z.z=X,this}makePerspective(J,Q,Z,$,W,K,H=2000,X=!1){let Y=this.elements,U=2*W/(Q-J),E=2*W/(Z-$),G=(Q+J)/(Q-J),N=(Z+$)/(Z-$),F,q;if(X)F=W/(K-W),q=K*W/(K-W);else if(H===2000)F=-(K+W)/(K-W),q=-2*K*W/(K-W);else if(H===2001)F=-K/(K-W),q=-K*W/(K-W);else throw Error("THREE.Matrix4.makePerspective(): Invalid coordinate system: "+H);return Y[0]=U,Y[4]=0,Y[8]=G,Y[12]=0,Y[1]=0,Y[5]=E,Y[9]=N,Y[13]=0,Y[2]=0,Y[6]=0,Y[10]=F,Y[14]=q,Y[3]=0,Y[7]=0,Y[11]=-1,Y[15]=0,this}makeOrthographic(J,Q,Z,$,W,K,H=2000,X=!1){let Y=this.elements,U=2/(Q-J),E=2/(Z-$),G=-(Q+J)/(Q-J),N=-(Z+$)/(Z-$),F,q;if(X)F=1/(K-W),q=K/(K-W);else if(H===2000)F=-2/(K-W),q=-(K+W)/(K-W);else if(H===2001)F=-1/(K-W),q=-W/(K-W);else throw Error("THREE.Matrix4.makeOrthographic(): Invalid coordinate system: "+H);return Y[0]=U,Y[4]=0,Y[8]=0,Y[12]=G,Y[1]=0,Y[5]=E,Y[9]=0,Y[13]=N,Y[2]=0,Y[6]=0,Y[10]=F,Y[14]=q,Y[3]=0,Y[7]=0,Y[11]=0,Y[15]=1,this}equals(J){let Q=this.elements,Z=J.elements;for(let $=0;$<16;$++)if(Q[$]!==Z[$])return!1;return!0}fromArray(J,Q=0){for(let Z=0;Z<16;Z++)this.elements[Z]=J[Z+Q];return this}toArray(J=[],Q=0){let Z=this.elements;return J[Q]=Z[0],J[Q+1]=Z[1],J[Q+2]=Z[2],J[Q+3]=Z[3],J[Q+4]=Z[4],J[Q+5]=Z[5],J[Q+6]=Z[6],J[Q+7]=Z[7],J[Q+8]=Z[8],J[Q+9]=Z[9],J[Q+10]=Z[10],J[Q+11]=Z[11],J[Q+12]=Z[12],J[Q+13]=Z[13],J[Q+14]=Z[14],J[Q+15]=Z[15],J}}var t6=new C,n9=new u0,qF=new C(0,0,0),DF=new C(1,1,1),c8=new C,bZ=new C,_9=new C,LU=new u0,BU=new jJ;class q9{constructor(J=0,Q=0,Z=0,$=q9.DEFAULT_ORDER){this.isEuler=!0,this._x=J,this._y=Q,this._z=Z,this._order=$}get x(){return this._x}set x(J){this._x=J,this._onChangeCallback()}get y(){return this._y}set y(J){this._y=J,this._onChangeCallback()}get z(){return this._z}set z(J){this._z=J,this._onChangeCallback()}get order(){return this._order}set order(J){this._order=J,this._onChangeCallback()}set(J,Q,Z,$=this._order){return this._x=J,this._y=Q,this._z=Z,this._order=$,this._onChangeCallback(),this}clone(){return new this.constructor(this._x,this._y,this._z,this._order)}copy(J){return this._x=J._x,this._y=J._y,this._z=J._z,this._order=J._order,this._onChangeCallback(),this}setFromRotationMatrix(J,Q=this._order,Z=!0){let $=J.elements,W=$[0],K=$[4],H=$[8],X=$[1],Y=$[5],U=$[9],E=$[2],G=$[6],N=$[10];switch(Q){case"XYZ":if(this._y=Math.asin(a0(H,-1,1)),Math.abs(H)<0.9999999)this._x=Math.atan2(-U,N),this._z=Math.atan2(-K,W);else this._x=Math.atan2(G,Y),this._z=0;break;case"YXZ":if(this._x=Math.asin(-a0(U,-1,1)),Math.abs(U)<0.9999999)this._y=Math.atan2(H,N),this._z=Math.atan2(X,Y);else this._y=Math.atan2(-E,W),this._z=0;break;case"ZXY":if(this._x=Math.asin(a0(G,-1,1)),Math.abs(G)<0.9999999)this._y=Math.atan2(-E,N),this._z=Math.atan2(-K,Y);else this._y=0,this._z=Math.atan2(X,W);break;case"ZYX":if(this._y=Math.asin(-a0(E,-1,1)),Math.abs(E)<0.9999999)this._x=Math.atan2(G,N),this._z=Math.atan2(X,W);else this._x=0,this._z=Math.atan2(-K,Y);break;case"YZX":if(this._z=Math.asin(a0(X,-1,1)),Math.abs(X)<0.9999999)this._x=Math.atan2(-U,Y),this._y=Math.atan2(-E,W);else this._x=0,this._y=Math.atan2(H,N);break;case"XZY":if(this._z=Math.asin(-a0(K,-1,1)),Math.abs(K)<0.9999999)this._x=Math.atan2(G,Y),this._y=Math.atan2(H,W);else this._x=Math.atan2(-U,N),this._y=0;break;default:k0("Euler: .setFromRotationMatrix() encountered an unknown order: "+Q)}if(this._order=Q,Z===!0)this._onChangeCallback();return this}setFromQuaternion(J,Q,Z){return LU.makeRotationFromQuaternion(J),this.setFromRotationMatrix(LU,Q,Z)}setFromVector3(J,Q=this._order){return this.set(J.x,J.y,J.z,Q)}reorder(J){return BU.setFromEuler(this),this.setFromQuaternion(BU,J)}equals(J){return J._x===this._x&&J._y===this._y&&J._z===this._z&&J._order===this._order}fromArray(J){if(this._x=J[0],this._y=J[1],this._z=J[2],J[3]!==void 0)this._order=J[3];return this._onChangeCallback(),this}toArray(J=[],Q=0){return J[Q]=this._x,J[Q+1]=this._y,J[Q+2]=this._z,J[Q+3]=this._order,J}_onChange(J){return this._onChangeCallback=J,this}_onChangeCallback(){}*[Symbol.iterator](){yield this._x,yield this._y,yield this._z,yield this._order}}q9.DEFAULT_ORDER="XYZ";class j7{constructor(){this.mask=1}set(J){this.mask=(1<<J|0)>>>0}enable(J){this.mask|=1<<J|0}enableAll(){this.mask=-1}toggle(J){this.mask^=1<<J|0}disable(J){this.mask&=~(1<<J|0)}disableAll(){this.mask=0}test(J){return(this.mask&J.mask)!==0}isEnabled(J){return(this.mask&(1<<J|0))!==0}}var OF=0,IU=new C,e6=new jJ,B8=new u0,hZ=new C,ZQ=new C,MF=new C,RF=new jJ,zU=new C(1,0,0),_U=new C(0,1,0),PU=new C(0,0,1),AU={type:"added"},VF={type:"removed"},J7={type:"childadded",child:null},cK={type:"childremoved",child:null},nK=!0,sK=!0;class BJ extends T9{constructor(){super();this.isObject3D=!0,Object.defineProperty(this,"id",{value:OF++}),this.uuid=g9(),this.name="",this.type="Object3D",this.parent=null,this.children=[],this.up=BJ.DEFAULT_UP.clone();let J=new C,Q=new q9,Z=new jJ,$=new C(1,1,1);function W(){Z.setFromEuler(Q,!1)}function K(){Q.setFromQuaternion(Z,void 0,!1)}Q._onChange(W),Z._onChange(K),Object.defineProperties(this,{position:{configurable:!0,enumerable:!0,value:J},rotation:{configurable:!0,enumerable:!0,value:Q},quaternion:{configurable:!0,enumerable:!0,value:Z},scale:{configurable:!0,enumerable:!0,value:$},modelViewMatrix:{value:new u0},normalMatrix:{value:new JJ}}),this.matrix=new u0,this.matrixWorld=new u0,this.matrixAutoUpdate=nK,this.matrixWorldAutoUpdate=sK,this.matrixWorldNeedsUpdate=!1,this.layers=new j7,this.visible=!0,this.castShadow=!1,this.receiveShadow=!1,this.frustumCulled=!0,this.renderOrder=0,this.animations=[],this.customDepthMaterial=void 0,this.customDistanceMaterial=void 0,this.static=!1,this.userData={},this.pivot=null}onBeforeShadow(){}onAfterShadow(){}onBeforeRender(){}onAfterRender(){}applyMatrix4(J){if(this.matrixAutoUpdate)this.updateMatrix();if(this.matrix.premultiply(J),this.matrix.decompose(this.position,this.quaternion,this.scale),this.pivot!==null)this.position.copy(this.pivot).applyMatrix4(this.matrix).sub(this.pivot)}applyQuaternion(J){return this.quaternion.premultiply(J),this}setRotationFromAxisAngle(J,Q){this.quaternion.setFromAxisAngle(J,Q)}setRotationFromEuler(J){this.quaternion.setFromEuler(J,!0)}setRotationFromMatrix(J){this.quaternion.setFromRotationMatrix(J)}setRotationFromQuaternion(J){this.quaternion.copy(J)}rotateOnAxis(J,Q){return e6.setFromAxisAngle(J,Q),this.quaternion.multiply(e6),this}rotateOnWorldAxis(J,Q){return e6.setFromAxisAngle(J,Q),this.quaternion.premultiply(e6),this}rotateX(J){return this.rotateOnAxis(zU,J)}rotateY(J){return this.rotateOnAxis(_U,J)}rotateZ(J){return this.rotateOnAxis(PU,J)}translateOnAxis(J,Q){return IU.copy(J).applyQuaternion(this.quaternion),this.position.add(IU.multiplyScalar(Q)),this}translateX(J){return this.translateOnAxis(zU,J)}translateY(J){return this.translateOnAxis(_U,J)}translateZ(J){return this.translateOnAxis(PU,J)}localToWorld(J){return this.updateWorldMatrix(!0,!1),J.applyMatrix4(this.matrixWorld)}worldToLocal(J){return this.updateWorldMatrix(!0,!1),J.applyMatrix4(B8.copy(this.matrixWorld).invert())}lookAt(J,Q,Z){if(J.isVector3)hZ.copy(J);else hZ.set(J,Q,Z);let $=this.parent;if(this.updateWorldMatrix(!0,!1),ZQ.setFromMatrixPosition(this.matrixWorld),this.isCamera||this.isLight)B8.lookAt(ZQ,hZ,this.up);else B8.lookAt(hZ,ZQ,this.up);if(this.quaternion.setFromRotationMatrix(B8),$)B8.extractRotation($.matrixWorld),e6.setFromRotationMatrix(B8),this.quaternion.premultiply(e6.invert())}add(J){if(arguments.length>1){for(let Q=0;Q<arguments.length;Q++)this.add(arguments[Q]);return this}if(J===this)return m0("Object3D.add: object can't be added as a child of itself.",J),this;if(J&&J.isObject3D)J.removeFromParent(),J.parent=this,this.children.push(J),J.dispatchEvent(AU),J7.child=J,this.dispatchEvent(J7),J7.child=null;else m0("Object3D.add: object not an instance of THREE.Object3D.",J);return this}remove(J){if(arguments.length>1){for(let Z=0;Z<arguments.length;Z++)this.remove(arguments[Z]);return this}let Q=this.children.indexOf(J);if(Q!==-1)J.parent=null,this.children.splice(Q,1),J.dispatchEvent(VF),cK.child=J,this.dispatchEvent(cK),cK.child=null;return this}removeFromParent(){let J=this.parent;if(J!==null)J.remove(this);return this}clear(){return this.remove(...this.children)}attach(J){if(this.updateWorldMatrix(!0,!1),B8.copy(this.matrixWorld).invert(),J.parent!==null)J.parent.updateWorldMatrix(!0,!1),B8.multiply(J.parent.matrixWorld);return J.applyMatrix4(B8),J.removeFromParent(),J.parent=this,this.children.push(J),J.updateWorldMatrix(!1,!0),J.dispatchEvent(AU),J7.child=J,this.dispatchEvent(J7),J7.child=null,this}getObjectById(J){return this.getObjectByProperty("id",J)}getObjectByName(J){return this.getObjectByProperty("name",J)}getObjectByProperty(J,Q){if(this[J]===Q)return this;for(let Z=0,$=this.children.length;Z<$;Z++){let K=this.children[Z].getObjectByProperty(J,Q);if(K!==void 0)return K}return}getObjectsByProperty(J,Q,Z=[]){if(this[J]===Q)Z.push(this);let $=this.children;for(let W=0,K=$.length;W<K;W++)$[W].getObjectsByProperty(J,Q,Z);return Z}getWorldPosition(J){return this.updateWorldMatrix(!0,!1),J.setFromMatrixPosition(this.matrixWorld)}getWorldQuaternion(J){return this.updateWorldMatrix(!0,!1),this.matrixWorld.decompose(ZQ,J,MF),J}getWorldScale(J){return this.updateWorldMatrix(!0,!1),this.matrixWorld.decompose(ZQ,RF,J),J}getWorldDirection(J){this.updateWorldMatrix(!0,!1);let Q=this.matrixWorld.elements;return J.set(Q[8],Q[9],Q[10]).normalize()}raycast(){}intersectsFrustum(){return!0}traverse(J){J(this);let Q=this.children;for(let Z=0,$=Q.length;Z<$;Z++)Q[Z].traverse(J)}traverseVisible(J){if(this.visible===!1)return;J(this);let Q=this.children;for(let Z=0,$=Q.length;Z<$;Z++)Q[Z].traverseVisible(J)}traverseAncestors(J){let Q=this.parent;if(Q!==null)J(Q),Q.traverseAncestors(J)}updateMatrix(){this.matrix.compose(this.position,this.quaternion,this.scale);let J=this.pivot;if(J!==null){let{x:Q,y:Z,z:$}=J,W=this.matrix.elements;W[12]+=Q-W[0]*Q-W[4]*Z-W[8]*$,W[13]+=Z-W[1]*Q-W[5]*Z-W[9]*$,W[14]+=$-W[2]*Q-W[6]*Z-W[10]*$}this.matrixWorldNeedsUpdate=!0}updateMatrixWorld(J){if(this.matrixAutoUpdate)this.updateMatrix();if(this.matrixWorldNeedsUpdate||J){if(this.matrixWorldAutoUpdate===!0)if(this.parent===null)this.matrixWorld.copy(this.matrix);else this.matrixWorld.multiplyMatrices(this.parent.matrixWorld,this.matrix);this.matrixWorldNeedsUpdate=!1,J=!0}let Q=this.children;for(let Z=0,$=Q.length;Z<$;Z++)Q[Z].updateMatrixWorld(J)}updateWorldMatrix(J,Q,Z=!1){let $=this.parent;if(J===!0&&$!==null){if($.updateWorldMatrix(!0,!1)===!0)Z=!0}if(this.matrixAutoUpdate)this.updateMatrix();if(this.matrixWorldNeedsUpdate||Z){if(this.matrixWorldAutoUpdate===!0)if(this.parent===null)this.matrixWorld.copy(this.matrix);else this.matrixWorld.multiplyMatrices(this.parent.matrixWorld,this.matrix);this.matrixWorldNeedsUpdate=!1,Z=!0}if(Q===!0){let W=this.children;for(let K=0,H=W.length;K<H;K++)W[K].updateWorldMatrix(!1,!0,Z)}return Z}toJSON(J){let Q=J===void 0||typeof J==="string",Z={};if(Q)J={geometries:{},materials:{},textures:{},images:{},shapes:{},skeletons:{},animations:{},nodes:{}},Z.metadata={version:4.7,type:"Object",generator:"Object3D.toJSON"};let $={};if($.uuid=this.uuid,$.type=this.type,$.name=this.name,$.castShadow=this.castShadow,$.receiveShadow=this.receiveShadow,$.visible=this.visible,$.frustumCulled=this.frustumCulled,$.renderOrder=this.renderOrder,$.static=this.static,$.matrixAutoUpdate=this.matrixAutoUpdate,$.matrixWorldAutoUpdate=this.matrixWorldAutoUpdate,Object.keys(this.userData).length>0)$.userData=this.userData;if($.layers=this.layers.mask,$.matrix=this.matrix.toArray(),$.up=this.up.toArray(),this.pivot!==null)$.pivot=this.pivot.toArray();if(this.morphTargetDictionary!==void 0)$.morphTargetDictionary=Object.assign({},this.morphTargetDictionary);if(this.morphTargetInfluences!==void 0)$.morphTargetInfluences=this.morphTargetInfluences.slice();if(this.isMesh)$.count=this.count;if(this.isInstancedMesh){if($.type="InstancedMesh",$.instanceMatrix=this.instanceMatrix.toJSON(),this.instanceColor!==null)$.instanceColor=this.instanceColor.toJSON();if(this.morphTexture!==null)$.morphTexture=this.morphTexture.toJSON(J)}if(this.isBatchedMesh){if($.type="BatchedMesh",$.perObjectFrustumCulled=this.perObjectFrustumCulled,$.sortObjects=this.sortObjects,$.drawRanges=this._drawRanges,$.reservedRanges=this._reservedRanges,$.geometryInfo=this._geometryInfo.map((H)=>({...H,boundingBox:H.boundingBox?H.boundingBox.toJSON():void 0,boundingSphere:H.boundingSphere?H.boundingSphere.toJSON():void 0})),$.instanceInfo=this._instanceInfo.map((H)=>({...H})),$.availableInstanceIds=this._availableInstanceIds.slice(),$.availableGeometryIds=this._availableGeometryIds.slice(),$.nextIndexStart=this._nextIndexStart,$.nextVertexStart=this._nextVertexStart,$.geometryCount=this._geometryCount,$.maxInstanceCount=this._maxInstanceCount,$.maxVertexCount=this._maxVertexCount,$.maxIndexCount=this._maxIndexCount,$.geometryInitialized=this._geometryInitialized,$.matricesTexture=this._matricesTexture.toJSON(J),$.indirectTexture=this._indirectTexture.toJSON(J),this._colorsTexture!==null)$.colorsTexture=this._colorsTexture.toJSON(J);if(this.boundingSphere!==null)$.boundingSphere=this.boundingSphere.toJSON();if(this.boundingBox!==null)$.boundingBox=this.boundingBox.toJSON()}function W(H,X){if(H[X.uuid]===void 0)H[X.uuid]=X.toJSON(J);return X.uuid}if(this.isScene){if(this.background){if(this.background.isColor)$.background=this.background.toJSON();else if(this.background.isTexture)$.background=this.background.toJSON(J).uuid}if(this.environment&&this.environment.isTexture&&this.environment.isRenderTargetTexture!==!0)$.environment=this.environment.toJSON(J).uuid}else if(this.isMesh||this.isLine||this.isPoints){$.geometry=W(J.geometries,this.geometry);let H=this.geometry.parameters;if(H!==void 0&&H.shapes!==void 0){let X=H.shapes;if(Array.isArray(X))for(let Y=0,U=X.length;Y<U;Y++){let E=X[Y];W(J.shapes,E)}else W(J.shapes,X)}}if(this.isSkinnedMesh){if($.bindMode=this.bindMode,$.bindMatrix=this.bindMatrix.toArray(),this.skeleton!==void 0)W(J.skeletons,this.skeleton),$.skeleton=this.skeleton.uuid}if(this.material!==void 0)if(Array.isArray(this.material)){let H=[];for(let X=0,Y=this.material.length;X<Y;X++)H.push(W(J.materials,this.material[X]));$.material=H}else $.material=W(J.materials,this.material);if(this.children.length>0){$.children=[];for(let H=0;H<this.children.length;H++)$.children.push(this.children[H].toJSON(J).object)}if(this.animations.length>0){$.animations=[];for(let H=0;H<this.animations.length;H++){let X=this.animations[H];$.animations.push(W(J.animations,X))}}if(Q){let H=K(J.geometries),X=K(J.materials),Y=K(J.textures),U=K(J.images),E=K(J.shapes),G=K(J.skeletons),N=K(J.animations),F=K(J.nodes);if(H.length>0)Z.geometries=H;if(X.length>0)Z.materials=X;if(Y.length>0)Z.textures=Y;if(U.length>0)Z.images=U;if(E.length>0)Z.shapes=E;if(G.length>0)Z.skeletons=G;if(N.length>0)Z.animations=N;if(F.length>0)Z.nodes=F}return Z.object=$,Z;function K(H){let X=[];for(let Y in H){let U=H[Y];delete U.metadata,X.push(U)}return X}}clone(J){return new this.constructor().copy(this,J)}copy(J,Q=!0){if(this.name=J.name,this.up.copy(J.up),this.position.copy(J.position),this.rotation.order=J.rotation.order,this.quaternion.copy(J.quaternion),this.scale.copy(J.scale),this.pivot=J.pivot!==null?J.pivot.clone():null,this.matrix.copy(J.matrix),this.matrixWorld.copy(J.matrixWorld),this.matrixAutoUpdate=J.matrixAutoUpdate,this.matrixWorldAutoUpdate=J.matrixWorldAutoUpdate,this.matrixWorldNeedsUpdate=J.matrixWorldNeedsUpdate,this.layers.mask=J.layers.mask,this.visible=J.visible,this.castShadow=J.castShadow,this.receiveShadow=J.receiveShadow,this.frustumCulled=J.frustumCulled,this.renderOrder=J.renderOrder,this.static=J.static,this.animations=J.animations.slice(),this.userData=JSON.parse(JSON.stringify(J.userData)),Q===!0)for(let Z=0;Z<J.children.length;Z++){let $=J.children[Z];this.add($.clone())}return this}dispose(){this.dispatchEvent({type:"dispose"})}static get DEFAULT_MATRIX_AUTO_UPDATE(){return tJ('Object3D: "DEFAULT_MATRIX_AUTO_UPDATE" has been deprecated. Set "matrixAutoUpdate" per object instead.'),nK}static set DEFAULT_MATRIX_AUTO_UPDATE(J){tJ('Object3D: "DEFAULT_MATRIX_AUTO_UPDATE" has been deprecated. Set "matrixAutoUpdate" per object instead.'),nK=J}static get DEFAULT_MATRIX_WORLD_AUTO_UPDATE(){return tJ('Object3D: "DEFAULT_MATRIX_WORLD_AUTO_UPDATE" has been deprecated. Set "matrixWorldAutoUpdate" per object instead.'),sK}static set DEFAULT_MATRIX_WORLD_AUTO_UPDATE(J){tJ('Object3D: "DEFAULT_MATRIX_WORLD_AUTO_UPDATE" has been deprecated. Set "matrixWorldAutoUpdate" per object instead.'),sK=J}}BJ.DEFAULT_UP=new C(0,1,0);class gJ extends BJ{constructor(){super();this.isGroup=!0,this.type="Group"}}var LF={type:"move"};class v7{constructor(){this._targetRay=null,this._grip=null,this._hand=null}getHandSpace(){if(this._hand===null)this._hand=new gJ,this._hand.matrixAutoUpdate=!1,this._hand.visible=!1,this._hand.joints={},this._hand.inputState={pinching:!1};return this._hand}getTargetRaySpace(){if(this._targetRay===null)this._targetRay=new gJ,this._targetRay.matrixAutoUpdate=!1,this._targetRay.visible=!1,this._targetRay.hasLinearVelocity=!1,this._targetRay.linearVelocity=new C,this._targetRay.hasAngularVelocity=!1,this._targetRay.angularVelocity=new C;return this._targetRay}getGripSpace(){if(this._grip===null)this._grip=new gJ,this._grip.matrixAutoUpdate=!1,this._grip.visible=!1,this._grip.hasLinearVelocity=!1,this._grip.linearVelocity=new C,this._grip.hasAngularVelocity=!1,this._grip.angularVelocity=new C,this._grip.eventsEnabled=!1;return this._grip}dispatchEvent(J){if(this._targetRay!==null)this._targetRay.dispatchEvent(J);if(this._grip!==null)this._grip.dispatchEvent(J);if(this._hand!==null)this._hand.dispatchEvent(J);return this}connect(J){if(J&&J.hand){let Q=this._hand;if(Q)for(let Z of J.hand.values())this._getHandJoint(Q,Z)}return this.dispatchEvent({type:"connected",data:J}),this}disconnect(J){if(this.dispatchEvent({type:"disconnected",data:J}),this._targetRay!==null)this._targetRay.visible=!1;if(this._grip!==null)this._grip.visible=!1;if(this._hand!==null)this._hand.visible=!1;return this}update(J,Q,Z){let $=null,W=null,K=null,H=this._targetRay,X=this._grip,Y=this._hand;if(J&&Q.session.visibilityState!=="visible-blurred"){if(Y&&J.hand){K=!0;for(let q of J.hand.values()){let R=Q.getJointPose(q,Z),O=this._getHandJoint(Y,q);if(R!==null)O.matrix.fromArray(R.transform.matrix),O.matrix.decompose(O.position,O.quaternion,O.scale),O.matrixWorldNeedsUpdate=!0,O.jointRadius=R.radius;O.visible=R!==null}let U=Y.joints["index-finger-tip"],E=Y.joints["thumb-tip"],G=U.position.distanceTo(E.position),N=0.02,F=0.005;if(Y.inputState.pinching&&G>N+F)Y.inputState.pinching=!1,this.dispatchEvent({type:"pinchend",handedness:J.handedness,target:this});else if(!Y.inputState.pinching&&G<=N-F)Y.inputState.pinching=!0,this.dispatchEvent({type:"pinchstart",handedness:J.handedness,target:this})}else if(X!==null&&J.gripSpace){if(W=Q.getPose(J.gripSpace,Z),W!==null){if(X.matrix.fromArray(W.transform.matrix),X.matrix.decompose(X.position,X.quaternion,X.scale),X.matrixWorldNeedsUpdate=!0,W.linearVelocity)X.hasLinearVelocity=!0,X.linearVelocity.copy(W.linearVelocity);else X.hasLinearVelocity=!1;if(W.angularVelocity)X.hasAngularVelocity=!0,X.angularVelocity.copy(W.angularVelocity);else X.hasAngularVelocity=!1;if(X.eventsEnabled)X.dispatchEvent({type:"gripUpdated",data:J,target:this})}}if(H!==null){if($=Q.getPose(J.targetRaySpace,Z),$===null&&W!==null)$=W;if($!==null){if(H.matrix.fromArray($.transform.matrix),H.matrix.decompose(H.position,H.quaternion,H.scale),H.matrixWorldNeedsUpdate=!0,$.linearVelocity)H.hasLinearVelocity=!0,H.linearVelocity.copy($.linearVelocity);else H.hasLinearVelocity=!1;if($.angularVelocity)H.hasAngularVelocity=!0,H.angularVelocity.copy($.angularVelocity);else H.hasAngularVelocity=!1;this.dispatchEvent(LF)}}}if(H!==null)H.visible=$!==null;if(X!==null)X.visible=W!==null;if(Y!==null)Y.visible=K!==null;return this}_getHandJoint(J,Q){if(J.joints[Q.jointName]===void 0){let Z=new gJ;Z.matrixAutoUpdate=!1,Z.visible=!1,J.joints[Q.jointName]=Z,J.add(Z)}return J.joints[Q.jointName]}}var rG={aliceblue:15792383,antiquewhite:16444375,aqua:65535,aquamarine:8388564,azure:15794175,beige:16119260,bisque:16770244,black:0,blanchedalmond:16772045,blue:255,blueviolet:9055202,brown:10824234,burlywood:14596231,cadetblue:6266528,chartreuse:8388352,chocolate:13789470,coral:16744272,cornflowerblue:6591981,cornsilk:16775388,crimson:14423100,cyan:65535,darkblue:139,darkcyan:35723,darkgoldenrod:12092939,darkgray:11119017,darkgreen:25600,darkgrey:11119017,darkkhaki:12433259,darkmagenta:9109643,darkolivegreen:5597999,darkorange:16747520,darkorchid:10040012,darkred:9109504,darksalmon:15308410,darkseagreen:9419919,darkslateblue:4734347,darkslategray:3100495,darkslategrey:3100495,darkturquoise:52945,darkviolet:9699539,deeppink:16716947,deepskyblue:49151,dimgray:6908265,dimgrey:6908265,dodgerblue:2003199,firebrick:11674146,floralwhite:16775920,forestgreen:2263842,fuchsia:16711935,gainsboro:14474460,ghostwhite:16316671,gold:16766720,goldenrod:14329120,gray:8421504,green:32768,greenyellow:11403055,grey:8421504,honeydew:15794160,hotpink:16738740,indianred:13458524,indigo:4915330,ivory:16777200,khaki:15787660,lavender:15132410,lavenderblush:16773365,lawngreen:8190976,lemonchiffon:16775885,lightblue:11393254,lightcoral:15761536,lightcyan:14745599,lightgoldenrodyellow:16448210,lightgray:13882323,lightgreen:9498256,lightgrey:13882323,lightpink:16758465,lightsalmon:16752762,lightseagreen:2142890,lightskyblue:8900346,lightslategray:7833753,lightslategrey:7833753,lightsteelblue:11584734,lightyellow:16777184,lime:65280,limegreen:3329330,linen:16445670,magenta:16711935,maroon:8388608,mediumaquamarine:6737322,mediumblue:205,mediumorchid:12211667,mediumpurple:9662683,mediumseagreen:3978097,mediumslateblue:8087790,mediumspringgreen:64154,mediumturquoise:4772300,mediumvioletred:13047173,midnightblue:1644912,mintcream:16121850,mistyrose:16770273,moccasin:16770229,navajowhite:16768685,navy:128,oldlace:16643558,olive:8421376,olivedrab:7048739,orange:16753920,orangered:16729344,orchid:14315734,palegoldenrod:15657130,palegreen:10025880,paleturquoise:11529966,palevioletred:14381203,papayawhip:16773077,peachpuff:16767673,peru:13468991,pink:16761035,plum:14524637,powderblue:11591910,purple:8388736,rebeccapurple:6697881,red:16711680,rosybrown:12357519,royalblue:4286945,saddlebrown:9127187,salmon:16416882,sandybrown:16032864,seagreen:3050327,seashell:16774638,sienna:10506797,silver:12632256,skyblue:8900331,slateblue:6970061,slategray:7372944,slategrey:7372944,snow:16775930,springgreen:65407,steelblue:4620980,tan:13808780,teal:32896,thistle:14204888,tomato:16737095,turquoise:4251856,violet:15631086,wheat:16113331,white:16777215,whitesmoke:16119285,yellow:16776960,yellowgreen:10145074},s9={h:0,s:0,l:0},B6={h:0,s:0,l:0};function iK(J,Q,Z){if(Z<0)Z+=1;if(Z>1)Z-=1;if(Z<0.16666666666666666)return J+(Q-J)*6*Z;if(Z<0.5)return Q;if(Z<0.6666666666666666)return J+(Q-J)*6*(0.6666666666666666-Z);return J}class S0{constructor(J,Q,Z){return this.isColor=!0,this.r=1,this.g=1,this.b=1,this.set(J,Q,Z)}set(J,Q,Z){if(Q===void 0&&Z===void 0){let $=J;if($&&$.isColor)this.copy($);else if(typeof $==="number")this.setHex($);else if(typeof $==="string")this.setStyle($)}else this.setRGB(J,Q,Z);return this}setScalar(J){return this.r=J,this.g=J,this.b=J,this}setHex(J,Q="srgb"){return J=Math.floor(J),this.r=(J>>16&255)/255,this.g=(J>>8&255)/255,this.b=(J&255)/255,NJ.colorSpaceToWorking(this,Q),this}setRGB(J,Q,Z,$=NJ.workingColorSpace){return this.r=J,this.g=Q,this.b=Z,NJ.colorSpaceToWorking(this,$),this}setHSL(J,Q,Z,$=NJ.workingColorSpace){if(J=AX(J,1),Q=a0(Q,0,1),Z=a0(Z,0,1),Q===0)this.r=this.g=this.b=Z;else{let W=Z<=0.5?Z*(1+Q):Z+Q-Z*Q,K=2*Z-W;this.r=iK(K,W,J+0.3333333333333333),this.g=iK(K,W,J),this.b=iK(K,W,J-0.3333333333333333)}return NJ.colorSpaceToWorking(this,$),this}setStyle(J,Q="srgb"){function Z(W){if(W===void 0)return;if(parseFloat(W)<1)k0("Color: Alpha component of "+J+" will be ignored.")}let $;if($=/^(\w+)\(([^\)]*)\)/.exec(J)){let W,K=$[1],H=$[2];switch(K){case"rgb":case"rgba":if(W=/^\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)\s*(?:,\s*(\d+(?:\.\d+)?|\.\d+)\s*)?$/.exec(H))return Z(W[4]),this.setRGB(Math.min(255,parseInt(W[1],10))/255,Math.min(255,parseInt(W[2],10))/255,Math.min(255,parseInt(W[3],10))/255,Q);if(W=/^\s*(\d+(?:\.\d+)?|\.\d+)\%\s*,\s*(\d+(?:\.\d+)?|\.\d+)\%\s*,\s*(\d+(?:\.\d+)?|\.\d+)\%\s*(?:,\s*(\d+(?:\.\d+)?|\.\d+)\s*)?$/.exec(H))return Z(W[4]),this.setRGB(Math.min(100,parseFloat(W[1]))/100,Math.min(100,parseFloat(W[2]))/100,Math.min(100,parseFloat(W[3]))/100,Q);break;case"hsl":case"hsla":if(W=/^\s*([+-]?(?:\d+(?:\.\d+)?|\.\d+))\s*,\s*(\d+(?:\.\d+)?|\.\d+)\%\s*,\s*(\d+(?:\.\d+)?|\.\d+)\%\s*(?:,\s*(\d+(?:\.\d+)?|\.\d+)\s*)?$/.exec(H))return Z(W[4]),this.setHSL(parseFloat(W[1])/360,parseFloat(W[2])/100,parseFloat(W[3])/100,Q);break;default:k0("Color: Unknown color model "+J)}}else if($=/^\#([A-Fa-f\d]+)$/.exec(J)){let W=$[1],K=W.length;if(K===3)return this.setRGB(parseInt(W.charAt(0),16)/15,parseInt(W.charAt(1),16)/15,parseInt(W.charAt(2),16)/15,Q);else if(K===6)return this.setHex(parseInt(W,16),Q);else k0("Color: Invalid hex color "+J)}else if(J&&J.length>0)return this.setColorName(J,Q);return this}setColorName(J,Q="srgb"){let Z=rG[J.toLowerCase()];if(Z!==void 0)this.setHex(Z,Q);else k0("Color: Unknown color "+J);return this}clone(){return new this.constructor(this.r,this.g,this.b)}copy(J){return this.r=J.r,this.g=J.g,this.b=J.b,this}copySRGBToLinear(J){return this.r=C8(J.r),this.g=C8(J.g),this.b=C8(J.b),this}copyLinearToSRGB(J){return this.r=V7(J.r),this.g=V7(J.g),this.b=V7(J.b),this}convertSRGBToLinear(){return this.copySRGBToLinear(this),this}convertLinearToSRGB(){return this.copyLinearToSRGB(this),this}getHex(J="srgb"){return NJ.workingToColorSpace(K9.copy(this),J),Math.round(a0(K9.r*255,0,255))*65536+Math.round(a0(K9.g*255,0,255))*256+Math.round(a0(K9.b*255,0,255))}getHexString(J="srgb"){return("000000"+this.getHex(J).toString(16)).slice(-6)}getHSL(J,Q=NJ.workingColorSpace){NJ.workingToColorSpace(K9.copy(this),Q);let{r:Z,g:$,b:W}=K9,K=Math.max(Z,$,W),H=Math.min(Z,$,W),X,Y,U=(H+K)/2;if(H===K)X=0,Y=0;else{let E=K-H;switch(Y=U<=0.5?E/(K+H):E/(2-K-H),K){case Z:X=($-W)/E+($<W?6:0);break;case $:X=(W-Z)/E+2;break;case W:X=(Z-$)/E+4;break}X/=6}return J.h=X,J.s=Y,J.l=U,J}getRGB(J,Q=NJ.workingColorSpace){return NJ.workingToColorSpace(K9.copy(this),Q),J.r=K9.r,J.g=K9.g,J.b=K9.b,J}getStyle(J="srgb"){NJ.workingToColorSpace(K9.copy(this),J);let{r:Q,g:Z,b:$}=K9;if(J!=="srgb")return`color(${J} ${Q.toFixed(3)} ${Z.toFixed(3)} ${$.toFixed(3)})`;return`rgb(${Math.round(Q*255)},${Math.round(Z*255)},${Math.round($*255)})`}offsetHSL(J,Q,Z){return this.getHSL(s9),this.setHSL(s9.h+J,s9.s+Q,s9.l+Z)}add(J){return this.r+=J.r,this.g+=J.g,this.b+=J.b,this}addColors(J,Q){return this.r=J.r+Q.r,this.g=J.g+Q.g,this.b=J.b+Q.b,this}addScalar(J){return this.r+=J,this.g+=J,this.b+=J,this}sub(J){return this.r=Math.max(0,this.r-J.r),this.g=Math.max(0,this.g-J.g),this.b=Math.max(0,this.b-J.b),this}multiply(J){return this.r*=J.r,this.g*=J.g,this.b*=J.b,this}multiplyScalar(J){return this.r*=J,this.g*=J,this.b*=J,this}lerp(J,Q){return this.r+=(J.r-this.r)*Q,this.g+=(J.g-this.g)*Q,this.b+=(J.b-this.b)*Q,this}lerpColors(J,Q,Z){return this.r=J.r+(Q.r-J.r)*Z,this.g=J.g+(Q.g-J.g)*Z,this.b=J.b+(Q.b-J.b)*Z,this}lerpHSL(J,Q){if(this.getHSL(s9),J.getHSL(B6),s9.s===0)s9.h=B6.h;if(B6.s===0)B6.h=s9.h;let Z=DQ(s9.h,B6.h,Q),$=DQ(s9.s,B6.s,Q),W=DQ(s9.l,B6.l,Q);return this.setHSL(Z,$,W),this}setFromVector3(J){return this.r=J.x,this.g=J.y,this.b=J.z,this}applyMatrix3(J){let Q=this.r,Z=this.g,$=this.b,W=J.elements;return this.r=W[0]*Q+W[3]*Z+W[6]*$,this.g=W[1]*Q+W[4]*Z+W[7]*$,this.b=W[2]*Q+W[5]*Z+W[8]*$,this}equals(J){return J.r===this.r&&J.g===this.g&&J.b===this.b}fromArray(J,Q=0){return this.r=J[Q],this.g=J[Q+1],this.b=J[Q+2],this}toArray(J=[],Q=0){return J[Q]=this.r,J[Q+1]=this.g,J[Q+2]=this.b,J}fromBufferAttribute(J,Q){return this.r=J.getX(Q),this.g=J.getY(Q),this.b=J.getZ(Q),this}toJSON(){return this.getHex()}*[Symbol.iterator](){yield this.r,yield this.g,yield this.b}}var K9=new S0;S0.NAMES=rG;class fQ{constructor(J,Q=0.00025){this.isFogExp2=!0,this.name="",this.color=new S0(J),this.density=Q}clone(){return new fQ(this.color,this.density)}toJSON(){return{type:"FogExp2",name:this.name,color:this.color.getHex(),density:this.density}}}class yQ{constructor(J,Q=1,Z=1000){this.isFog=!0,this.name="",this.color=new S0(J),this.near=Q,this.far=Z}clone(){return new yQ(this.color,this.near,this.far)}toJSON(){return{type:"Fog",name:this.name,color:this.color.getHex(),near:this.near,far:this.far}}}class Z6 extends BJ{constructor(){super();if(this.isScene=!0,this.type="Scene",this.background=null,this.environment=null,this.fog=null,this.backgroundBlurriness=0,this.backgroundIntensity=1,this.backgroundRotation=new q9,this.environmentIntensity=1,this.environmentRotation=new q9,this.overrideMaterial=null,typeof __THREE_DEVTOOLS__<"u")__THREE_DEVTOOLS__.dispatchEvent(new CustomEvent("observe",{detail:this}))}copy(J,Q){return super.copy(J,Q),this.background=J.background!==null?J.background.clone():null,this.environment=J.environment!==null?J.environment.clone():null,this.fog=J.fog!==null?J.fog.clone():null,this.backgroundBlurriness=J.backgroundBlurriness,this.backgroundIntensity=J.backgroundIntensity,this.backgroundRotation.copy(J.backgroundRotation),this.environmentIntensity=J.environmentIntensity,this.environmentRotation.copy(J.environmentRotation),this.overrideMaterial=J.overrideMaterial!==null?J.overrideMaterial.clone():null,this.matrixAutoUpdate=J.matrixAutoUpdate,this}toJSON(J){let Q=super.toJSON(J);if(this.fog!==null)Q.object.fog=this.fog.toJSON();return Q.object.backgroundBlurriness=this.backgroundBlurriness,Q.object.backgroundIntensity=this.backgroundIntensity,Q.object.backgroundRotation=this.backgroundRotation.toArray(),Q.object.environmentIntensity=this.environmentIntensity,Q.object.environmentRotation=this.environmentRotation.toArray(),Q}}var i9=new C,I8=new C,oK=new C,z8=new C,Q7=new C,Z7=new C,kU=new C,aK=new C,rK=new C,tK=new C,eK=new HJ,JH=new HJ,QH=new HJ;class f9{constructor(J=new C,Q=new C,Z=new C){this.a=J,this.b=Q,this.c=Z}static getNormal(J,Q,Z,$){$.subVectors(Z,Q),i9.subVectors(J,Q),$.cross(i9);let W=$.lengthSq();if(W>0)return $.multiplyScalar(1/Math.sqrt(W));return $.set(0,0,0)}static getBarycoord(J,Q,Z,$,W){i9.subVectors($,Q),I8.subVectors(Z,Q),oK.subVectors(J,Q);let K=i9.dot(i9),H=i9.dot(I8),X=i9.dot(oK),Y=I8.dot(I8),U=I8.dot(oK),E=K*Y-H*H;if(E===0)return W.set(0,0,0),null;let G=1/E,N=(Y*X-H*U)*G,F=(K*U-H*X)*G;return W.set(1-N-F,F,N)}static containsPoint(J,Q,Z,$){if(this.getBarycoord(J,Q,Z,$,z8)===null)return!1;return z8.x>=0&&z8.y>=0&&z8.x+z8.y<=1}static getInterpolation(J,Q,Z,$,W,K,H,X){if(this.getBarycoord(J,Q,Z,$,z8)===null){if(X.x=0,X.y=0,"z"in X)X.z=0;if("w"in X)X.w=0;return null}return X.setScalar(0),X.addScaledVector(W,z8.x),X.addScaledVector(K,z8.y),X.addScaledVector(H,z8.z),X}static getInterpolatedAttribute(J,Q,Z,$,W,K){return eK.setScalar(0),JH.setScalar(0),QH.setScalar(0),eK.fromBufferAttribute(J,Q),JH.fromBufferAttribute(J,Z),QH.fromBufferAttribute(J,$),K.setScalar(0),K.addScaledVector(eK,W.x),K.addScaledVector(JH,W.y),K.addScaledVector(QH,W.z),K}static isFrontFacing(J,Q,Z,$){return i9.subVectors(Z,Q),I8.subVectors(J,Q),i9.cross(I8).dot($)<0}set(J,Q,Z){return this.a.copy(J),this.b.copy(Q),this.c.copy(Z),this}setFromPointsAndIndices(J,Q,Z,$){return this.a.copy(J[Q]),this.b.copy(J[Z]),this.c.copy(J[$]),this}setFromAttributeAndIndices(J,Q,Z,$){return this.a.fromBufferAttribute(J,Q),this.b.fromBufferAttribute(J,Z),this.c.fromBufferAttribute(J,$),this}clone(){return new this.constructor().copy(this)}copy(J){return this.a.copy(J.a),this.b.copy(J.b),this.c.copy(J.c),this}getArea(){return i9.subVectors(this.c,this.b),I8.subVectors(this.a,this.b),i9.cross(I8).length()*0.5}getMidpoint(J){return J.addVectors(this.a,this.b).add(this.c).multiplyScalar(0.3333333333333333)}getNormal(J){return f9.getNormal(this.a,this.b,this.c,J)}getPlane(J){return J.setFromCoplanarPoints(this.a,this.b,this.c)}getBarycoord(J,Q){return f9.getBarycoord(J,this.a,this.b,this.c,Q)}getInterpolation(J,Q,Z,$,W){return f9.getInterpolation(J,this.a,this.b,this.c,Q,Z,$,W)}containsPoint(J){return f9.containsPoint(J,this.a,this.b,this.c)}isFrontFacing(J){return f9.isFrontFacing(this.a,this.b,this.c,J)}intersectsBox(J){return J.intersectsTriangle(this)}closestPointToPoint(J,Q){let Z=this.a,$=this.b,W=this.c,K,H;Q7.subVectors($,Z),Z7.subVectors(W,Z),aK.subVectors(J,Z);let X=Q7.dot(aK),Y=Z7.dot(aK);if(X<=0&&Y<=0)return Q.copy(Z);rK.subVectors(J,$);let U=Q7.dot(rK),E=Z7.dot(rK);if(U>=0&&E<=U)return Q.copy($);let G=X*E-U*Y;if(G<=0&&X>=0&&U<=0&&X-U>0)return K=X/(X-U),Q.copy(Z).addScaledVector(Q7,K);tK.subVectors(J,W);let N=Q7.dot(tK),F=Z7.dot(tK);if(F>=0&&N<=F)return Q.copy(W);let q=N*Y-X*F;if(q<=0&&Y>=0&&F<=0)return H=Y/(Y-F),Q.copy(Z).addScaledVector(Z7,H);let R=U*F-N*E;if(R<=0&&E-U>=0&&N-F>=0)return kU.subVectors(W,$),H=(E-U)/(E-U+(N-F)),Q.copy($).addScaledVector(kU,H);let O=1/(R+q+G);return K=q*O,H=G*O,Q.copy(Z).addScaledVector(Q7,K).addScaledVector(Z7,H)}equals(J){return J.a.equals(this.a)&&J.b.equals(this.b)&&J.c.equals(this.c)}}class oJ{constructor(J=new C(1/0,1/0,1/0),Q=new C(-1/0,-1/0,-1/0)){this.isBox3=!0,this.min=J,this.max=Q}set(J,Q){return this.min.copy(J),this.max.copy(Q),this}setFromArray(J){this.makeEmpty();for(let Q=0,Z=J.length;Q<Z;Q+=3)this.expandByPoint(o9.fromArray(J,Q));return this}setFromBufferAttribute(J){this.makeEmpty();for(let Q=0,Z=J.count;Q<Z;Q++)this.expandByPoint(o9.fromBufferAttribute(J,Q));return this}setFromPoints(J){this.makeEmpty();for(let Q=0,Z=J.length;Q<Z;Q++)this.expandByPoint(J[Q]);return this}setFromCenterAndSize(J,Q){let Z=o9.copy(Q).multiplyScalar(0.5);return this.min.copy(J).sub(Z),this.max.copy(J).add(Z),this}setFromObject(J,Q=!1){return this.makeEmpty(),this.expandByObject(J,Q)}clone(){return new this.constructor().copy(this)}copy(J){return this.min.copy(J.min),this.max.copy(J.max),this}makeEmpty(){return this.min.x=this.min.y=this.min.z=1/0,this.max.x=this.max.y=this.max.z=-1/0,this}isEmpty(){return this.max.x<this.min.x||this.max.y<this.min.y||this.max.z<this.min.z}getCenter(J){return this.isEmpty()?J.set(0,0,0):J.addVectors(this.min,this.max).multiplyScalar(0.5)}getSize(J){return this.isEmpty()?J.set(0,0,0):J.subVectors(this.max,this.min)}expandByPoint(J){return this.min.min(J),this.max.max(J),this}expandByVector(J){return this.min.sub(J),this.max.add(J),this}expandByScalar(J){return this.min.addScalar(-J),this.max.addScalar(J),this}expandByObject(J,Q=!1){J.updateWorldMatrix(!1,!1);let Z=J.geometry;if(Z!==void 0){let W=Z.getAttribute("position");if(Q===!0&&W!==void 0&&J.isInstancedMesh!==!0&&J.isBatchedMesh!==!0)for(let K=0,H=W.count;K<H;K++){if(J.isMesh===!0)J.getVertexPosition(K,o9);else o9.fromBufferAttribute(W,K);o9.applyMatrix4(J.matrixWorld),this.expandByPoint(o9)}else{if(J.boundingBox!==void 0){if(J.boundingBox===null)J.computeBoundingBox();xZ.copy(J.boundingBox)}else{if(Z.boundingBox===null)Z.computeBoundingBox();xZ.copy(Z.boundingBox)}xZ.applyMatrix4(J.matrixWorld),this.union(xZ)}}let $=J.children;for(let W=0,K=$.length;W<K;W++)this.expandByObject($[W],Q);return this}containsPoint(J){return J.x>=this.min.x&&J.x<=this.max.x&&J.y>=this.min.y&&J.y<=this.max.y&&J.z>=this.min.z&&J.z<=this.max.z}containsBox(J){return this.min.x<=J.min.x&&J.max.x<=this.max.x&&this.min.y<=J.min.y&&J.max.y<=this.max.y&&this.min.z<=J.min.z&&J.max.z<=this.max.z}getParameter(J,Q){return Q.set((J.x-this.min.x)/(this.max.x-this.min.x),(J.y-this.min.y)/(this.max.y-this.min.y),(J.z-this.min.z)/(this.max.z-this.min.z))}intersectsBox(J){return J.max.x>=this.min.x&&J.min.x<=this.max.x&&J.max.y>=this.min.y&&J.min.y<=this.max.y&&J.max.z>=this.min.z&&J.min.z<=this.max.z}intersectsSphere(J){if(J.isEmpty())return!1;return this.clampPoint(J.center,o9),o9.distanceToSquared(J.center)<=J.radius*J.radius}intersectsPlane(J){let Q,Z;if(J.normal.x>0)Q=J.normal.x*this.min.x,Z=J.normal.x*this.max.x;else Q=J.normal.x*this.max.x,Z=J.normal.x*this.min.x;if(J.normal.y>0)Q+=J.normal.y*this.min.y,Z+=J.normal.y*this.max.y;else Q+=J.normal.y*this.max.y,Z+=J.normal.y*this.min.y;if(J.normal.z>0)Q+=J.normal.z*this.min.z,Z+=J.normal.z*this.max.z;else Q+=J.normal.z*this.max.z,Z+=J.normal.z*this.min.z;return Q<=-J.constant&&Z>=-J.constant}intersectsTriangle(J){if(this.isEmpty())return!1;if(this.getCenter($Q),pZ.subVectors(this.max,$Q),$7.subVectors(J.a,$Q),W7.subVectors(J.b,$Q),K7.subVectors(J.c,$Q),!ZH(BF,$7,W7,K7,pZ))return!1;n8.subVectors(W7,$7),s8.subVectors(K7,W7),I6.subVectors($7,K7);let Q=[0,-n8.z,n8.y,0,-s8.z,s8.y,0,-I6.z,I6.y,n8.z,0,-n8.x,s8.z,0,-s8.x,I6.z,0,-I6.x,-n8.y,n8.x,0,-s8.y,s8.x,0,-I6.y,I6.x,0];if(!ZH(Q,$7,W7,K7,pZ))return!1;return gZ.crossVectors(n8,s8),Q=[gZ.x,gZ.y,gZ.z],ZH(Q,$7,W7,K7,pZ)}clampPoint(J,Q){return Q.copy(J).clamp(this.min,this.max)}distanceToPoint(J){return this.clampPoint(J,o9).distanceTo(J)}getBoundingSphere(J){if(this.isEmpty())J.makeEmpty();else this.getCenter(J.center),J.radius=this.getSize(o9).length()*0.5;return J}intersect(J){if(this.min.max(J.min),this.max.min(J.max),this.isEmpty())this.makeEmpty();return this}union(J){return this.min.min(J.min),this.max.max(J.max),this}applyMatrix4(J){if(this.isEmpty())return this;return _8[0].set(this.min.x,this.min.y,this.min.z).applyMatrix4(J),_8[1].set(this.min.x,this.min.y,this.max.z).applyMatrix4(J),_8[2].set(this.min.x,this.max.y,this.min.z).applyMatrix4(J),_8[3].set(this.min.x,this.max.y,this.max.z).applyMatrix4(J),_8[4].set(this.max.x,this.min.y,this.min.z).applyMatrix4(J),_8[5].set(this.max.x,this.min.y,this.max.z).applyMatrix4(J),_8[6].set(this.max.x,this.max.y,this.min.z).applyMatrix4(J),_8[7].set(this.max.x,this.max.y,this.max.z).applyMatrix4(J),this.setFromPoints(_8),this}translate(J){return this.min.add(J),this.max.add(J),this}equals(J){return J.min.equals(this.min)&&J.max.equals(this.max)}toJSON(){return{min:this.min.toArray(),max:this.max.toArray()}}fromJSON(J){return this.min.fromArray(J.min),this.max.fromArray(J.max),this}}var _8=[new C,new C,new C,new C,new C,new C,new C,new C],o9=new C,xZ=new oJ,$7=new C,W7=new C,K7=new C,n8=new C,s8=new C,I6=new C,$Q=new C,pZ=new C,gZ=new C,z6=new C,BF=[1,0,0,0,1,0,0,0,1];function ZH(J,Q,Z,$,W){for(let K=0,H=J.length-3;K<=H;K+=3){z6.fromArray(J,K);let X=W.x*Math.abs(z6.x)+W.y*Math.abs(z6.y)+W.z*Math.abs(z6.z),Y=Q.dot(z6),U=Z.dot(z6),E=$.dot(z6);if(Math.max(-Math.max(Y,U,E),Math.min(Y,U,E))>X)return!1}return!0}var lJ=new C,mZ=new J0,IF=0;class EJ extends T9{constructor(J,Q,Z=!1){super();if(Array.isArray(J))throw TypeError("THREE.BufferAttribute: array should be a Typed Array.");this.isBufferAttribute=!0,Object.defineProperty(this,"id",{value:IF++}),this.name="",this.array=J,this.itemSize=Q,this.count=J!==void 0?J.length/Q:0,this.normalized=Z,this.usage=35044,this.updateRanges=[],this.gpuType=1015,this.version=0,this._normalizationScale=J!==void 0?fW(J):void 0}onUploadCallback(){}set needsUpdate(J){if(J===!0)this.version++}setUsage(J){return this.usage=J,this}addUpdateRange(J,Q){this.updateRanges.push({start:J,count:Q})}clearUpdateRanges(){this.updateRanges.length=0}copy(J){return this.name=J.name,this.array=new J.array.constructor(J.array),this.itemSize=J.itemSize,this.count=J.count,this.normalized=J.normalized,this.usage=J.usage,this.gpuType=J.gpuType,this._normalizationScale=J._normalizationScale,this}copyAt(J,Q,Z){J*=this.itemSize,Z*=Q.itemSize;for(let $=0,W=this.itemSize;$<W;$++)this.array[J+$]=Q.array[Z+$];return this}copyArray(J){return this.array.set(J),this}applyMatrix3(J){if(this.itemSize===2)for(let Q=0,Z=this.count;Q<Z;Q++)mZ.fromBufferAttribute(this,Q),mZ.applyMatrix3(J),this.setXY(Q,mZ.x,mZ.y);else if(this.itemSize===3)for(let Q=0,Z=this.count;Q<Z;Q++)lJ.fromBufferAttribute(this,Q),lJ.applyMatrix3(J),this.setXYZ(Q,lJ.x,lJ.y,lJ.z);return this}applyMatrix4(J){for(let Q=0,Z=this.count;Q<Z;Q++)lJ.fromBufferAttribute(this,Q),lJ.applyMatrix4(J),this.setXYZ(Q,lJ.x,lJ.y,lJ.z);return this}applyNormalMatrix(J){for(let Q=0,Z=this.count;Q<Z;Q++)lJ.fromBufferAttribute(this,Q),lJ.applyNormalMatrix(J),this.setXYZ(Q,lJ.x,lJ.y,lJ.z);return this}transformDirection(J){for(let Q=0,Z=this.count;Q<Z;Q++)lJ.fromBufferAttribute(this,Q),lJ.transformDirection(J),this.setXYZ(Q,lJ.x,lJ.y,lJ.z);return this}set(J,Q=0){return this.array.set(J,Q),this}getComponent(J,Q){let Z=this.array[J*this.itemSize+Q];if(this.normalized)Z=this._denormalize(Z);return Z}setComponent(J,Q,Z){if(this.normalized)Z=this._normalize(Z);return this.array[J*this.itemSize+Q]=Z,this}getX(J){let Q=this.array[J*this.itemSize];if(this.normalized)Q=this._denormalize(Q);return Q}setX(J,Q){if(this.normalized)Q=this._normalize(Q);return this.array[J*this.itemSize]=Q,this}getY(J){let Q=this.array[J*this.itemSize+1];if(this.normalized)Q=this._denormalize(Q);return Q}setY(J,Q){if(this.normalized)Q=this._normalize(Q);return this.array[J*this.itemSize+1]=Q,this}getZ(J){let Q=this.array[J*this.itemSize+2];if(this.normalized)Q=this._denormalize(Q);return Q}setZ(J,Q){if(this.normalized)Q=this._normalize(Q);return this.array[J*this.itemSize+2]=Q,this}getW(J){let Q=this.array[J*this.itemSize+3];if(this.normalized)Q=this._denormalize(Q);return Q}setW(J,Q){if(this.normalized)Q=this._normalize(Q);return this.array[J*this.itemSize+3]=Q,this}setXY(J,Q,Z){if(J*=this.itemSize,this.normalized)Q=this._normalize(Q),Z=this._normalize(Z);return this.array[J+0]=Q,this.array[J+1]=Z,this}setXYZ(J,Q,Z,$){if(J*=this.itemSize,this.normalized)Q=this._normalize(Q),Z=this._normalize(Z),$=this._normalize($);return this.array[J+0]=Q,this.array[J+1]=Z,this.array[J+2]=$,this}setXYZW(J,Q,Z,$,W){if(J*=this.itemSize,this.normalized)Q=this._normalize(Q),Z=this._normalize(Z),$=this._normalize($),W=this._normalize(W);return this.array[J+0]=Q,this.array[J+1]=Z,this.array[J+2]=$,this.array[J+3]=W,this}onUpload(J){return this.onUploadCallback=J,this}clone(){return new this.constructor(this.array,this.itemSize).copy(this)}toJSON(){let J={itemSize:this.itemSize,type:this.array.constructor.name,array:Array.from(this.array),normalized:this.normalized};return J.name=this.name,J.usage=this.usage,J.gpuType=this.gpuType,J}dispose(){this.dispatchEvent({type:"dispose"})}_denormalize(J){let Q=this._normalizationScale;return Q!==void 0?Math.max(J/Q,-1):kX(J,this.array)}_normalize(J){let Q=this._normalizationScale;return Q!==void 0?Math.round(J*Q):CX(J,this.array)}}class jX extends EJ{constructor(J,Q,Z){super(new Int8Array(J),Q,Z)}}class vX extends EJ{constructor(J,Q,Z){super(new Uint8Array(J),Q,Z)}}class fX extends EJ{constructor(J,Q,Z){super(new Uint8ClampedArray(J),Q,Z)}}class yX extends EJ{constructor(J,Q,Z){super(new Int16Array(J),Q,Z)}}class bQ extends EJ{constructor(J,Q,Z){super(new Uint16Array(J),Q,Z)}}class bX extends EJ{constructor(J,Q,Z){super(new Int32Array(J),Q,Z)}}class hQ extends EJ{constructor(J,Q,Z){super(new Uint32Array(J),Q,Z)}}class hX extends EJ{constructor(J,Q,Z){if(typeof Float16Array<"u")super(new Float16Array(J),Q,Z);else{tJ("Float16BufferAttribute: Float16Array is not supported. Falling back to Float32Array.");super(new Float32Array(J),Q,Z)}this.isFloat16BufferAttribute=!0}}class q0 extends EJ{constructor(J,Q,Z){super(new Float32Array(J),Q,Z)}}var zF=new oJ,WQ=new C,$H=new C;class mJ{constructor(J=new C,Q=-1){this.isSphere=!0,this.center=J,this.radius=Q}set(J,Q){return this.center.copy(J),this.radius=Q,this}setFromPoints(J,Q){let Z=this.center;if(Q!==void 0)Z.copy(Q);else zF.setFromPoints(J).getCenter(Z);let $=0;for(let W=0,K=J.length;W<K;W++)$=Math.max($,Z.distanceToSquared(J[W]));return this.radius=Math.sqrt($),this}copy(J){return this.center.copy(J.center),this.radius=J.radius,this}isEmpty(){return this.radius<0}makeEmpty(){return this.center.set(0,0,0),this.radius=-1,this}containsPoint(J){return this.radius>=0&&J.distanceToSquared(this.center)<=this.radius*this.radius}distanceToPoint(J){return J.distanceTo(this.center)-this.radius}intersectsSphere(J){if(this.isEmpty()||J.isEmpty())return!1;let Q=this.radius+J.radius;return J.center.distanceToSquared(this.center)<=Q*Q}intersectsBox(J){return J.intersectsSphere(this)}intersectsPlane(J){return Math.abs(J.distanceToPoint(this.center))<=this.radius}clampPoint(J,Q){let Z=this.center.distanceToSquared(J);if(Q.copy(J),Z>this.radius*this.radius)Q.sub(this.center).normalize(),Q.multiplyScalar(this.radius).add(this.center);return Q}getBoundingBox(J){if(this.isEmpty())return J.makeEmpty(),J;return J.set(this.center,this.center),J.expandByScalar(this.radius),J}applyMatrix4(J){return this.center.applyMatrix4(J),this.radius=this.radius*J.getMaxScaleOnAxis(),this}translate(J){return this.center.add(J),this}expandByPoint(J){if(this.isEmpty())return this.center.copy(J),this.radius=0,this;WQ.subVectors(J,this.center);let Q=WQ.lengthSq();if(Q>this.radius*this.radius){let Z=Math.sqrt(Q),$=(Z-this.radius)*0.5;this.center.addScaledVector(WQ,$/Z),this.radius+=$}return this}union(J){if(J.isEmpty())return this;if(this.isEmpty())return this.copy(J),this;if(this.center.equals(J.center)===!0)this.radius=Math.max(this.radius,J.radius);else $H.subVectors(J.center,this.center).setLength(J.radius),this.expandByPoint(WQ.copy(J.center).add($H)),this.expandByPoint(WQ.copy(J.center).sub($H));return this}equals(J){return J.center.equals(this.center)&&J.radius===this.radius}clone(){return new this.constructor().copy(this)}toJSON(){return{radius:this.radius,center:this.center.toArray()}}fromJSON(J){return this.radius=J.radius,this.center.fromArray(J.center),this}}var _F=0,v9=new u0,WH=new BJ,H7=new C,P9=new oJ,KQ=new oJ,U8=new C,lZ=new C,dZ=new C;class i0 extends T9{constructor(){super();this.isBufferGeometry=!0,Object.defineProperty(this,"id",{value:_F++}),this.uuid=g9(),this.name="",this.type="BufferGeometry",this.index=null,this.indirect=null,this.indirectOffset=0,this.attributes={},this.morphAttributes={},this.morphTargetsRelative=!1,this.groups=[],this.boundingBox=null,this.boundingSphere=null,this.drawRange={start:0,count:1/0},this.userData={},this._transformed=!1}getIndex(){return this.index}setIndex(J){if(Array.isArray(J))this.index=new((oE(J))?hQ:bQ)(J,1);else this.index=J;return this}setIndirect(J,Q=0){return this.indirect=J,this.indirectOffset=Q,this}getIndirect(){return this.indirect}getAttribute(J){return this.attributes[J]}setAttribute(J,Q){return this.attributes[J]=Q,this}deleteAttribute(J){return delete this.attributes[J],this}hasAttribute(J){return this.attributes[J]!==void 0}addGroup(J,Q,Z=0){this.groups.push({start:J,count:Q,materialIndex:Z})}clearGroups(){this.groups=[]}setDrawRange(J,Q){this.drawRange.start=J,this.drawRange.count=Q}applyMatrix4(J){let Q=this.attributes.position;if(Q!==void 0)Q.applyMatrix4(J),Q.needsUpdate=!0;let Z=this.attributes.normal;if(Z!==void 0){let W=new JJ().getNormalMatrix(J);Z.applyNormalMatrix(W),Z.needsUpdate=!0}let $=this.attributes.tangent;if($!==void 0)$.transformDirection(J),$.needsUpdate=!0;if(this.boundingBox!==null)this.computeBoundingBox();if(this.boundingSphere!==null)this.computeBoundingSphere();return this._transformed=!0,this}applyQuaternion(J){return v9.makeRotationFromQuaternion(J),this.applyMatrix4(v9),this}rotateX(J){return v9.makeRotationX(J),this.applyMatrix4(v9),this}rotateY(J){return v9.makeRotationY(J),this.applyMatrix4(v9),this}rotateZ(J){return v9.makeRotationZ(J),this.applyMatrix4(v9),this}translate(J,Q,Z){return v9.makeTranslation(J,Q,Z),this.applyMatrix4(v9),this}scale(J,Q,Z){return v9.makeScale(J,Q,Z),this.applyMatrix4(v9),this}lookAt(J){return WH.lookAt(J),WH.updateMatrix(),this.applyMatrix4(WH.matrix),this}center(){return this.computeBoundingBox(),this.boundingBox.getCenter(H7).negate(),this.translate(H7.x,H7.y,H7.z),this}setFromPoints(J){let Q=this.getAttribute("position");if(Q===void 0){let Z=[];for(let $=0,W=J.length;$<W;$++){let K=J[$];Z.push(K.x,K.y,K.z||0)}this.setAttribute("position",new q0(Z,3))}else{let Z=Math.min(J.length,Q.count);for(let $=0;$<Z;$++){let W=J[$];Q.setXYZ($,W.x,W.y,W.z||0)}if(J.length>Q.count)k0("BufferGeometry: Buffer size too small for points data. Use .dispose() and create a new geometry.");Q.needsUpdate=!0}return this}computeBoundingBox(){if(this.boundingBox===null)this.boundingBox=new oJ;let J=this.attributes.position,Q=this.morphAttributes.position;if(J&&J.isGLBufferAttribute){m0("BufferGeometry.computeBoundingBox(): GLBufferAttribute requires a manual bounding box.",this),this.boundingBox.set(new C(-1/0,-1/0,-1/0),new C(1/0,1/0,1/0));return}if(J!==void 0){if(this.boundingBox.setFromBufferAttribute(J),Q)for(let Z=0,$=Q.length;Z<$;Z++){let W=Q[Z];if(P9.setFromBufferAttribute(W),this.morphTargetsRelative)lZ.addVectors(this.boundingBox.min,P9.min),dZ.addVectors(this.boundingBox.max,P9.max),this.boundingBox.expandByPoint(lZ),this.boundingBox.expandByPoint(dZ);else this.boundingBox.expandByPoint(P9.min),this.boundingBox.expandByPoint(P9.max)}}else this.boundingBox.makeEmpty();if(isNaN(this.boundingBox.min.x)||isNaN(this.boundingBox.min.y)||isNaN(this.boundingBox.min.z))m0('BufferGeometry.computeBoundingBox(): Computed min/max have NaN values. The "position" attribute is likely to have NaN values.',this)}computeBoundingSphere(){if(this.boundingSphere===null)this.boundingSphere=new mJ;let J=this.attributes.position,Q=this.morphAttributes.position;if(J&&J.isGLBufferAttribute){m0("BufferGeometry.computeBoundingSphere(): GLBufferAttribute requires a manual bounding sphere.",this),this.boundingSphere.set(new C,1/0);return}if(J){let Z=this.boundingSphere.center;if(P9.setFromBufferAttribute(J),Q)for(let W=0,K=Q.length;W<K;W++){let H=Q[W];if(KQ.setFromBufferAttribute(H),this.morphTargetsRelative)lZ.addVectors(P9.min,KQ.min),dZ.addVectors(P9.max,KQ.max),P9.expandByPoint(lZ),P9.expandByPoint(dZ);else P9.expandByPoint(KQ.min),P9.expandByPoint(KQ.max)}P9.getCenter(Z);let $=0;for(let W=0,K=J.count;W<K;W++)U8.fromBufferAttribute(J,W),$=Math.max($,Z.distanceToSquared(U8));if(Q)for(let W=0,K=Q.length;W<K;W++){let H=Q[W],X=this.morphTargetsRelative;for(let Y=0,U=H.count;Y<U;Y++){if(U8.fromBufferAttribute(H,Y),X)H7.fromBufferAttribute(J,Y),U8.add(H7);$=Math.max($,Z.distanceToSquared(U8))}}if(this.boundingSphere.radius=Math.sqrt($),isNaN(this.boundingSphere.radius))m0('BufferGeometry.computeBoundingSphere(): Computed radius is NaN. The "position" attribute is likely to have NaN values.',this)}}computeTangents(){let J=this.index,Q=this.attributes;if(J===null||Q.position===void 0||Q.normal===void 0||Q.uv===void 0){m0("BufferGeometry: .computeTangents() failed. Missing required attributes (index, position, normal or uv)");return}let{position:Z,normal:$,uv:W}=Q,K=this.getAttribute("tangent");if(K===void 0||K.count!==Z.count)K=new EJ(new Float32Array(4*Z.count),4),this.setAttribute("tangent",K);let H=[],X=[],Y=new Uint8Array(Z.count);for(let I=0;I<Z.count;I++)H[I]=new C,X[I]=new C;let U=new C,E=new C,G=new C,N=new J0,F=new J0,q=new J0,R=new C,O=new C;function D(I,A,j){Y[I]=Y[A]=Y[j]=1,U.fromBufferAttribute(Z,I),E.fromBufferAttribute(Z,A),G.fromBufferAttribute(Z,j),N.fromBufferAttribute(W,I),F.fromBufferAttribute(W,A),q.fromBufferAttribute(W,j),E.sub(U),G.sub(U),F.sub(N),q.sub(N);let S=1/(F.x*q.y-q.x*F.y);if(!isFinite(S))return;R.copy(E).multiplyScalar(q.y).addScaledVector(G,-F.y).multiplyScalar(S),O.copy(G).multiplyScalar(F.x).addScaledVector(E,-q.x).multiplyScalar(S),H[I].add(R),H[A].add(R),H[j].add(R),X[I].add(O),X[A].add(O),X[j].add(O)}let V=this.groups;if(V.length===0)V=[{start:0,count:J.count}];for(let I=0,A=V.length;I<A;++I){let j=V[I],S=j.start,v=j.count;for(let f=S,y=Math.min(J.count,S+v);f<y;f+=3)D(J.getX(f+0),J.getX(f+1),J.getX(f+2))}let L=new C,B=new C,_=new C,k=new C;function M(I){_.fromBufferAttribute($,I),k.copy(_);let A=H[I];if(L.copy(A),L.sub(_.multiplyScalar(_.dot(A))).normalize(),L.lengthSq()===0){if(Math.abs(k.x)<0.9)L.set(1,0,0);else L.set(0,1,0);L.crossVectors(k,L).normalize()}B.crossVectors(k,A);let S=B.dot(X[I])<0?-1:1;K.setXYZW(I,L.x,L.y,L.z,S)}for(let I=0,A=Z.count;I<A;++I)if(Y[I])M(I);this._transformed=!0}computeVertexNormals(){let J=this.index,Q=this.getAttribute("position");if(Q!==void 0){let Z=this.getAttribute("normal");if(Z===void 0||Z.count!==Q.count)Z=new EJ(new Float32Array(Q.count*3),3),this.setAttribute("normal",Z);else for(let G=0,N=Z.count;G<N;G++)Z.setXYZ(G,0,0,0);let $=new C,W=new C,K=new C,H=new C,X=new C,Y=new C,U=new C,E=new C;if(J)for(let G=0,N=J.count;G<N;G+=3){let F=J.getX(G+0),q=J.getX(G+1),R=J.getX(G+2);$.fromBufferAttribute(Q,F),W.fromBufferAttribute(Q,q),K.fromBufferAttribute(Q,R),U.subVectors(K,W),E.subVectors($,W),U.cross(E),H.fromBufferAttribute(Z,F),X.fromBufferAttribute(Z,q),Y.fromBufferAttribute(Z,R),H.add(U),X.add(U),Y.add(U),Z.setXYZ(F,H.x,H.y,H.z),Z.setXYZ(q,X.x,X.y,X.z),Z.setXYZ(R,Y.x,Y.y,Y.z)}else for(let G=0,N=Q.count;G<N;G+=3)$.fromBufferAttribute(Q,G+0),W.fromBufferAttribute(Q,G+1),K.fromBufferAttribute(Q,G+2),U.subVectors(K,W),E.subVectors($,W),U.cross(E),Z.setXYZ(G+0,U.x,U.y,U.z),Z.setXYZ(G+1,U.x,U.y,U.z),Z.setXYZ(G+2,U.x,U.y,U.z);this.normalizeNormals(),Z.needsUpdate=!0}}normalizeNormals(){let J=this.attributes.normal;for(let Q=0,Z=J.count;Q<Z;Q++)U8.fromBufferAttribute(J,Q),U8.normalize(),J.setXYZ(Q,U8.x,U8.y,U8.z)}toNonIndexed(){function J(H,X){let{array:Y,itemSize:U,normalized:E}=H,G=new Y.constructor(X.length*U),N=0,F=0;for(let q=0,R=X.length;q<R;q++){if(H.isInterleavedBufferAttribute)N=X[q]*H.data.stride+H.offset;else N=X[q]*U;for(let O=0;O<U;O++)G[F++]=Y[N++]}return new EJ(G,U,E)}if(this.index===null)return k0("BufferGeometry.toNonIndexed(): BufferGeometry is already non-indexed."),this;let Q=new i0,Z=this.index.array,$=this.attributes;for(let H in $){let X=$[H],Y=J(X,Z);Q.setAttribute(H,Y)}let W=this.morphAttributes;for(let H in W){let X=[],Y=W[H];for(let U=0,E=Y.length;U<E;U++){let G=Y[U],N=J(G,Z);X.push(N)}Q.morphAttributes[H]=X}Q.morphTargetsRelative=this.morphTargetsRelative;let K=this.groups;for(let H=0,X=K.length;H<X;H++){let Y=K[H];Q.addGroup(Y.start,Y.count,Y.materialIndex)}return Q}toJSON(){let J={metadata:{version:4.7,type:"BufferGeometry",generator:"BufferGeometry.toJSON"}};if(J.uuid=this.uuid,J.type=this.parameters!==void 0&&this._transformed===!0?"BufferGeometry":this.type,J.name=this.name,Object.keys(this.userData).length>0)J.userData=this.userData;if(this.parameters!==void 0&&this._transformed!==!0){let X=this.parameters;for(let Y in X)if(X[Y]!==void 0)J[Y]=X[Y];return J}J.data={attributes:{}};let Q=this.index;if(Q!==null)J.data.index={type:Q.array.constructor.name,array:Array.prototype.slice.call(Q.array)};let Z=this.attributes;for(let X in Z){let Y=Z[X];J.data.attributes[X]=Y.toJSON(J.data)}let $={},W=!1;for(let X in this.morphAttributes){let Y=this.morphAttributes[X],U=[];for(let E=0,G=Y.length;E<G;E++){let N=Y[E];U.push(N.toJSON(J.data))}if(U.length>0)$[X]=U,W=!0}if(W)J.data.morphAttributes=$,J.data.morphTargetsRelative=this.morphTargetsRelative;let K=this.groups;if(K.length>0)J.data.groups=JSON.parse(JSON.stringify(K));let H=this.boundingSphere;if(H!==null)J.data.boundingSphere=H.toJSON();return J}clone(){return new this.constructor().copy(this)}copy(J){this.index=null,this.attributes={},this.morphAttributes={},this.groups=[],this.boundingBox=null,this.boundingSphere=null;let Q={};this.name=J.name;let Z=J.index;if(Z!==null)this.setIndex(Z.clone());let $=J.attributes;for(let Y in $){let U=$[Y];this.setAttribute(Y,U.clone(Q))}let W=J.morphAttributes;for(let Y in W){let U=[],E=W[Y];for(let G=0,N=E.length;G<N;G++)U.push(E[G].clone(Q));this.morphAttributes[Y]=U}this.morphTargetsRelative=J.morphTargetsRelative;let K=J.groups;for(let Y=0,U=K.length;Y<U;Y++){let E=K[Y];this.addGroup(E.start,E.count,E.materialIndex)}let H=J.boundingBox;if(H!==null)this.boundingBox=H.clone();let X=J.boundingSphere;if(X!==null)this.boundingSphere=X.clone();return this.drawRange.start=J.drawRange.start,this.drawRange.count=J.drawRange.count,this.userData=J.userData,this._transformed=J._transformed,this}dispose(){this.dispatchEvent({type:"dispose"})}}class f7{constructor(J,Q){this.isInterleavedBuffer=!0,this.array=J,this.stride=Q,this.count=J!==void 0?J.length/Q:0,this.usage=35044,this.updateRanges=[],this.version=0,this.uuid=g9()}onUploadCallback(){}set needsUpdate(J){if(J===!0)this.version++}setUsage(J){return this.usage=J,this}addUpdateRange(J,Q){this.updateRanges.push({start:J,count:Q})}clearUpdateRanges(){this.updateRanges.length=0}copy(J){return this.array=new J.array.constructor(J.array),this.count=J.count,this.stride=J.stride,this.usage=J.usage,this}copyAt(J,Q,Z){J*=this.stride,Z*=Q.stride;for(let $=0,W=this.stride;$<W;$++)this.array[J+$]=Q.array[Z+$];return this}set(J,Q=0){return this.array.set(J,Q),this}clone(J){if(J.arrayBuffers===void 0)J.arrayBuffers={};let Q=CU(this.array);if(J.arrayBuffers[Q]===void 0)J.arrayBuffers[Q]=this.array.slice(0).buffer;let Z=new this.array.constructor(J.arrayBuffers[Q]),$=new this.constructor(Z,this.stride);return $.setUsage(this.usage),$}onUpload(J){return this.onUploadCallback=J,this}toJSON(J){if(J.arrayBuffers===void 0)J.arrayBuffers={};let Q=CU(this.array);if(J.arrayBuffers[Q]===void 0)J.arrayBuffers[Q]=Array.from(new Uint32Array(this.array.slice(0).buffer));let Z={uuid:this.uuid,buffer:Q,type:this.array.constructor.name,stride:this.stride};return Z.usage=this.usage,Z}}function CU(J){if(J.buffer._uuid===void 0)J.buffer._uuid=g9();if(J.byteOffset===0&&J.byteLength===J.buffer.byteLength)return J.buffer._uuid;return J.buffer._uuid+":"+J.byteOffset+":"+J.byteLength}var E9=new C;class r8{constructor(J,Q,Z,$=!1){this.isInterleavedBufferAttribute=!0,this.name="",this.data=J,this.itemSize=Q,this.offset=Z,this.normalized=$,this._normalizationScale=J!==void 0?fW(J.array):void 0}get count(){return this.data.count}get array(){return this.data.array}set needsUpdate(J){this.data.needsUpdate=J}applyMatrix4(J){for(let Q=0,Z=this.data.count;Q<Z;Q++)E9.fromBufferAttribute(this,Q),E9.applyMatrix4(J),this.setXYZ(Q,E9.x,E9.y,E9.z);return this}applyNormalMatrix(J){for(let Q=0,Z=this.count;Q<Z;Q++)E9.fromBufferAttribute(this,Q),E9.applyNormalMatrix(J),this.setXYZ(Q,E9.x,E9.y,E9.z);return this}transformDirection(J){for(let Q=0,Z=this.count;Q<Z;Q++)E9.fromBufferAttribute(this,Q),E9.transformDirection(J),this.setXYZ(Q,E9.x,E9.y,E9.z);return this}getComponent(J,Q){let Z=this.array[J*this.data.stride+this.offset+Q];if(this.normalized)Z=this._denormalize(Z);return Z}setComponent(J,Q,Z){if(this.normalized)Z=this._normalize(Z);return this.data.array[J*this.data.stride+this.offset+Q]=Z,this}setX(J,Q){if(this.normalized)Q=this._normalize(Q);return this.data.array[J*this.data.stride+this.offset]=Q,this}setY(J,Q){if(this.normalized)Q=this._normalize(Q);return this.data.array[J*this.data.stride+this.offset+1]=Q,this}setZ(J,Q){if(this.normalized)Q=this._normalize(Q);return this.data.array[J*this.data.stride+this.offset+2]=Q,this}setW(J,Q){if(this.normalized)Q=this._normalize(Q);return this.data.array[J*this.data.stride+this.offset+3]=Q,this}getX(J){let Q=this.data.array[J*this.data.stride+this.offset];if(this.normalized)Q=this._denormalize(Q);return Q}getY(J){let Q=this.data.array[J*this.data.stride+this.offset+1];if(this.normalized)Q=this._denormalize(Q);return Q}getZ(J){let Q=this.data.array[J*this.data.stride+this.offset+2];if(this.normalized)Q=this._denormalize(Q);return Q}getW(J){let Q=this.data.array[J*this.data.stride+this.offset+3];if(this.normalized)Q=this._denormalize(Q);return Q}setXY(J,Q,Z){if(J=J*this.data.stride+this.offset,this.normalized)Q=this._normalize(Q),Z=this._normalize(Z);return this.data.array[J+0]=Q,this.data.array[J+1]=Z,this}setXYZ(J,Q,Z,$){if(J=J*this.data.stride+this.offset,this.normalized)Q=this._normalize(Q),Z=this._normalize(Z),$=this._normalize($);return this.data.array[J+0]=Q,this.data.array[J+1]=Z,this.data.array[J+2]=$,this}setXYZW(J,Q,Z,$,W){if(J=J*this.data.stride+this.offset,this.normalized)Q=this._normalize(Q),Z=this._normalize(Z),$=this._normalize($),W=this._normalize(W);return this.data.array[J+0]=Q,this.data.array[J+1]=Z,this.data.array[J+2]=$,this.data.array[J+3]=W,this}clone(J){if(J===void 0){B7("InterleavedBufferAttribute.clone(): Cloning an interleaved buffer attribute will de-interleave buffer data.");let Q=[];for(let Z=0;Z<this.count;Z++){let $=Z*this.data.stride+this.offset;for(let W=0;W<this.itemSize;W++)Q.push(this.data.array[$+W])}return new EJ(new this.array.constructor(Q),this.itemSize,this.normalized)}else{if(J.interleavedBuffers===void 0)J.interleavedBuffers={};if(J.interleavedBuffers[this.data.uuid]===void 0)J.interleavedBuffers[this.data.uuid]=this.data.clone(J);return new r8(J.interleavedBuffers[this.data.uuid],this.itemSize,this.offset,this.normalized)}}toJSON(J){if(J===void 0){B7("InterleavedBufferAttribute.toJSON(): Serializing an interleaved buffer attribute will de-interleave buffer data.");let Q=[];for(let Z=0;Z<this.count;Z++){let $=Z*this.data.stride+this.offset;for(let W=0;W<this.itemSize;W++)Q.push(this.data.array[$+W])}return{itemSize:this.itemSize,type:this.array.constructor.name,array:Q,normalized:this.normalized}}else{if(J.interleavedBuffers===void 0)J.interleavedBuffers={};if(J.interleavedBuffers[this.data.uuid]===void 0)J.interleavedBuffers[this.data.uuid]=this.data.toJSON(J);return{isInterleavedBufferAttribute:!0,itemSize:this.itemSize,data:this.data.uuid,offset:this.offset,normalized:this.normalized}}}_denormalize(J){let Q=this._normalizationScale;return Q!==void 0?Math.max(J/Q,-1):kX(J,this.data.array)}_normalize(J){let Q=this._normalizationScale;return Q!==void 0?Math.round(J*Q):CX(J,this.data.array)}}var KH=new C,PF=new C,AF=new JJ;class A9{constructor(J=new C(1,0,0),Q=0){this.isPlane=!0,this.normal=J,this.constant=Q}set(J,Q){return this.normal.copy(J),this.constant=Q,this}setComponents(J,Q,Z,$){return this.normal.set(J,Q,Z),this.constant=$,this}setFromNormalAndCoplanarPoint(J,Q){return this.normal.copy(J),this.constant=-Q.dot(this.normal),this}setFromCoplanarPoints(J,Q,Z){let $=KH.subVectors(Z,Q).cross(PF.subVectors(J,Q)).normalize();return this.setFromNormalAndCoplanarPoint($,J),this}copy(J){return this.normal.copy(J.normal),this.constant=J.constant,this}normalize(){let J=1/this.normal.length();return this.normal.multiplyScalar(J),this.constant*=J,this}negate(){return this.constant*=-1,this.normal.negate(),this}distanceToPoint(J){return this.normal.dot(J)+this.constant}distanceToSphere(J){return this.distanceToPoint(J.center)-J.radius}projectPoint(J,Q){return Q.copy(J).addScaledVector(this.normal,-this.distanceToPoint(J))}intersectLine(J,Q,Z=!0){let $=J.delta(KH),W=this.normal.dot($);if(W===0){if(this.distanceToPoint(J.start)===0)return Q.copy(J.start);return null}let K=-(J.start.dot(this.normal)+this.constant)/W;if(Z===!0&&(K<0||K>1))return null;return Q.copy(J.start).addScaledVector($,K)}intersectsLine(J){let Q=this.distanceToPoint(J.start),Z=this.distanceToPoint(J.end);return Q<0&&Z>0||Z<0&&Q>0}intersectsBox(J){return J.intersectsPlane(this)}intersectsSphere(J){return J.intersectsPlane(this)}coplanarPoint(J){return J.copy(this.normal).multiplyScalar(-this.constant)}applyMatrix4(J,Q){let Z=Q||AF.getNormalMatrix(J),$=this.coplanarPoint(KH).applyMatrix4(J),W=this.normal.applyMatrix3(Z).normalize();return this.constant=-$.dot(W),this}translate(J){return this.constant-=J.dot(this.normal),this}equals(J){return J.normal.equals(this.normal)&&J.constant===this.constant}clone(){return new this.constructor().copy(this)}toJSON(){return{normal:this.normal.toArray(),constant:this.constant}}fromJSON(J){return this.normal.fromArray(J.normal),this.constant=J.constant,this}}var kF=0;class cJ extends T9{constructor(){super();this.isMaterial=!0,Object.defineProperty(this,"id",{value:kF++}),this.uuid=g9(),this.name="",this.type="Material",this.blending=1,this.side=0,this.vertexColors=!1,this.opacity=1,this.transparent=!1,this.alphaHash=!1,this.blendSrc=204,this.blendDst=205,this.blendEquation=100,this.blendSrcAlpha=null,this.blendDstAlpha=null,this.blendEquationAlpha=null,this.blendColor=new S0(0,0,0),this.blendAlpha=0,this.depthFunc=3,this.depthTest=!0,this.depthWrite=!0,this.stencilWriteMask=255,this.stencilFunc=519,this.stencilRef=0,this.stencilFuncMask=255,this.stencilFail=7680,this.stencilZFail=7680,this.stencilZPass=7680,this.stencilWrite=!1,this.clippingPlanes=null,this.clipIntersection=!1,this.clipShadows=!1,this.shadowSide=null,this.colorWrite=!0,this.precision=null,this.polygonOffset=!1,this.polygonOffsetFactor=0,this.polygonOffsetUnits=0,this.dithering=!1,this.alphaToCoverage=!1,this.premultipliedAlpha=!1,this.forceSinglePass=!1,this.allowOverride=!0,this.visible=!0,this.toneMapped=!0,this.userData={},this.version=0,this._alphaTest=0}get alphaTest(){return this._alphaTest}set alphaTest(J){if(this._alphaTest>0!==J>0)this.version++;this._alphaTest=J}onBeforeRender(){}onBeforeCompile(){}customProgramCacheKey(){return this.onBeforeCompile.toString()}setValues(J){if(J===void 0)return;for(let Q in J){let Z=J[Q];if(Z===void 0){k0(`Material: parameter '${Q}' has value of undefined.`);continue}let $=this[Q];if($===void 0){k0(`Material: '${Q}' is not a property of THREE.${this.type}.`);continue}if($&&$.isColor)$.set(Z);else if($&&$.isVector2&&(Z&&Z.isVector2)||$&&$.isEuler&&(Z&&Z.isEuler)||$&&$.isVector3&&(Z&&Z.isVector3))$.copy(Z);else this[Q]=Z}}toJSON(J){let Q=J===void 0||typeof J==="string";if(Q)J={textures:{},images:{}};let Z={metadata:{version:4.7,type:"Material",generator:"Material.toJSON"}};if(Z.uuid=this.uuid,Z.type=this.type,Z.blending=this.blending,Z.side=this.side,Z.shadowSide=this.shadowSide,Z.vertexColors=this.vertexColors,Z.opacity=this.opacity,Z.transparent=this.transparent,Z.blendSrc=this.blendSrc,Z.blendDst=this.blendDst,Z.blendEquation=this.blendEquation,Z.blendSrcAlpha=this.blendSrcAlpha,Z.blendDstAlpha=this.blendDstAlpha,Z.blendEquationAlpha=this.blendEquationAlpha,Z.blendColor=this.blendColor.getHex(),Z.blendAlpha=this.blendAlpha,Z.depthFunc=this.depthFunc,Z.depthTest=this.depthTest,Z.depthWrite=this.depthWrite,Z.colorWrite=this.colorWrite,Z.clipIntersection=this.clipIntersection,Z.clipShadows=this.clipShadows,Z.stencilWriteMask=this.stencilWriteMask,Z.stencilFunc=this.stencilFunc,Z.stencilRef=this.stencilRef,Z.stencilFuncMask=this.stencilFuncMask,Z.stencilFail=this.stencilFail,Z.stencilZFail=this.stencilZFail,Z.stencilZPass=this.stencilZPass,Z.stencilWrite=this.stencilWrite,Z.polygonOffset=this.polygonOffset,Z.polygonOffsetFactor=this.polygonOffsetFactor,Z.polygonOffsetUnits=this.polygonOffsetUnits,Z.dithering=this.dithering,Z.alphaTest=this.alphaTest,Z.alphaHash=this.alphaHash,Z.alphaToCoverage=this.alphaToCoverage,Z.premultipliedAlpha=this.premultipliedAlpha,Z.forceSinglePass=this.forceSinglePass,Z.allowOverride=this.allowOverride,Z.visible=this.visible,Z.toneMapped=this.toneMapped,Z.name=this.name,this.color&&this.color.isColor)Z.color=this.color.getHex();if(this.roughness!==void 0)Z.roughness=this.roughness;if(this.metalness!==void 0)Z.metalness=this.metalness;if(this.sheen!==void 0)Z.sheen=this.sheen;if(this.sheenColor&&this.sheenColor.isColor)Z.sheenColor=this.sheenColor.getHex();if(this.sheenRoughness!==void 0)Z.sheenRoughness=this.sheenRoughness;if(this.emissive&&this.emissive.isColor)Z.emissive=this.emissive.getHex();if(this.emissiveIntensity!==void 0)Z.emissiveIntensity=this.emissiveIntensity;if(this.specular&&this.specular.isColor)Z.specular=this.specular.getHex();if(this.specularIntensity!==void 0)Z.specularIntensity=this.specularIntensity;if(this.specularColor&&this.specularColor.isColor)Z.specularColor=this.specularColor.getHex();if(this.shininess!==void 0)Z.shininess=this.shininess;if(this.clearcoat!==void 0)Z.clearcoat=this.clearcoat;if(this.clearcoatRoughness!==void 0)Z.clearcoatRoughness=this.clearcoatRoughness;if(this.diffuseRoughness!==void 0)Z.diffuseRoughness=this.diffuseRoughness;if(this.diffuseRoughnessMap&&this.diffuseRoughnessMap.isTexture)Z.diffuseRoughnessMap=this.diffuseRoughnessMap.toJSON(J).uuid;if(this.clearcoatMap&&this.clearcoatMap.isTexture)Z.clearcoatMap=this.clearcoatMap.toJSON(J).uuid;if(this.clearcoatRoughnessMap&&this.clearcoatRoughnessMap.isTexture)Z.clearcoatRoughnessMap=this.clearcoatRoughnessMap.toJSON(J).uuid;if(this.clearcoatNormalMap&&this.clearcoatNormalMap.isTexture)Z.clearcoatNormalMap=this.clearcoatNormalMap.toJSON(J).uuid,Z.clearcoatNormalScale=this.clearcoatNormalScale.toArray();if(this.sheenColorMap&&this.sheenColorMap.isTexture)Z.sheenColorMap=this.sheenColorMap.toJSON(J).uuid;if(this.sheenRoughnessMap&&this.sheenRoughnessMap.isTexture)Z.sheenRoughnessMap=this.sheenRoughnessMap.toJSON(J).uuid;if(this.dispersion!==void 0)Z.dispersion=this.dispersion;if(this.retroreflectivity!==void 0)Z.retroreflectivity=this.retroreflectivity;if(this.iridescence!==void 0)Z.iridescence=this.iridescence;if(this.iridescenceIOR!==void 0)Z.iridescenceIOR=this.iridescenceIOR;if(this.iridescenceThicknessMinimum!==void 0)Z.iridescenceThicknessMinimum=this.iridescenceThicknessMinimum;if(this.iridescenceThicknessMaximum!==void 0)Z.iridescenceThicknessMaximum=this.iridescenceThicknessMaximum;if(this.iridescenceMap&&this.iridescenceMap.isTexture)Z.iridescenceMap=this.iridescenceMap.toJSON(J).uuid;if(this.iridescenceThicknessMap&&this.iridescenceThicknessMap.isTexture)Z.iridescenceThicknessMap=this.iridescenceThicknessMap.toJSON(J).uuid;if(this.anisotropy!==void 0)Z.anisotropy=this.anisotropy;if(this.anisotropyRotation!==void 0)Z.anisotropyRotation=this.anisotropyRotation;if(this.anisotropyMap&&this.anisotropyMap.isTexture)Z.anisotropyMap=this.anisotropyMap.toJSON(J).uuid;if(this.map&&this.map.isTexture)Z.map=this.map.toJSON(J).uuid;if(this.matcap&&this.matcap.isTexture)Z.matcap=this.matcap.toJSON(J).uuid;if(this.alphaMap&&this.alphaMap.isTexture)Z.alphaMap=this.alphaMap.toJSON(J).uuid;if(this.lightMap&&this.lightMap.isTexture)Z.lightMap=this.lightMap.toJSON(J).uuid,Z.lightMapIntensity=this.lightMapIntensity;if(this.aoMap&&this.aoMap.isTexture)Z.aoMap=this.aoMap.toJSON(J).uuid,Z.aoMapIntensity=this.aoMapIntensity;if(this.bumpMap&&this.bumpMap.isTexture)Z.bumpMap=this.bumpMap.toJSON(J).uuid,Z.bumpScale=this.bumpScale;if(this.normalMap&&this.normalMap.isTexture)Z.normalMap=this.normalMap.toJSON(J).uuid,Z.normalMapType=this.normalMapType,Z.normalScale=this.normalScale.toArray();if(this.displacementMap&&this.displacementMap.isTexture)Z.displacementMap=this.displacementMap.toJSON(J).uuid,Z.displacementScale=this.displacementScale,Z.displacementBias=this.displacementBias;if(this.roughnessMap&&this.roughnessMap.isTexture)Z.roughnessMap=this.roughnessMap.toJSON(J).uuid;if(this.metalnessMap&&this.metalnessMap.isTexture)Z.metalnessMap=this.metalnessMap.toJSON(J).uuid;if(this.emissiveMap&&this.emissiveMap.isTexture)Z.emissiveMap=this.emissiveMap.toJSON(J).uuid;if(this.specularMap&&this.specularMap.isTexture)Z.specularMap=this.specularMap.toJSON(J).uuid;if(this.specularIntensityMap&&this.specularIntensityMap.isTexture)Z.specularIntensityMap=this.specularIntensityMap.toJSON(J).uuid;if(this.specularColorMap&&this.specularColorMap.isTexture)Z.specularColorMap=this.specularColorMap.toJSON(J).uuid;if(this.envMap&&this.envMap.isTexture){if(Z.envMap=this.envMap.toJSON(J).uuid,this.combine!==void 0)Z.combine=this.combine}if(this.envMapRotation!==void 0)Z.envMapRotation=this.envMapRotation.toArray();if(this.envMapIntensity!==void 0)Z.envMapIntensity=this.envMapIntensity;if(this.reflectivity!==void 0)Z.reflectivity=this.reflectivity;if(this.refractionRatio!==void 0)Z.refractionRatio=this.refractionRatio;if(this.gradientMap&&this.gradientMap.isTexture)Z.gradientMap=this.gradientMap.toJSON(J).uuid;if(this.transmission!==void 0)Z.transmission=this.transmission;if(this.transmissionMap&&this.transmissionMap.isTexture)Z.transmissionMap=this.transmissionMap.toJSON(J).uuid;if(this.thickness!==void 0)Z.thickness=this.thickness;if(this.thicknessMap&&this.thicknessMap.isTexture)Z.thicknessMap=this.thicknessMap.toJSON(J).uuid;if(this.attenuationDistance!==void 0)Z.attenuationDistance=this.attenuationDistance;if(this.attenuationColor!==void 0)Z.attenuationColor=this.attenuationColor.getHex();if(this.size!==void 0)Z.size=this.size;if(this.sizeAttenuation!==void 0)Z.sizeAttenuation=this.sizeAttenuation;if(Array.isArray(this.clippingPlanes)&&this.clippingPlanes.length>0)Z.clippingPlanes=this.clippingPlanes.map((W)=>W.toJSON());if(this.rotation!==void 0)Z.rotation=this.rotation;if(this.depthPacking!==void 0)Z.depthPacking=this.depthPacking;if(this.linewidth!==void 0)Z.linewidth=this.linewidth;if(this.linecap!==void 0)Z.linecap=this.linecap;if(this.linejoin!==void 0)Z.linejoin=this.linejoin;if(this.dashSize!==void 0)Z.dashSize=this.dashSize;if(this.gapSize!==void 0)Z.gapSize=this.gapSize;if(this.scale!==void 0)Z.scale=this.scale;if(this.wireframe!==void 0)Z.wireframe=this.wireframe;if(this.wireframeLinewidth!==void 0)Z.wireframeLinewidth=this.wireframeLinewidth;if(this.wireframeLinecap!==void 0)Z.wireframeLinecap=this.wireframeLinecap;if(this.wireframeLinejoin!==void 0)Z.wireframeLinejoin=this.wireframeLinejoin;if(this.flatShading!==void 0)Z.flatShading=this.flatShading;if(this.fog!==void 0)Z.fog=this.fog;if(Object.keys(this.userData).length>0)Z.userData=this.userData;function $(W){let K=[];for(let H in W){let X=W[H];delete X.metadata,K.push(X)}return K}if(Q){let W=$(J.textures),K=$(J.images);if(W.length>0)Z.textures=W;if(K.length>0)Z.images=K}return Z}fromJSON(J,Q){if(J.uuid!==void 0)this.uuid=J.uuid;if(J.name!==void 0)this.name=J.name;if(J.color!==void 0&&this.color!==void 0)this.color.setHex(J.color);if(J.roughness!==void 0)this.roughness=J.roughness;if(J.metalness!==void 0)this.metalness=J.metalness;if(J.sheen!==void 0)this.sheen=J.sheen;if(J.sheenColor!==void 0)this.sheenColor=new S0().setHex(J.sheenColor);if(J.sheenRoughness!==void 0)this.sheenRoughness=J.sheenRoughness;if(J.emissive!==void 0&&this.emissive!==void 0)this.emissive.setHex(J.emissive);if(J.specular!==void 0&&this.specular!==void 0)this.specular.setHex(J.specular);if(J.specularIntensity!==void 0)this.specularIntensity=J.specularIntensity;if(J.specularColor!==void 0&&this.specularColor!==void 0)this.specularColor.setHex(J.specularColor);if(J.shininess!==void 0)this.shininess=J.shininess;if(J.clearcoat!==void 0)this.clearcoat=J.clearcoat;if(J.clearcoatRoughness!==void 0)this.clearcoatRoughness=J.clearcoatRoughness;if(J.diffuseRoughness!==void 0)this.diffuseRoughness=J.diffuseRoughness;if(J.dispersion!==void 0)this.dispersion=J.dispersion;if(J.retroreflectivity!==void 0)this.retroreflectivity=J.retroreflectivity;if(J.iridescence!==void 0)this.iridescence=J.iridescence;if(J.iridescenceIOR!==void 0)this.iridescenceIOR=J.iridescenceIOR;if(J.iridescenceThicknessMinimum!==void 0)this.iridescenceThicknessMinimum=J.iridescenceThicknessMinimum;if(J.iridescenceThicknessMaximum!==void 0)this.iridescenceThicknessMaximum=J.iridescenceThicknessMaximum;if(J.iridescenceThicknessRange!==void 0)this.iridescenceThicknessMinimum=J.iridescenceThicknessRange[0],this.iridescenceThicknessMaximum=J.iridescenceThicknessRange[1];if(J.transmission!==void 0)this.transmission=J.transmission;if(J.thickness!==void 0)this.thickness=J.thickness;if(J.attenuationDistance!==void 0)this.attenuationDistance=J.attenuationDistance===null?1/0:J.attenuationDistance;if(J.attenuationColor!==void 0&&this.attenuationColor!==void 0)this.attenuationColor.setHex(J.attenuationColor);if(J.anisotropy!==void 0)this.anisotropy=J.anisotropy;if(J.anisotropyRotation!==void 0)this.anisotropyRotation=J.anisotropyRotation;if(J.fog!==void 0)this.fog=J.fog;if(J.flatShading!==void 0)this.flatShading=J.flatShading;if(J.blending!==void 0)this.blending=J.blending;if(J.combine!==void 0)this.combine=J.combine;if(J.side!==void 0)this.side=J.side;if(J.shadowSide!==void 0)this.shadowSide=J.shadowSide;if(J.opacity!==void 0)this.opacity=J.opacity;if(J.transparent!==void 0)this.transparent=J.transparent;if(J.alphaTest!==void 0)this.alphaTest=J.alphaTest;if(J.alphaHash!==void 0)this.alphaHash=J.alphaHash;if(J.depthFunc!==void 0)this.depthFunc=J.depthFunc;if(J.depthTest!==void 0)this.depthTest=J.depthTest;if(J.depthWrite!==void 0)this.depthWrite=J.depthWrite;if(J.colorWrite!==void 0)this.colorWrite=J.colorWrite;if(J.clippingPlanes!==void 0)this.clippingPlanes=J.clippingPlanes.map((Z)=>new A9().fromJSON(Z));if(J.clipIntersection!==void 0)this.clipIntersection=J.clipIntersection;if(J.clipShadows!==void 0)this.clipShadows=J.clipShadows;if(J.depthPacking!==void 0)this.depthPacking=J.depthPacking;if(J.blendSrc!==void 0)this.blendSrc=J.blendSrc;if(J.blendDst!==void 0)this.blendDst=J.blendDst;if(J.blendEquation!==void 0)this.blendEquation=J.blendEquation;if(J.blendSrcAlpha!==void 0)this.blendSrcAlpha=J.blendSrcAlpha;if(J.blendDstAlpha!==void 0)this.blendDstAlpha=J.blendDstAlpha;if(J.blendEquationAlpha!==void 0)this.blendEquationAlpha=J.blendEquationAlpha;if(J.blendColor!==void 0&&this.blendColor!==void 0)this.blendColor.setHex(J.blendColor);if(J.blendAlpha!==void 0)this.blendAlpha=J.blendAlpha;if(J.stencilWriteMask!==void 0)this.stencilWriteMask=J.stencilWriteMask;if(J.stencilFunc!==void 0)this.stencilFunc=J.stencilFunc;if(J.stencilRef!==void 0)this.stencilRef=J.stencilRef;if(J.stencilFuncMask!==void 0)this.stencilFuncMask=J.stencilFuncMask;if(J.stencilFail!==void 0)this.stencilFail=J.stencilFail;if(J.stencilZFail!==void 0)this.stencilZFail=J.stencilZFail;if(J.stencilZPass!==void 0)this.stencilZPass=J.stencilZPass;if(J.stencilWrite!==void 0)this.stencilWrite=J.stencilWrite;if(J.wireframe!==void 0)this.wireframe=J.wireframe;if(J.wireframeLinewidth!==void 0)this.wireframeLinewidth=J.wireframeLinewidth;if(J.wireframeLinecap!==void 0)this.wireframeLinecap=J.wireframeLinecap;if(J.wireframeLinejoin!==void 0)this.wireframeLinejoin=J.wireframeLinejoin;if(J.rotation!==void 0)this.rotation=J.rotation;if(J.linewidth!==void 0)this.linewidth=J.linewidth;if(J.linecap!==void 0)this.linecap=J.linecap;if(J.linejoin!==void 0)this.linejoin=J.linejoin;if(J.dashSize!==void 0)this.dashSize=J.dashSize;if(J.gapSize!==void 0)this.gapSize=J.gapSize;if(J.scale!==void 0)this.scale=J.scale;if(J.polygonOffset!==void 0)this.polygonOffset=J.polygonOffset;if(J.polygonOffsetFactor!==void 0)this.polygonOffsetFactor=J.polygonOffsetFactor;if(J.polygonOffsetUnits!==void 0)this.polygonOffsetUnits=J.polygonOffsetUnits;if(J.dithering!==void 0)this.dithering=J.dithering;if(J.alphaToCoverage!==void 0)this.alphaToCoverage=J.alphaToCoverage;if(J.premultipliedAlpha!==void 0)this.premultipliedAlpha=J.premultipliedAlpha;if(J.forceSinglePass!==void 0)this.forceSinglePass=J.forceSinglePass;if(J.allowOverride!==void 0)this.allowOverride=J.allowOverride;if(J.visible!==void 0)this.visible=J.visible;if(J.toneMapped!==void 0)this.toneMapped=J.toneMapped;if(J.userData!==void 0)this.userData=J.userData;if(J.vertexColors!==void 0)if(typeof J.vertexColors==="number")this.vertexColors=J.vertexColors>0;else this.vertexColors=J.vertexColors;if(J.size!==void 0)this.size=J.size;if(J.sizeAttenuation!==void 0)this.sizeAttenuation=J.sizeAttenuation;if(J.map!==void 0)this.map=Q[J.map]||null;if(J.matcap!==void 0)this.matcap=Q[J.matcap]||null;if(J.alphaMap!==void 0)this.alphaMap=Q[J.alphaMap]||null;if(J.bumpMap!==void 0)this.bumpMap=Q[J.bumpMap]||null;if(J.bumpScale!==void 0)this.bumpScale=J.bumpScale;if(J.normalMap!==void 0)this.normalMap=Q[J.normalMap]||null;if(J.normalMapType!==void 0)this.normalMapType=J.normalMapType;if(J.normalScale!==void 0){let Z=J.normalScale;if(Array.isArray(Z)===!1)Z=[Z,Z];this.normalScale=new J0().fromArray(Z)}if(J.displacementMap!==void 0)this.displacementMap=Q[J.displacementMap]||null;if(J.displacementScale!==void 0)this.displacementScale=J.displacementScale;if(J.displacementBias!==void 0)this.displacementBias=J.displacementBias;if(J.roughnessMap!==void 0)this.roughnessMap=Q[J.roughnessMap]||null;if(J.metalnessMap!==void 0)this.metalnessMap=Q[J.metalnessMap]||null;if(J.emissiveMap!==void 0)this.emissiveMap=Q[J.emissiveMap]||null;if(J.emissiveIntensity!==void 0)this.emissiveIntensity=J.emissiveIntensity;if(J.specularMap!==void 0)this.specularMap=Q[J.specularMap]||null;if(J.specularIntensityMap!==void 0)this.specularIntensityMap=Q[J.specularIntensityMap]||null;if(J.specularColorMap!==void 0)this.specularColorMap=Q[J.specularColorMap]||null;if(J.envMap!==void 0)this.envMap=Q[J.envMap]||null;if(J.envMapRotation!==void 0)this.envMapRotation.fromArray(J.envMapRotation);if(J.envMapIntensity!==void 0)this.envMapIntensity=J.envMapIntensity;if(J.reflectivity!==void 0)this.reflectivity=J.reflectivity;if(J.refractionRatio!==void 0)this.refractionRatio=J.refractionRatio;if(J.lightMap!==void 0)this.lightMap=Q[J.lightMap]||null;if(J.lightMapIntensity!==void 0)this.lightMapIntensity=J.lightMapIntensity;if(J.aoMap!==void 0)this.aoMap=Q[J.aoMap]||null;if(J.aoMapIntensity!==void 0)this.aoMapIntensity=J.aoMapIntensity;if(J.gradientMap!==void 0)this.gradientMap=Q[J.gradientMap]||null;if(J.clearcoatMap!==void 0)this.clearcoatMap=Q[J.clearcoatMap]||null;if(J.clearcoatRoughnessMap!==void 0)this.clearcoatRoughnessMap=Q[J.clearcoatRoughnessMap]||null;if(J.clearcoatNormalMap!==void 0)this.clearcoatNormalMap=Q[J.clearcoatNormalMap]||null;if(J.clearcoatNormalScale!==void 0)this.clearcoatNormalScale=new J0().fromArray(J.clearcoatNormalScale);if(J.diffuseRoughnessMap!==void 0)this.diffuseRoughnessMap=Q[J.diffuseRoughnessMap]||null;if(J.iridescenceMap!==void 0)this.iridescenceMap=Q[J.iridescenceMap]||null;if(J.iridescenceThicknessMap!==void 0)this.iridescenceThicknessMap=Q[J.iridescenceThicknessMap]||null;if(J.transmissionMap!==void 0)this.transmissionMap=Q[J.transmissionMap]||null;if(J.thicknessMap!==void 0)this.thicknessMap=Q[J.thicknessMap]||null;if(J.anisotropyMap!==void 0)this.anisotropyMap=Q[J.anisotropyMap]||null;if(J.sheenColorMap!==void 0)this.sheenColorMap=Q[J.sheenColorMap]||null;if(J.sheenRoughnessMap!==void 0)this.sheenRoughnessMap=Q[J.sheenRoughnessMap]||null;return this}clone(){return new this.constructor().copy(this)}copy(J){this.name=J.name,this.blending=J.blending,this.side=J.side,this.vertexColors=J.vertexColors,this.opacity=J.opacity,this.transparent=J.transparent,this.blendSrc=J.blendSrc,this.blendDst=J.blendDst,this.blendEquation=J.blendEquation,this.blendSrcAlpha=J.blendSrcAlpha,this.blendDstAlpha=J.blendDstAlpha,this.blendEquationAlpha=J.blendEquationAlpha,this.blendColor.copy(J.blendColor),this.blendAlpha=J.blendAlpha,this.depthFunc=J.depthFunc,this.depthTest=J.depthTest,this.depthWrite=J.depthWrite,this.stencilWriteMask=J.stencilWriteMask,this.stencilFunc=J.stencilFunc,this.stencilRef=J.stencilRef,this.stencilFuncMask=J.stencilFuncMask,this.stencilFail=J.stencilFail,this.stencilZFail=J.stencilZFail,this.stencilZPass=J.stencilZPass,this.stencilWrite=J.stencilWrite;let Q=J.clippingPlanes,Z=null;if(Q!==null){let $=Q.length;Z=Array($);for(let W=0;W!==$;++W)Z[W]=Q[W].clone()}return this.clippingPlanes=Z,this.clipIntersection=J.clipIntersection,this.clipShadows=J.clipShadows,this.shadowSide=J.shadowSide,this.colorWrite=J.colorWrite,this.precision=J.precision,this.polygonOffset=J.polygonOffset,this.polygonOffsetFactor=J.polygonOffsetFactor,this.polygonOffsetUnits=J.polygonOffsetUnits,this.dithering=J.dithering,this.alphaTest=J.alphaTest,this.alphaHash=J.alphaHash,this.alphaToCoverage=J.alphaToCoverage,this.premultipliedAlpha=J.premultipliedAlpha,this.forceSinglePass=J.forceSinglePass,this.allowOverride=J.allowOverride,this.visible=J.visible,this.toneMapped=J.toneMapped,this.userData=JSON.parse(JSON.stringify(J.userData)),this}dispose(){this.dispatchEvent({type:"dispose"})}set needsUpdate(J){if(J===!0)this.version++}}class xQ extends cJ{constructor(J){super();this.isSpriteMaterial=!0,this.type="SpriteMaterial",this.color=new S0(16777215),this.map=null,this.alphaMap=null,this.rotation=0,this.sizeAttenuation=!0,this.transparent=!0,this.fog=!0,this.setValues(J)}copy(J){return super.copy(J),this.color.copy(J.color),this.map=J.map,this.alphaMap=J.alphaMap,this.rotation=J.rotation,this.sizeAttenuation=J.sizeAttenuation,this.fog=J.fog,this}}var X7,HQ=new C,Y7=new C,U7=new C,G7=new J0,XQ=new J0,tG=new u0,uZ=new C,YQ=new C,cZ=new C,TU=new J0,HH=new J0,wU=new J0;class bW extends BJ{constructor(J=new xQ){super();if(this.isSprite=!0,this.type="Sprite",X7===void 0){X7=new i0;let Q=new Float32Array([-0.5,-0.5,0,0,0,0.5,-0.5,0,1,0,0.5,0.5,0,1,1,-0.5,0.5,0,0,1]),Z=new f7(Q,5);X7.setIndex([0,1,2,0,2,3]),X7.setAttribute("position",new r8(Z,3,0,!1)),X7.setAttribute("uv",new r8(Z,2,3,!1))}this.geometry=X7,this.material=J,this.center=new J0(0.5,0.5),this.count=1}intersectsFrustum(J){return J.intersectsSprite(this)}raycast(J,Q){if(J.camera===null)m0('Sprite: "Raycaster.camera" needs to be set in order to raycast against sprites.');if(Y7.setFromMatrixScale(this.matrixWorld),tG.copy(J.camera.matrixWorld),this.modelViewMatrix.multiplyMatrices(J.camera.matrixWorldInverse,this.matrixWorld),U7.setFromMatrixPosition(this.modelViewMatrix),J.camera.isPerspectiveCamera&&this.material.sizeAttenuation===!1)Y7.multiplyScalar(-U7.z);let Z=this.material.rotation,$,W;if(Z!==0)W=Math.cos(Z),$=Math.sin(Z);let K=this.center;nZ(uZ.set(-0.5,-0.5,0),U7,K,Y7,$,W),nZ(YQ.set(0.5,-0.5,0),U7,K,Y7,$,W),nZ(cZ.set(0.5,0.5,0),U7,K,Y7,$,W),TU.set(0,0),HH.set(1,0),wU.set(1,1);let H=J.ray.intersectTriangle(uZ,YQ,cZ,!1,HQ);if(H===null){if(nZ(YQ.set(-0.5,0.5,0),U7,K,Y7,$,W),HH.set(0,1),H=J.ray.intersectTriangle(uZ,cZ,YQ,!1,HQ),H===null)return}let X=J.ray.origin.distanceTo(HQ);if(X<J.near||X>J.far)return;Q.push({distance:X,point:HQ.clone(),uv:f9.getInterpolation(HQ,uZ,YQ,cZ,TU,HH,wU,new J0),face:null,object:this})}copy(J,Q){if(super.copy(J,Q),J.center!==void 0)this.center.copy(J.center);return this.material=J.material,this.count=J.count,this}toJSON(J){let Q=super.toJSON(J);return Q.object.center=this.center.toArray(),Q.object.count=this.count,Q}}function nZ(J,Q,Z,$,W,K){if(G7.subVectors(J,Z).addScalar(0.5).multiply($),W!==void 0)XQ.x=K*G7.x-W*G7.y,XQ.y=W*G7.x+K*G7.y;else XQ.copy(G7);J.copy(Q),J.x+=XQ.x,J.y+=XQ.y,J.applyMatrix4(tG)}var sZ=new C,SU=new C;class hW extends BJ{constructor(){super();this.isLOD=!0,this._currentLevel=0,this._transitionProgress=0,this.type="LOD",Object.defineProperties(this,{levels:{enumerable:!0,value:[]}}),this.autoUpdate=!0,this.transition=!1}copy(J){super.copy(J,!1);let Q=J.levels;for(let Z=0,$=Q.length;Z<$;Z++){let W=Q[Z];this.addLevel(W.object.clone(),W.distance,W.hysteresis)}return this.autoUpdate=J.autoUpdate,this.transition=J.transition,this}addLevel(J,Q=0,Z=0){Q=Math.abs(Q);let $=this.levels,W;for(W=0;W<$.length;W++)if(Q<$[W].distance)break;return $.splice(W,0,{distance:Q,hysteresis:Z,object:J}),this.add(J),this}removeLevel(J){let Q=this.levels;for(let Z=0;Z<Q.length;Z++)if(Q[Z].distance===J){let $=Q.splice(Z,1);return this.remove($[0].object),!0}return!1}getCurrentLevel(){return this._currentLevel}getTransitionProgress(){return this._transitionProgress}getObjectForDistance(J){let Q=this.levels;if(Q.length>0){let Z,$;for(Z=1,$=Q.length;Z<$;Z++){let W=Q[Z].distance;if(Q[Z].object.visible&&this.transition===!1)W-=W*Q[Z].hysteresis;if(J<W)break}return Q[Z-1].object}return null}raycast(J,Q){if(this.levels.length>0){sZ.setFromMatrixPosition(this.matrixWorld);let $=J.ray.origin.distanceTo(sZ);this.getObjectForDistance($).raycast(J,Q)}}update(J){let Q=this.levels;if(Q.length>1){sZ.setFromMatrixPosition(J.matrixWorld),SU.setFromMatrixPosition(this.matrixWorld);let Z=sZ.distanceTo(SU)/J.zoom;Q[0].object.visible=!0;let $,W;for($=1,W=Q.length;$<W;$++){let K=Q[$].distance;if(Q[$].object.visible&&this.transition===!1)K-=K*Q[$].hysteresis;if(Z>=K)Q[$-1].object.visible=!1,Q[$].object.visible=!0;else break}if(this._currentLevel=$-1,this._transitionProgress=0,this.transition===!0&&$<W&&Q[$].hysteresis>0){let K=Q[$].distance,H=K*(1-Math.min(Q[$].hysteresis,1));if(Z>H)Q[$].object.visible=!0,this._transitionProgress=(Z-H)/(K-H),$++}for(;$<W;$++)Q[$].object.visible=!1}}toJSON(J){let Q=super.toJSON(J);Q.object.autoUpdate=this.autoUpdate,Q.object.transition=this.transition,Q.object.levels=[];let Z=this.levels;for(let $=0,W=Z.length;$<W;$++){let K=Z[$];Q.object.levels.push({object:K.object.uuid,distance:K.distance,hysteresis:K.hysteresis})}return Q}}var P8=new C,XH=new C,iZ=new C,oZ=new C;class $6{constructor(J=new C,Q=new C(0,0,-1)){this.origin=J,this.direction=Q}set(J,Q){return this.origin.copy(J),this.direction.copy(Q),this}copy(J){return this.origin.copy(J.origin),this.direction.copy(J.direction),this}at(J,Q){return Q.copy(this.origin).addScaledVector(this.direction,J)}lookAt(J){return this.direction.copy(J).sub(this.origin).normalize(),this}recast(J){return this.origin.copy(this.at(J,P8)),this}closestPointToPoint(J,Q){Q.subVectors(J,this.origin);let Z=Q.dot(this.direction);if(Z<0)return Q.copy(this.origin);return Q.copy(this.origin).addScaledVector(this.direction,Z)}distanceToPoint(J){return Math.sqrt(this.distanceSqToPoint(J))}distanceSqToPoint(J){let Q=P8.subVectors(J,this.origin).dot(this.direction);if(Q<0)return this.origin.distanceToSquared(J);return P8.copy(this.origin).addScaledVector(this.direction,Q),P8.distanceToSquared(J)}distanceSqToSegment(J,Q,Z,$){XH.copy(J).add(Q).multiplyScalar(0.5),iZ.copy(Q).sub(J).normalize(),oZ.copy(this.origin).sub(XH);let W=J.distanceTo(Q)*0.5,K=-this.direction.dot(iZ),H=oZ.dot(this.direction),X=-oZ.dot(iZ),Y=oZ.lengthSq(),U=Math.abs(1-K*K),E,G,N,F;if(U>0)if(E=K*X-H,G=K*H-X,F=W*U,E>=0)if(G>=-F)if(G<=F){let q=1/U;E*=q,G*=q,N=E*(E+K*G+2*H)+G*(K*E+G+2*X)+Y}else G=W,E=Math.max(0,-(K*G+H)),N=-E*E+G*(G+2*X)+Y;else G=-W,E=Math.max(0,-(K*G+H)),N=-E*E+G*(G+2*X)+Y;else if(G<=-F)E=Math.max(0,-(-K*W+H)),G=E>0?-W:Math.min(Math.max(-W,-X),W),N=-E*E+G*(G+2*X)+Y;else if(G<=F)E=0,G=Math.min(Math.max(-W,-X),W),N=G*(G+2*X)+Y;else E=Math.max(0,-(K*W+H)),G=E>0?W:Math.min(Math.max(-W,-X),W),N=-E*E+G*(G+2*X)+Y;else G=K>0?-W:W,E=Math.max(0,-(K*G+H)),N=-E*E+G*(G+2*X)+Y;if(Z)Z.copy(this.origin).addScaledVector(this.direction,E);if($)$.copy(XH).addScaledVector(iZ,G);return N}intersectSphere(J,Q){if(J.radius<0)return null;P8.subVectors(J.center,this.origin);let Z=P8.dot(this.direction),$=P8.dot(P8)-Z*Z,W=J.radius*J.radius;if($>W)return null;let K=Math.sqrt(W-$),H=Z-K,X=Z+K;if(X<0)return null;if(H<0)return this.at(X,Q);return this.at(H,Q)}intersectsSphere(J){if(J.radius<0)return!1;return this.distanceSqToPoint(J.center)<=J.radius*J.radius}distanceToPlane(J){let Q=J.normal.dot(this.direction);if(Q===0){if(J.distanceToPoint(this.origin)===0)return 0;return null}let Z=-(this.origin.dot(J.normal)+J.constant)/Q;return Z>=0?Z:null}intersectPlane(J,Q){let Z=this.distanceToPlane(J);if(Z===null)return null;return this.at(Z,Q)}intersectsPlane(J){let Q=J.distanceToPoint(this.origin);if(Q===0)return!0;if(J.normal.dot(this.direction)*Q<0)return!0;return!1}intersectBox(J,Q){let Z,$,W,K,H,X,Y=1/this.direction.x,U=1/this.direction.y,E=1/this.direction.z,G=this.origin;if(Y>=0)Z=(J.min.x-G.x)*Y,$=(J.max.x-G.x)*Y;else Z=(J.max.x-G.x)*Y,$=(J.min.x-G.x)*Y;if(U>=0)W=(J.min.y-G.y)*U,K=(J.max.y-G.y)*U;else W=(J.max.y-G.y)*U,K=(J.min.y-G.y)*U;if(Z>K||W>$)return null;if(W>Z||isNaN(Z))Z=W;if(K<$||isNaN($))$=K;if(E>=0)H=(J.min.z-G.z)*E,X=(J.max.z-G.z)*E;else H=(J.max.z-G.z)*E,X=(J.min.z-G.z)*E;if(Z>X||H>$)return null;if(H>Z||Z!==Z)Z=H;if(X<$||$!==$)$=X;if($<0)return null;return this.at(Z>=0?Z:$,Q)}intersectsBox(J){return this.intersectBox(J,P8)!==null}intersectTriangle(J,Q,Z,$,W){let K=this.origin,H=this.direction,X=H.x,Y=H.y,U=H.z,E=J.x-K.x,G=J.y-K.y,N=J.z-K.z,F=Q.x-K.x,q=Q.y-K.y,R=Q.z-K.z,O=Z.x-K.x,D=Z.y-K.y,V=Z.z-K.z,L=Math.abs(X),B=Math.abs(Y),_=Math.abs(U),k,M,I,A,j,S,v,f,y,m,s,h;if(L>=B&&L>=_)if(I=X,S=E,y=F,h=O,X>=0)k=Y,M=U,A=G,j=N,v=q,f=R,m=D,s=V;else k=U,M=Y,A=N,j=G,v=R,f=q,m=V,s=D;else if(B>=_)if(I=Y,S=G,y=q,h=D,Y>=0)k=U,M=X,A=N,j=E,v=R,f=F,m=V,s=O;else k=X,M=U,A=E,j=N,v=F,f=R,m=O,s=V;else if(I=U,S=N,y=R,h=V,U>=0)k=X,M=Y,A=E,j=G,v=F,f=q,m=O,s=D;else k=Y,M=X,A=G,j=E,v=q,f=F,m=D,s=O;if(I===0)return null;let e=k/I,c=M/I,i=1/I,G0=A-e*S,U0=j-c*S,o=v-e*y,$0=f-c*y,R0=m-e*h,p0=s-c*h,b0=R0*$0-p0*o,A0=G0*p0-U0*R0,XJ=o*U0-$0*G0;if($){if(b0<0||A0<0||XJ<0)return null}else if((b0<0||A0<0||XJ<0)&&(b0>0||A0>0||XJ>0))return null;let t0=b0+A0+XJ;if(t0===0)return null;let c0=i*(b0*S+A0*y+XJ*h);if(t0>0?c0<0:c0>0)return null;return this.at(c0/t0,W)}applyMatrix4(J){return this.origin.applyMatrix4(J),this.direction.transformDirection(J),this}equals(J){return J.origin.equals(this.origin)&&J.direction.equals(this.direction)}clone(){return new this.constructor().copy(this)}}class S8 extends cJ{constructor(J){super();this.isMeshBasicMaterial=!0,this.type="MeshBasicMaterial",this.color=new S0(16777215),this.map=null,this.lightMap=null,this.lightMapIntensity=1,this.aoMap=null,this.aoMapIntensity=1,this.specularMap=null,this.alphaMap=null,this.envMap=null,this.envMapRotation=new q9,this.combine=0,this.reflectivity=1,this.refractionRatio=0.98,this.wireframe=!1,this.wireframeLinewidth=1,this.wireframeLinecap="round",this.wireframeLinejoin="round",this.fog=!0,this.setValues(J)}copy(J){return super.copy(J),this.color.copy(J.color),this.map=J.map,this.lightMap=J.lightMap,this.lightMapIntensity=J.lightMapIntensity,this.aoMap=J.aoMap,this.aoMapIntensity=J.aoMapIntensity,this.specularMap=J.specularMap,this.alphaMap=J.alphaMap,this.envMap=J.envMap,this.envMapRotation.copy(J.envMapRotation),this.combine=J.combine,this.reflectivity=J.reflectivity,this.refractionRatio=J.refractionRatio,this.wireframe=J.wireframe,this.wireframeLinewidth=J.wireframeLinewidth,this.wireframeLinecap=J.wireframeLinecap,this.wireframeLinejoin=J.wireframeLinejoin,this.fog=J.fog,this}}var jU=new u0,_6=new $6,aZ=new mJ,vU=new C,rZ=new C,tZ=new C,eZ=new C,fU=new C,yU=new C,bU=new C,J$=new J0,Q$=new J0,Z$=new J0,YH=new HJ,$$=new HJ,hU=new C,W$=new C;class FJ extends BJ{constructor(J=new i0,Q=new S8){super();this.isMesh=!0,this.type="Mesh",this.geometry=J,this.material=Q,this.morphTargetDictionary=void 0,this.morphTargetInfluences=void 0,this.count=1,this.updateMorphTargets()}copy(J,Q){if(super.copy(J,Q),J.morphTargetInfluences!==void 0)this.morphTargetInfluences=J.morphTargetInfluences.slice();else this.morphTargetInfluences=void 0;if(J.morphTargetDictionary!==void 0)this.morphTargetDictionary=Object.assign({},J.morphTargetDictionary);else this.morphTargetDictionary=void 0;return this.material=Array.isArray(J.material)?J.material.slice():J.material,this.geometry=J.geometry,this.count=J.count,this}updateMorphTargets(){let Q=this.geometry.morphAttributes,Z=Object.keys(Q);if(Z.length>0){let $=Q[Z[0]];if($!==void 0){this.morphTargetInfluences=[],this.morphTargetDictionary={};for(let W=0,K=$.length;W<K;W++){let H=$[W].name||String(W);this.morphTargetInfluences.push(0),this.morphTargetDictionary[H]=W}}}}getVertexPosition(J,Q){return this.getVertexAttribute("position",J,Q)}getVertexAttribute(J,Q,Z){let $=this.geometry,W=$.attributes[J],K=$.morphAttributes[J],H=$.morphTargetsRelative;Z.fromBufferAttribute(W,Q);let X=this.morphTargetInfluences;if(K&&X){$$.setScalar(0);for(let Y=0,U=K.length;Y<U;Y++){let E=X[Y];if(E===0)continue;if(YH.fromBufferAttribute(K[Y],Q),H)$$.addScaledVector(YH,E);else $$.addScaledVector(YH.sub(Z),E)}Z.add($$)}return Z}intersectsFrustum(J){return J.intersectsObject(this)}raycast(J,Q){let Z=this.geometry,$=this.material,W=this.matrixWorld;if($===void 0)return;if(Z.boundingSphere===null)Z.computeBoundingSphere();if(aZ.copy(Z.boundingSphere),aZ.applyMatrix4(W),_6.copy(J.ray).recast(J.near),aZ.containsPoint(_6.origin)===!1){if(_6.intersectSphere(aZ,vU)===null)return;if(_6.origin.distanceToSquared(vU)>(J.far-J.near)**2)return}if(jU.copy(W).invert(),_6.copy(J.ray).applyMatrix4(jU),Z.boundingBox!==null){if(_6.intersectsBox(Z.boundingBox)===!1)return}this._computeIntersections(J,Q,_6)}_computeIntersections(J,Q,Z){let $,W=this.geometry,K=this.material,H=W.index,X=W.attributes.position,Y=W.attributes.uv,U=W.attributes.uv1,E=W.attributes.normal,G=W.groups,N=W.drawRange;if(H!==null)if(Array.isArray(K))for(let F=0,q=G.length;F<q;F++){let R=G[F],O=K[R.materialIndex],D=Math.max(R.start,N.start),V=Math.min(H.count,Math.min(R.start+R.count,N.start+N.count));for(let L=D,B=V;L<B;L+=3){let _=H.getX(L),k=H.getX(L+1),M=H.getX(L+2);if($=K$(this,O,J,Z,Y,U,E,_,k,M),$)$.faceIndex=Math.floor(L/3),$.face.materialIndex=R.materialIndex,Q.push($)}}else{let F=Math.max(0,N.start),q=Math.min(H.count,N.start+N.count);for(let R=F,O=q;R<O;R+=3){let D=H.getX(R),V=H.getX(R+1),L=H.getX(R+2);if($=K$(this,K,J,Z,Y,U,E,D,V,L),$)$.faceIndex=Math.floor(R/3),Q.push($)}}else if(X!==void 0)if(Array.isArray(K))for(let F=0,q=G.length;F<q;F++){let R=G[F],O=K[R.materialIndex],D=Math.max(R.start,N.start),V=Math.min(X.count,Math.min(R.start+R.count,N.start+N.count));for(let L=D,B=V;L<B;L+=3){let _=L,k=L+1,M=L+2;if($=K$(this,O,J,Z,Y,U,E,_,k,M),$)$.faceIndex=Math.floor(L/3),$.face.materialIndex=R.materialIndex,Q.push($)}}else{let F=Math.max(0,N.start),q=Math.min(X.count,N.start+N.count);for(let R=F,O=q;R<O;R+=3){let D=R,V=R+1,L=R+2;if($=K$(this,K,J,Z,Y,U,E,D,V,L),$)$.faceIndex=Math.floor(R/3),Q.push($)}}}}function CF(J,Q,Z,$,W,K,H,X){let Y;if(Q.side===1)Y=$.intersectTriangle(H,K,W,!0,X);else Y=$.intersectTriangle(W,K,H,Q.side===0,X);if(Y===null)return null;W$.copy(X),W$.applyMatrix4(J.matrixWorld);let U=Z.ray.origin.distanceTo(W$);if(U<Z.near||U>Z.far)return null;return{distance:U,point:W$.clone(),object:J}}function K$(J,Q,Z,$,W,K,H,X,Y,U){J.getVertexAttribute("position",X,rZ),J.getVertexAttribute("position",Y,tZ),J.getVertexAttribute("position",U,eZ);let E=CF(J,Q,Z,$,rZ,tZ,eZ,hU);if(E){let G=new C;if(f9.getBarycoord(hU,rZ,tZ,eZ,G),W)J.getVertexAttribute("uv",X,J$),J.getVertexAttribute("uv",Y,Q$),J.getVertexAttribute("uv",U,Z$),E.uv=new J0().addScaledVector(J$,G.x).addScaledVector(Q$,G.y).addScaledVector(Z$,G.z);if(K)J.getVertexAttribute("uv1",X,J$),J.getVertexAttribute("uv1",Y,Q$),J.getVertexAttribute("uv1",U,Z$),E.uv1=new J0().addScaledVector(J$,G.x).addScaledVector(Q$,G.y).addScaledVector(Z$,G.z);if(H){if(J.getVertexAttribute("normal",X,fU),J.getVertexAttribute("normal",Y,yU),J.getVertexAttribute("normal",U,bU),E.normal=new C().addScaledVector(fU,G.x).addScaledVector(yU,G.y).addScaledVector(bU,G.z),E.normal.dot($.direction)>0)E.normal.multiplyScalar(-1)}let N={a:X,b:Y,c:U,normal:new C,materialIndex:0};f9.getNormal(rZ,tZ,eZ,N.normal),E.face=N,E.barycoord=G}return E}var UQ=new HJ,xU=new HJ,pU=new HJ,gU=new HJ,GQ=new HJ,H$=new C,UH=new mJ,mU=new u0,GH=new $6;class xW extends FJ{constructor(J,Q){super(J,Q);this.isSkinnedMesh=!0,this.type="SkinnedMesh",this.bindMode="attached",this.bindMatrix=new u0,this.bindMatrixInverse=new u0,this.boundingBox=null,this.boundingSphere=null}computeBoundingBox(){let J=this.geometry;if(this.boundingBox===null)this.boundingBox=new oJ;this.boundingBox.makeEmpty();let Q=J.getAttribute("position");for(let Z=0;Z<Q.count;Z++)this.getVertexPosition(Z,H$),this.boundingBox.expandByPoint(H$)}computeBoundingSphere(){let J=this.geometry;if(this.boundingSphere===null)this.boundingSphere=new mJ;this.boundingSphere.makeEmpty();let Q=J.getAttribute("position");for(let Z=0;Z<Q.count;Z++)this.getVertexPosition(Z,H$),this.boundingSphere.expandByPoint(H$)}copy(J,Q){return super.copy(J,Q),this.bindMode=J.bindMode,this.bindMatrix.copy(J.bindMatrix),this.bindMatrixInverse.copy(J.bindMatrixInverse),this.skeleton=J.skeleton,this.boundingBox=J.boundingBox!==null?J.boundingBox.clone():null,this.boundingSphere=J.boundingSphere!==null?J.boundingSphere.clone():null,this}raycast(J,Q){let Z=this.material,$=this.matrixWorld;if(Z===void 0)return;if(this.boundingSphere===null)this.computeBoundingSphere();if(UH.copy(this.boundingSphere),UH.applyMatrix4($),J.ray.intersectsSphere(UH)===!1)return;if(mU.copy($).invert(),GH.copy(J.ray).applyMatrix4(mU),this.boundingBox!==null){if(GH.intersectsBox(this.boundingBox)===!1)return}this._computeIntersections(J,Q,GH)}getVertexAttribute(J,Q,Z){if(super.getVertexAttribute(J,Q,Z),J==="position")this.applyBoneTransform(Q,Z);else if(J==="normal"||J==="tangent")GQ.set(Z.x,Z.y,Z.z,0),this.applyBoneTransform(Q,GQ),Z.x=GQ.x,Z.y=GQ.y,Z.z=GQ.z;return Z}bind(J,Q){if(this.skeleton=J,Q===void 0)this.updateMatrixWorld(!0),this.skeleton.calculateInverses(),Q=this.matrixWorld;this.bindMatrix.copy(Q),this.bindMatrixInverse.copy(Q).invert()}pose(){this.skeleton.pose()}normalizeSkinWeights(){let J=new HJ,Q=this.geometry.attributes.skinWeight;for(let Z=0,$=Q.count;Z<$;Z++){J.fromBufferAttribute(Q,Z);let W=1/J.manhattanLength();if(W!==1/0)J.multiplyScalar(W);else J.set(1,0,0,0);Q.setXYZW(Z,J.x,J.y,J.z,J.w)}}updateMatrixWorld(J){if(super.updateMatrixWorld(J),this.bindMode==="attached")this.bindMatrixInverse.copy(this.matrixWorld).invert();else if(this.bindMode==="detached")this.bindMatrixInverse.copy(this.bindMatrix).invert();else k0("SkinnedMesh: Unrecognized bindMode: "+this.bindMode)}applyBoneTransform(J,Q){let Z=this.skeleton,$=this.geometry;if(xU.fromBufferAttribute($.attributes.skinIndex,J),pU.fromBufferAttribute($.attributes.skinWeight,J),Q.isVector4)UQ.copy(Q),Q.set(0,0,0,0);else UQ.set(Q.x,Q.y,Q.z,1),Q.set(0,0,0);UQ.applyMatrix4(this.bindMatrix);for(let W=0;W<4;W++){let K=pU.getComponent(W);if(K!==0){let H=xU.getComponent(W);gU.copy(UQ).applyMatrix4(Z.boneInverses[H]).applyMatrix4(Z.bones[H].matrixWorld),Q.addScaledVector(gU,K)}}if(Q.isVector4)Q.w=UQ.w;return Q.applyMatrix4(this.bindMatrixInverse)}}class pQ extends BJ{constructor(){super();this.isBone=!0,this.type="Bone"}}class X9 extends wJ{constructor(J=null,Q=1,Z=1,$,W,K,H,X,Y=1003,U=1003,E,G){super(null,K,H,X,Y,U,$,W,E,G);this.isDataTexture=!0,this.image={data:J,width:Q,height:Z},this.generateMipmaps=!1,this.flipY=!1,this.unpackAlignment=1}}var lU=new u0,TF=new u0;class gQ{constructor(J=[],Q=[]){this.uuid=g9(),this.bones=J.slice(0),this.boneInverses=Q,this.boneMatrices=null,this.previousBoneMatrices=null,this.boneTexture=null,this.previousBoneTexture=null,this.init()}init(){let J=this.bones,Q=this.boneInverses;if(this.boneMatrices=new Float32Array(J.length*16),Q.length===0)this.calculateInverses();else if(J.length!==Q.length){k0("Skeleton: Number of inverse bone matrices does not match amount of bones."),this.boneInverses=[];for(let Z=0,$=this.bones.length;Z<$;Z++)this.boneInverses.push(new u0)}}calculateInverses(){this.boneInverses.length=0;for(let J=0,Q=this.bones.length;J<Q;J++){let Z=new u0;if(this.bones[J])Z.copy(this.bones[J].matrixWorld).invert();this.boneInverses.push(Z)}}pose(){for(let J=0,Q=this.bones.length;J<Q;J++){let Z=this.bones[J];if(Z)Z.matrixWorld.copy(this.boneInverses[J]).invert()}for(let J=0,Q=this.bones.length;J<Q;J++){let Z=this.bones[J];if(Z){if(Z.parent&&Z.parent.isBone)Z.matrix.copy(Z.parent.matrixWorld).invert(),Z.matrix.multiply(Z.matrixWorld);else Z.matrix.copy(Z.matrixWorld);Z.matrix.decompose(Z.position,Z.quaternion,Z.scale)}}}update(){let J=this.bones,Q=this.boneInverses,Z=this.boneMatrices,$=this.boneTexture;for(let W=0,K=J.length;W<K;W++){let H=J[W]?J[W].matrixWorld:TF;lU.multiplyMatrices(H,Q[W]),lU.toArray(Z,W*16)}if($!==null)$.needsUpdate=!0}clone(){return new gQ(this.bones,this.boneInverses)}computeBoneTexture(){let J=Math.sqrt(this.bones.length*4);J=Math.ceil(J/4)*4,J=Math.max(J,4);let Q=new Float32Array(J*J*4);Q.set(this.boneMatrices);let Z=new X9(Q,J,J,1023,1015);return Z.needsUpdate=!0,this.boneMatrices=Q,this.boneTexture=Z,this}getBoneByName(J){for(let Q=0,Z=this.bones.length;Q<Z;Q++){let $=this.bones[Q];if($.name===J)return $}return}dispose(){if(this.boneTexture!==null)this.boneTexture.dispose(),this.boneTexture=null;if(this.previousBoneTexture!==null)this.previousBoneTexture.dispose(),this.previousBoneTexture=null}fromJSON(J,Q){this.uuid=J.uuid;for(let Z=0,$=J.bones.length;Z<$;Z++){let W=J.bones[Z],K=Q[W];if(K===void 0)k0("Skeleton: No bone found with UUID:",W),K=new pQ;this.bones.push(K),this.boneInverses.push(new u0().fromArray(J.boneInverses[Z]))}return this.init(),this}toJSON(){let J={metadata:{version:4.7,type:"Skeleton",generator:"Skeleton.toJSON"},bones:[],boneInverses:[]};J.uuid=this.uuid;let Q=this.bones,Z=this.boneInverses;for(let $=0,W=Q.length;$<W;$++){let K=Q[$];J.bones.push(K.uuid);let H=Z[$];J.boneInverses.push(H.toArray())}return J}}class L9 extends EJ{constructor(J,Q,Z,$=1){super(J,Q,Z);this.isInstancedBufferAttribute=!0,this.meshPerAttribute=$}copy(J){return super.copy(J),this.meshPerAttribute=J.meshPerAttribute,this}toJSON(){let J=super.toJSON();return J.meshPerAttribute=this.meshPerAttribute,J.isInstancedBufferAttribute=!0,J}}var N7=new u0,dU=new u0,X$=[],uU=new oJ,wF=new u0,NQ=new FJ,EQ=new mJ;class pW extends FJ{constructor(J,Q,Z){super(J,Q);this.isInstancedMesh=!0,this.instanceMatrix=new L9(new Float32Array(Z*16),16),this.instanceColor=null,this.morphTexture=null,this.previousMorphTexture=null,this.count=Z,this.boundingBox=null,this.boundingSphere=null;for(let $=0;$<Z;$++)this.setMatrixAt($,wF)}computeBoundingBox(){let J=this.geometry,Q=this.count;if(this.boundingBox===null)this.boundingBox=new oJ;if(J.boundingBox===null)J.computeBoundingBox();this.boundingBox.makeEmpty();for(let Z=0;Z<Q;Z++)this.getMatrixAt(Z,N7),uU.copy(J.boundingBox).applyMatrix4(N7),this.boundingBox.union(uU)}computeBoundingSphere(){let J=this.geometry,Q=this.count;if(this.boundingSphere===null)this.boundingSphere=new mJ;if(J.boundingSphere===null)J.computeBoundingSphere();this.boundingSphere.makeEmpty();for(let Z=0;Z<Q;Z++)this.getMatrixAt(Z,N7),EQ.copy(J.boundingSphere).applyMatrix4(N7),this.boundingSphere.union(EQ)}copy(J,Q){return super.copy(J,Q),this.instanceMatrix.copy(J.instanceMatrix),this.morphTexture=J.morphTexture!==null?J.morphTexture.clone():null,this.instanceColor=J.instanceColor!==null?J.instanceColor.clone():null,this.count=J.count,this.boundingBox=J.boundingBox!==null?J.boundingBox.clone():null,this.boundingSphere=J.boundingSphere!==null?J.boundingSphere.clone():null,this}getColorAt(J,Q){if(this.instanceColor===null)return Q.setRGB(1,1,1);else return Q.fromArray(this.instanceColor.array,J*3)}getMatrixAt(J,Q){return Q.fromArray(this.instanceMatrix.array,J*16)}getMorphAt(J,Q){let Z=Q.morphTargetInfluences,$=this.morphTexture.source.data.data,W=Z.length+1,K=J*W+1;for(let H=0;H<Z.length;H++)Z[H]=$[K+H]}raycast(J,Q){let Z=this.matrixWorld,$=this.count;if(NQ.geometry=this.geometry,NQ.material=this.material,NQ.material===void 0)return;if(this.boundingSphere===null)this.computeBoundingSphere();if(EQ.copy(this.boundingSphere),EQ.applyMatrix4(Z),J.ray.intersectsSphere(EQ)===!1)return;for(let W=0;W<$;W++){this.getMatrixAt(W,N7),dU.multiplyMatrices(Z,N7),NQ.matrixWorld=dU,NQ.raycast(J,X$);for(let K=0,H=X$.length;K<H;K++){let X=X$[K];X.instanceId=W,X.object=this,Q.push(X)}X$.length=0}}setColorAt(J,Q){if(this.instanceColor===null)this.instanceColor=new L9(new Float32Array(this.instanceMatrix.count*3).fill(1),3);return Q.toArray(this.instanceColor.array,J*3),this}setMatrixAt(J,Q){return Q.toArray(this.instanceMatrix.array,J*16),this}setMorphAt(J,Q){let Z=Q.morphTargetInfluences,$=Z.length+1;if(this.morphTexture===null)this.morphTexture=new X9(new Float32Array($*this.count),$,this.count,1028,1015);let W=this.morphTexture.source.data.data,K=0;for(let Y=0;Y<Z.length;Y++)K+=Z[Y];let H=this.geometry.morphTargetsRelative?1:1-K,X=$*J;return W[X]=H,W.set(Z,X+1),this}updateMorphTargets(){}dispose(){if(super.dispose(),this.instanceMatrix.dispose(),this.instanceColor!==null)this.instanceColor.dispose();if(this.morphTexture!==null)this.morphTexture.dispose(),this.morphTexture=null;if(this.previousMorphTexture!==null)this.previousMorphTexture.dispose(),this.previousMorphTexture=null}}var P6=new mJ,SF=new J0(0.5,0.5),Y$=new C;class T8{constructor(J=new A9,Q=new A9,Z=new A9,$=new A9,W=new A9,K=new A9){this.planes=[J,Q,Z,$,W,K]}set(J,Q,Z,$,W,K){let H=this.planes;return H[0].copy(J),H[1].copy(Q),H[2].copy(Z),H[3].copy($),H[4].copy(W),H[5].copy(K),this}copy(J){let Q=this.planes;for(let Z=0;Z<6;Z++)Q[Z].copy(J.planes[Z]);return this}setFromProjectionMatrix(J,Q=2000,Z=!1){let $=this.planes,W=J.elements,K=W[0],H=W[1],X=W[2],Y=W[3],U=W[4],E=W[5],G=W[6],N=W[7],F=W[8],q=W[9],R=W[10],O=W[11],D=W[12],V=W[13],L=W[14],B=W[15];if($[0].setComponents(Y-K,N-U,O-F,B-D).normalize(),$[1].setComponents(Y+K,N+U,O+F,B+D).normalize(),$[2].setComponents(Y+H,N+E,O+q,B+V).normalize(),$[3].setComponents(Y-H,N-E,O-q,B-V).normalize(),Z)$[4].setComponents(X,G,R,L).normalize(),$[5].setComponents(Y-X,N-G,O-R,B-L).normalize();else if($[4].setComponents(Y-X,N-G,O-R,B-L).normalize(),Q===2000)$[5].setComponents(Y+X,N+G,O+R,B+L).normalize();else if(Q===2001)$[5].setComponents(X,G,R,L).normalize();else throw Error("THREE.Frustum.setFromProjectionMatrix(): Invalid coordinate system: "+Q);return this}intersectsObject(J){if(J.boundingSphere!==void 0){if(J.boundingSphere===null)J.computeBoundingSphere();P6.copy(J.boundingSphere).applyMatrix4(J.matrixWorld)}else{let Q=J.geometry;if(Q.boundingSphere===null)Q.computeBoundingSphere();P6.copy(Q.boundingSphere).applyMatrix4(J.matrixWorld)}return this.intersectsSphere(P6)}intersectsSprite(J){P6.center.set(0,0,0);let Q=SF.distanceTo(J.center);return P6.radius=0.7071067811865476+Q,P6.applyMatrix4(J.matrixWorld),this.intersectsSphere(P6)}intersectsSphere(J){let Q=this.planes,Z=J.center,$=-J.radius;for(let W=0;W<6;W++)if(Q[W].distanceToPoint(Z)<$)return!1;return!0}intersectsBox(J){let Q=this.planes;for(let Z=0;Z<6;Z++){let $=Q[Z];if(Y$.x=$.normal.x>0?J.max.x:J.min.x,Y$.y=$.normal.y>0?J.max.y:J.min.y,Y$.z=$.normal.z>0?J.max.z:J.min.z,$.distanceToPoint(Y$)<0)return!1}return!0}containsPoint(J){let Q=this.planes;for(let Z=0;Z<6;Z++)if(Q[Z].distanceToPoint(J)<0)return!1;return!0}clone(){return new this.constructor().copy(this)}}var cU=new u0;class y7{constructor(){this.coordinateSystem=2000,this._frustums=[],this._count=0}setFromArrayCamera(J){let Q=J.cameras,Z=this._frustums;for(let $=0;$<Q.length;$++){let W=Q[$];if(cU.multiplyMatrices(W.projectionMatrix,W.matrixWorldInverse),Z[$]===void 0)Z[$]=new T8;Z[$].setFromProjectionMatrix(cU,W.coordinateSystem,W.reversedDepth)}return this._count=Q.length,this}getFrustum(J){return this._frustums[J]}intersectsObject(J){let Q=this._frustums;for(let Z=0;Z<this._count;Z++)if(Q[Z].intersectsObject(J))return!0;return!1}intersectsSprite(J){let Q=this._frustums;for(let Z=0;Z<this._count;Z++)if(Q[Z].intersectsSprite(J))return!0;return!1}intersectsSphere(J){let Q=this._frustums;for(let Z=0;Z<this._count;Z++)if(Q[Z].intersectsSphere(J))return!0;return!1}intersectsBox(J){let Q=this._frustums;for(let Z=0;Z<this._count;Z++)if(Q[Z].intersectsBox(J))return!0;return!1}containsPoint(J){let Q=this._frustums;for(let Z=0;Z<this._count;Z++)if(Q[Z].containsPoint(J))return!0;return!1}copy(J){this.coordinateSystem=J.coordinateSystem;let Q=this._frustums,Z=J._frustums;for(let $=0;$<J._count;$++){if(Q[$]===void 0)Q[$]=new T8;Q[$].copy(Z[$])}return this._count=J._count,this}clone(){return new y7().copy(this)}}function jF(J,Q){return J-Q}function vF(J,Q){return J.z-Q.z}function fF(J,Q){return Q.z-J.z}class eG{constructor(){this.index=0,this.pool=[],this.list=[]}push(J,Q,Z,$){let W=this.pool,K=this.list;if(this.index>=W.length)W.push({start:-1,count:-1,z:-1,index:-1});let H=W[this.index];K.push(H),this.index++,H.start=J,H.count=Q,H.z=Z,H.index=$}reset(){this.list.length=0,this.index=0}}var V9=new u0,yF=new S0(1,1,1),bF=new T8,hF=new y7,U$=new oJ,G8=new mJ,NH=new C,nU=new C,sU=new C,xF=new C,EH=new eG,H9=new FJ,G$=[];function pF(J,Q,Z=0){let $=Q.itemSize;if(J.isInterleavedBufferAttribute||J.array.constructor!==Q.array.constructor){let W=J.count;for(let K=0;K<W;K++)for(let H=0;H<$;H++)Q.setComponent(K+Z,H,J.getComponent(K,H))}else Q.array.set(J.array,Z*$);Q.needsUpdate=!0}function N8(J,Q){if(J.constructor!==Q.constructor){let Z=Math.min(J.length,Q.length);for(let $=0;$<Z;$++)Q[$]=J[$]}else{let Z=Math.min(J.length,Q.length);Q.set(new J.constructor(J.buffer,0,Z))}}class gW extends FJ{constructor(J,Q,Z=Q*2,$){super(new i0,$);this.isBatchedMesh=!0,this.perObjectFrustumCulled=!0,this.sortObjects=!0,this.boundingBox=null,this.boundingSphere=null,this.customSort=null,this._instanceInfo=[],this._geometryInfo=[],this._availableInstanceIds=[],this._availableGeometryIds=[],this._nextIndexStart=0,this._nextVertexStart=0,this._geometryCount=0,this._visibilityChanged=!0,this._geometryInitialized=!1,this._maxInstanceCount=J,this._maxVertexCount=Q,this._maxIndexCount=Z,this._multiDrawCounts=new Int32Array(J),this._multiDrawStarts=new Int32Array(J),this._multiDrawCount=0,this._multiDrawBytesPerElement=1,this._mergedDrawCounts=new Int32Array(J),this._mergedDrawStarts=new Int32Array(J),this._mergedDrawInstanceCounts=new Int32Array(J),this._mergedDrawCount=0,this._matricesTexture=null,this._colorsTexture=null,this._indirectTexture=this._createIndirectTexture(),this._indirectTextures=[],this._previousMatricesTexture=null,this._initMatricesTexture()}get maxInstanceCount(){return this._maxInstanceCount}get instanceCount(){return this._instanceInfo.length-this._availableInstanceIds.length}get unusedVertexCount(){return this._maxVertexCount-this._nextVertexStart}get unusedIndexCount(){return this._maxIndexCount-this._nextIndexStart}_getIndirectTexture(J){if(J===0)return this._indirectTexture;let Q=this._indirectTextures,Z=Q[J-1];if(Z===void 0)Z=this._createIndirectTexture(),Q[J-1]=Z;return Z}_createIndirectTexture(){let J=Math.sqrt(this._maxInstanceCount);J=Math.ceil(J);let Q=new Uint32Array(J*J);return new X9(Q,J,J,1029,1014)}_initMatricesTexture(){let J=Math.sqrt(this._maxInstanceCount*4);J=Math.ceil(J/4)*4,J=Math.max(J,4);let Q=new Float32Array(J*J*4),Z=new X9(Q,J,J,1023,1015);this._matricesTexture=Z}_initColorsTexture(){let J=Math.sqrt(this._maxInstanceCount);J=Math.ceil(J);let Q=new Float32Array(J*J*4).fill(1),Z=new X9(Q,J,J,1023,1015);Z.colorSpace=NJ.workingColorSpace,this._colorsTexture=Z}_initializeGeometry(J){let Q=this.geometry,Z=this._maxVertexCount,$=this._maxIndexCount;if(this._geometryInitialized===!1){for(let W in J.attributes){let K=J.getAttribute(W),{array:H,itemSize:X,normalized:Y}=K,U=new H.constructor(Z*X),E=new EJ(U,X,Y);Q.setAttribute(W,E)}if(J.getIndex()!==null){let W=Z>65535?new Uint32Array($):new Uint16Array($);Q.setIndex(new EJ(W,1))}this._geometryInitialized=!0}}_validateGeometry(J){let Q=this.geometry;if(Boolean(J.getIndex())!==Boolean(Q.getIndex()))throw Error('THREE.BatchedMesh: All geometries must consistently have "index".');for(let Z in Q.attributes){if(!J.hasAttribute(Z))throw Error(`THREE.BatchedMesh: Added geometry missing "${Z}". All geometries must have consistent attributes.`);let $=J.getAttribute(Z),W=Q.getAttribute(Z);if($.itemSize!==W.itemSize||$.normalized!==W.normalized)throw Error(`THREE.BatchedMesh: Added geometry attribute "${Z}" has an inconsistent itemSize or normalized value.`)}}validateInstanceId(J){let Q=this._instanceInfo;if(J<0||J>=Q.length||Q[J].active===!1)throw Error(`THREE.BatchedMesh: Invalid instanceId ${J}. Instance is either out of range or has been deleted.`)}validateGeometryId(J){let Q=this._geometryInfo;if(J<0||J>=Q.length||Q[J].active===!1)throw Error(`THREE.BatchedMesh: Invalid geometryId ${J}. Geometry is either out of range or has been deleted.`)}setCustomSort(J){return this.customSort=J,this}computeBoundingBox(){if(this.boundingBox===null)this.boundingBox=new oJ;let J=this.boundingBox,Q=this._instanceInfo;J.makeEmpty();for(let Z=0,$=Q.length;Z<$;Z++){if(Q[Z].active===!1)continue;let W=Q[Z].geometryIndex;this.getMatrixAt(Z,V9),this.getBoundingBoxAt(W,U$).applyMatrix4(V9),J.union(U$)}}computeBoundingSphere(){if(this.boundingSphere===null)this.boundingSphere=new mJ;let J=this.boundingSphere,Q=this._instanceInfo;J.makeEmpty();for(let Z=0,$=Q.length;Z<$;Z++){if(Q[Z].active===!1)continue;let W=Q[Z].geometryIndex;this.getMatrixAt(Z,V9),this.getBoundingSphereAt(W,G8).applyMatrix4(V9),J.union(G8)}}addInstance(J){if(this._instanceInfo.length>=this.maxInstanceCount&&this._availableInstanceIds.length===0)throw Error("THREE.BatchedMesh: Maximum item count reached.");let Z={visible:!0,active:!0,geometryIndex:J},$=null;if(this._availableInstanceIds.length>0)$=qU(this._availableInstanceIds),this._instanceInfo[$]=Z;else $=this._instanceInfo.length,this._instanceInfo.push(Z);let W=this._matricesTexture;V9.identity().toArray(W.image.data,$*16),W.needsUpdate=!0;let K=this._colorsTexture;if(K)yF.toArray(K.image.data,$*4),K.needsUpdate=!0;return this._visibilityChanged=!0,$}addGeometry(J,Q=-1,Z=-1){this._initializeGeometry(J),this._validateGeometry(J);let $={vertexStart:-1,vertexCount:-1,reservedVertexCount:-1,indexStart:-1,indexCount:-1,reservedIndexCount:-1,start:-1,count:-1,boundingBox:null,boundingSphere:null,active:!0},W=this._geometryInfo;$.vertexStart=this._nextVertexStart,$.reservedVertexCount=Q===-1?J.getAttribute("position").count:Q;let K=J.getIndex();if(K!==null)$.indexStart=this._nextIndexStart,$.reservedIndexCount=Z===-1?K.count:Z;if($.indexStart!==-1&&$.indexStart+$.reservedIndexCount>this._maxIndexCount||$.vertexStart+$.reservedVertexCount>this._maxVertexCount)throw Error("THREE.BatchedMesh: Reserved space request exceeds the maximum buffer size.");let X;if(this._availableGeometryIds.length>0)X=qU(this._availableGeometryIds),W[X]=$;else X=this._geometryCount,this._geometryCount++,W.push($);return this.setGeometryAt(X,J),this._nextIndexStart=$.indexStart+$.reservedIndexCount,this._nextVertexStart=$.vertexStart+$.reservedVertexCount,X}setGeometryAt(J,Q){if(J>=this._geometryCount)throw Error("THREE.BatchedMesh: Maximum geometry count reached.");this._validateGeometry(Q);let Z=this.geometry,$=Z.getIndex()!==null,W=Z.getIndex(),K=Q.getIndex(),H=this._geometryInfo[J];if($&&K.count>H.reservedIndexCount||Q.attributes.position.count>H.reservedVertexCount)throw Error("THREE.BatchedMesh: Reserved space not large enough for provided geometry.");let{vertexStart:X,reservedVertexCount:Y}=H;H.vertexCount=Q.getAttribute("position").count;for(let U in Z.attributes){let E=Q.getAttribute(U),G=Z.getAttribute(U);pF(E,G,X);let N=E.itemSize;for(let F=E.count,q=Y;F<q;F++){let R=X+F;for(let O=0;O<N;O++)G.setComponent(R,O,0)}G.needsUpdate=!0,G.addUpdateRange(X*N,Y*N)}if($){let{indexStart:U,reservedIndexCount:E}=H;H.indexCount=Q.getIndex().count;for(let G=0;G<K.count;G++)W.setX(U+G,X+K.getX(G));for(let G=K.count,N=E;G<N;G++)W.setX(U+G,X);W.needsUpdate=!0,W.addUpdateRange(U,H.reservedIndexCount)}if(H.start=$?H.indexStart:H.vertexStart,H.count=$?H.indexCount:H.vertexCount,H.boundingBox=null,Q.boundingBox!==null)H.boundingBox=Q.boundingBox.clone();if(H.boundingSphere=null,Q.boundingSphere!==null)H.boundingSphere=Q.boundingSphere.clone();return this._visibilityChanged=!0,J}deleteGeometry(J){let Q=this._geometryInfo;if(J>=Q.length||Q[J].active===!1)return this;let Z=this._instanceInfo;for(let $=0,W=Z.length;$<W;$++)if(Z[$].active&&Z[$].geometryIndex===J)this.deleteInstance($);return Q[J].active=!1,FU(this._availableGeometryIds,J),this._visibilityChanged=!0,this}deleteInstance(J){return this.validateInstanceId(J),this._instanceInfo[J].active=!1,FU(this._availableInstanceIds,J),this._visibilityChanged=!0,this}optimize(){let J=0,Q=0,Z=this._geometryInfo,$=Z.map((K,H)=>H).sort((K,H)=>{return Z[K].vertexStart-Z[H].vertexStart}),W=this.geometry;for(let K=0,H=Z.length;K<H;K++){let X=$[K],Y=Z[X];if(Y.active===!1)continue;if(W.index!==null){if(Y.indexStart!==Q){let{indexStart:U,vertexStart:E,reservedIndexCount:G}=Y,N=W.index,F=N.array,q=J-E;for(let R=U;R<U+G;R++)F[R]=F[R]+q;N.array.copyWithin(Q,U,U+G),N.addUpdateRange(Q,G),N.needsUpdate=!0,Y.indexStart=Q}Q+=Y.reservedIndexCount}if(Y.vertexStart!==J){let{vertexStart:U,reservedVertexCount:E}=Y,G=W.attributes;for(let N in G){let F=G[N],{array:q,itemSize:R}=F;q.copyWithin(J*R,U*R,(U+E)*R),F.addUpdateRange(J*R,E*R),F.needsUpdate=!0}Y.vertexStart=J}J+=Y.reservedVertexCount,Y.start=W.index?Y.indexStart:Y.vertexStart}return this._nextIndexStart=Q,this._nextVertexStart=J,this._visibilityChanged=!0,this}getBoundingBoxAt(J,Q){if(J>=this._geometryCount)return null;let Z=this.geometry,$=this._geometryInfo[J];if($.boundingBox===null){let W=new oJ,K=Z.index,H=Z.attributes.position;for(let X=$.start,Y=$.start+$.count;X<Y;X++){let U=X;if(K)U=K.getX(U);W.expandByPoint(NH.fromBufferAttribute(H,U))}$.boundingBox=W}return Q.copy($.boundingBox),Q}getBoundingSphereAt(J,Q){if(J>=this._geometryCount)return null;let Z=this.geometry,$=this._geometryInfo[J];if($.boundingSphere===null){let W=new mJ;this.getBoundingBoxAt(J,U$),U$.getCenter(W.center);let K=Z.index,H=Z.attributes.position,X=0;for(let Y=$.start,U=$.start+$.count;Y<U;Y++){let E=Y;if(K)E=K.getX(E);NH.fromBufferAttribute(H,E),X=Math.max(X,W.center.distanceToSquared(NH))}W.radius=Math.sqrt(X),$.boundingSphere=W}return Q.copy($.boundingSphere),Q}setMatrixAt(J,Q){this.validateInstanceId(J);let Z=this._matricesTexture,$=this._matricesTexture.image.data;return Q.toArray($,J*16),Z.needsUpdate=!0,this}getMatrixAt(J,Q){return this.validateInstanceId(J),Q.fromArray(this._matricesTexture.image.data,J*16)}setColorAt(J,Q){if(this.validateInstanceId(J),this._colorsTexture===null)this._initColorsTexture();return Q.toArray(this._colorsTexture.image.data,J*4),this._colorsTexture.needsUpdate=!0,this}getColorAt(J,Q){if(this.validateInstanceId(J),this._colorsTexture===null)if(Q.isVector4)return Q.set(1,1,1,1);else return Q.setRGB(1,1,1);else return Q.fromArray(this._colorsTexture.image.data,J*4)}setVisibleAt(J,Q){if(this.validateInstanceId(J),this._instanceInfo[J].visible===Q)return this;return this._instanceInfo[J].visible=Q,this._visibilityChanged=!0,this}getVisibleAt(J){return this.validateInstanceId(J),this._instanceInfo[J].visible}setGeometryIdAt(J,Q){return this.validateInstanceId(J),this.validateGeometryId(Q),this._instanceInfo[J].geometryIndex=Q,this._visibilityChanged=!0,this}getGeometryIdAt(J){return this.validateInstanceId(J),this._instanceInfo[J].geometryIndex}getGeometryRangeAt(J,Q={}){this.validateGeometryId(J);let Z=this._geometryInfo[J];return Q.vertexStart=Z.vertexStart,Q.vertexCount=Z.vertexCount,Q.reservedVertexCount=Z.reservedVertexCount,Q.indexStart=Z.indexStart,Q.indexCount=Z.indexCount,Q.reservedIndexCount=Z.reservedIndexCount,Q.start=Z.start,Q.count=Z.count,Q}setInstanceCount(J){let Q=this._availableInstanceIds,Z=this._instanceInfo;Q.sort(jF);while(Q[Q.length-1]===Z.length-1)Z.pop(),Q.pop();if(J<Z.length)throw Error(`THREE.BatchedMesh: Instance ids outside the range ${J} are being used. Cannot shrink instance count.`);let $=new Int32Array(J),W=new Int32Array(J);N8(this._multiDrawCounts,$),N8(this._multiDrawStarts,W),this._multiDrawCounts=$,this._multiDrawStarts=W;let K=new Int32Array(J),H=new Int32Array(J),X=new Int32Array(J);N8(this._mergedDrawCounts,K),N8(this._mergedDrawStarts,H),N8(this._mergedDrawInstanceCounts,X),this._mergedDrawCounts=K,this._mergedDrawStarts=H,this._mergedDrawInstanceCounts=X,this._maxInstanceCount=J;let Y=this._indirectTexture,U=this._matricesTexture,E=this._colorsTexture;if(Y.dispose(),this._indirectTexture=this._createIndirectTexture(),N8(Y.image.data,this._indirectTexture.image.data),this._disposeIndirectTextures(),U.dispose(),this._initMatricesTexture(),N8(U.image.data,this._matricesTexture.image.data),E)E.dispose(),this._initColorsTexture(),N8(E.image.data,this._colorsTexture.image.data);if(this._previousMatricesTexture!==null)this._previousMatricesTexture.dispose(),this._previousMatricesTexture=null}setGeometrySize(J,Q){let Z=[...this._geometryInfo].filter((H)=>H.active);if(Math.max(...Z.map((H)=>H.vertexStart+H.reservedVertexCount))>J)throw Error(`THREE.BatchedMesh: Geometry vertex values are being used outside the range ${J}. Cannot shrink further.`);if(this.geometry.index){if(Math.max(...Z.map((X)=>X.indexStart+X.reservedIndexCount))>Q)throw Error(`THREE.BatchedMesh: Geometry index values are being used outside the range ${Q}. Cannot shrink further.`)}let W=this.geometry;if(W.dispose(),this._maxVertexCount=J,this._maxIndexCount=Q,this._geometryInitialized)this._geometryInitialized=!1,this.geometry=new i0,this._initializeGeometry(W);let K=this.geometry;if(W.index)N8(W.index.array,K.index.array);for(let H in W.attributes)N8(W.attributes[H].array,K.attributes[H].array);this._visibilityChanged=!0}raycast(J,Q){let Z=this._instanceInfo,$=this._geometryInfo,W=this.matrixWorld,K=this.geometry;if(this.boundingSphere===null)this.computeBoundingSphere();if(G8.copy(this.boundingSphere),G8.applyMatrix4(W),J.ray.intersectsSphere(G8)===!1)return;if(H9.material=this.material,H9.geometry.index=K.index,H9.geometry.attributes=K.attributes,H9.geometry.boundingBox===null)H9.geometry.boundingBox=new oJ;if(H9.geometry.boundingSphere===null)H9.geometry.boundingSphere=new mJ;for(let H=0,X=Z.length;H<X;H++){if(!Z[H].visible||!Z[H].active)continue;let Y=Z[H].geometryIndex,U=$[Y];H9.geometry.setDrawRange(U.start,U.count),this.getMatrixAt(H,H9.matrixWorld).premultiply(W),this.getBoundingBoxAt(Y,H9.geometry.boundingBox),this.getBoundingSphereAt(Y,H9.geometry.boundingSphere),H9.raycast(J,G$);for(let E=0,G=G$.length;E<G;E++){let N=G$[E];N.object=this,N.batchId=H,Q.push(N)}G$.length=0}H9.material=null,H9.geometry.index=null,H9.geometry.attributes={},H9.geometry.setDrawRange(0,1/0)}copy(J,Q){if(super.copy(J,Q),this.geometry=J.geometry.clone(),this.perObjectFrustumCulled=J.perObjectFrustumCulled,this.sortObjects=J.sortObjects,this.boundingBox=J.boundingBox!==null?J.boundingBox.clone():null,this.boundingSphere=J.boundingSphere!==null?J.boundingSphere.clone():null,this.customSort=J.customSort,this._geometryInfo=J._geometryInfo.map((Z)=>({...Z,boundingBox:Z.boundingBox!==null?Z.boundingBox.clone():null,boundingSphere:Z.boundingSphere!==null?Z.boundingSphere.clone():null})),this._instanceInfo=J._instanceInfo.map((Z)=>({...Z})),this._availableInstanceIds=J._availableInstanceIds.slice(),this._availableGeometryIds=J._availableGeometryIds.slice(),this._nextIndexStart=J._nextIndexStart,this._nextVertexStart=J._nextVertexStart,this._geometryCount=J._geometryCount,this._visibilityChanged=!0,this._maxInstanceCount=J._maxInstanceCount,this._maxVertexCount=J._maxVertexCount,this._maxIndexCount=J._maxIndexCount,this._geometryInitialized=J._geometryInitialized,this._multiDrawCounts=J._multiDrawCounts.slice(),this._multiDrawStarts=J._multiDrawStarts.slice(),this._multiDrawBytesPerElement=J._multiDrawBytesPerElement,this._mergedDrawCounts=J._mergedDrawCounts.slice(),this._mergedDrawStarts=J._mergedDrawStarts.slice(),this._mergedDrawInstanceCounts=J._mergedDrawInstanceCounts.slice(),this._multiDrawCount=J._multiDrawCount,this._mergedDrawCount=J._mergedDrawCount,this._indirectTexture=J._indirectTexture.clone(),this._indirectTexture.image.data=this._indirectTexture.image.data.slice(),this._matricesTexture=J._matricesTexture.clone(),this._matricesTexture.image.data=this._matricesTexture.image.data.slice(),J._colorsTexture!==null)this._colorsTexture=J._colorsTexture.clone(),this._colorsTexture.image.data=this._colorsTexture.image.data.slice();else this._colorsTexture=null;return this}dispose(){if(super.dispose(),this.geometry.dispose(),this._matricesTexture.dispose(),this._matricesTexture=null,this._indirectTexture.dispose(),this._indirectTexture=null,this._colorsTexture!==null)this._colorsTexture.dispose(),this._colorsTexture=null;if(this._previousMatricesTexture!==null)this._previousMatricesTexture.dispose(),this._previousMatricesTexture=null;this._disposeIndirectTextures()}_disposeIndirectTextures(){for(let J of this._indirectTextures)if(J!==void 0)J.dispose();this._indirectTextures=[]}_updateDrawParameters(J,Q,Z,$="multiDraw",W=this._indirectTexture){if(!this._visibilityChanged&&!this.perObjectFrustumCulled&&!this.sortObjects)return;let K=Q.getIndex(),H=K===null?1:K.array.BYTES_PER_ELEMENT,X=1;if(Z.wireframe)X=2,H=Q.attributes.position.count>65535?4:2;let Y=this._instanceInfo,U=this._multiDrawStarts,E=this._multiDrawCounts,G=this._mergedDrawStarts,N=this._mergedDrawCounts,F=this._mergedDrawInstanceCounts,q=this._geometryInfo,R=this.perObjectFrustumCulled,O=W.image.data,D=J.isArrayCamera?hF:bF;if(R)if(J.isArrayCamera)D.setFromArrayCamera(J);else V9.multiplyMatrices(J.projectionMatrix,J.matrixWorldInverse).multiply(this.matrixWorld),D.setFromProjectionMatrix(V9,J.coordinateSystem,J.reversedDepth);let V=0,L=0;if(this.sortObjects){V9.copy(this.matrixWorld).invert(),nU.setFromMatrixPosition(J.matrixWorld).applyMatrix4(V9),sU.set(0,0,-1).transformDirection(J.matrixWorld).transformDirection(V9);for(let k=0,M=Y.length;k<M;k++)if(Y[k].visible&&Y[k].active){let I=Y[k].geometryIndex;this.getMatrixAt(k,V9),this.getBoundingSphereAt(I,G8).applyMatrix4(V9);let A=!1;if(R)A=!D.intersectsSphere(G8);if(!A){let j=q[I],S=xF.subVectors(G8.center,nU).dot(sU);EH.push(j.start,j.count,S,k)}}let B=EH.list,_=this.customSort;if(_===null)B.sort(Z.transparent?fF:vF);else _.call(this,B,J);for(let k=0,M=B.length;k<M;k++){let I=B[k],A=I.start*H*X,j=I.count*X;if($==="merged")if(L>0&&G[L-1]===A&&N[L-1]===j)F[L-1]++;else G[L]=A,N[L]=j,F[L]=1,L++;else U[V]=A,E[V]=j;O[V]=I.index,V++}EH.reset()}else for(let B=0,_=Y.length;B<_;B++)if(Y[B].visible&&Y[B].active){let k=Y[B].geometryIndex,M=!1;if(R)this.getMatrixAt(B,V9),this.getBoundingSphereAt(k,G8).applyMatrix4(V9),M=!D.intersectsSphere(G8);if(!M){let I=q[k],A=I.start*H*X,j=I.count*X;if($==="merged")if(L>0&&G[L-1]===A&&N[L-1]===j)F[L-1]++;else G[L]=A,N[L]=j,F[L]=1,L++;else U[V]=A,E[V]=j;O[V]=B,V++}}W.needsUpdate=!0,this._multiDrawCount=V,this._mergedDrawCount=L,this._multiDrawBytesPerElement=H,this._visibilityChanged=!1}onBeforeRender(J,Q,Z,$,W){if(J.isWebGPURenderer===!0){if(this._visibilityChanged||this.perObjectFrustumCulled||this.sortObjects)this._indirectTexture.needsUpdate=!0}else this._updateDrawParameters(Z,$,W)}onBeforeShadow(J,Q,Z,$,W,K){if(J.isWebGPURenderer!==!0)this._updateDrawParameters($,W,K)}}class Q9 extends cJ{constructor(J){super();this.isLineBasicMaterial=!0,this.type="LineBasicMaterial",this.color=new S0(16777215),this.map=null,this.linewidth=1,this.linecap="round",this.linejoin="round",this.fog=!0,this.setValues(J)}copy(J){return super.copy(J),this.color.copy(J.color),this.map=J.map,this.linewidth=J.linewidth,this.linecap=J.linecap,this.linejoin=J.linejoin,this.fog=J.fog,this}}var w$=new C,S$=new C,iU=new u0,FQ=new $6,N$=new mJ,FH=new C,oU=new C;class F8 extends BJ{constructor(J=new i0,Q=new Q9){super();this.isLine=!0,this.type="Line",this.geometry=J,this.material=Q,this.morphTargetDictionary=void 0,this.morphTargetInfluences=void 0,this.updateMorphTargets()}copy(J,Q){if(super.copy(J,Q),J.morphTargetInfluences!==void 0)this.morphTargetInfluences=J.morphTargetInfluences.slice();else this.morphTargetInfluences=void 0;if(J.morphTargetDictionary!==void 0)this.morphTargetDictionary=Object.assign({},J.morphTargetDictionary);else this.morphTargetDictionary=void 0;return this.material=Array.isArray(J.material)?J.material.slice():J.material,this.geometry=J.geometry,this}computeLineDistances(){let J=this.geometry;if(J.index===null){let Q=J.attributes.position,Z=[0];for(let $=1,W=Q.count;$<W;$++)w$.fromBufferAttribute(Q,$-1),S$.fromBufferAttribute(Q,$),Z[$]=Z[$-1],Z[$]+=w$.distanceTo(S$);J.setAttribute("lineDistance",new q0(Z,1))}else k0("Line.computeLineDistances(): Computation only possible with non-indexed BufferGeometry.");return this}intersectsFrustum(J){return J.intersectsObject(this)}raycast(J,Q){let Z=this.geometry,$=this.matrixWorld,W=J.params.Line.threshold,K=Z.drawRange;if(Z.boundingSphere===null)Z.computeBoundingSphere();if(N$.copy(Z.boundingSphere),N$.applyMatrix4($),N$.radius+=W,J.ray.intersectsSphere(N$)===!1)return;iU.copy($).invert(),FQ.copy(J.ray).applyMatrix4(iU);let H=W/$.getMaxScaleOnAxis(),X=H*H,Y=this.isLineSegments?2:1,U=Z.index,G=Z.attributes.position;if(U!==null){let N=Math.max(0,K.start),F=Math.min(U.count,K.start+K.count);for(let q=N,R=F-1;q<R;q+=Y){let O=U.getX(q),D=U.getX(q+1),V=E$(this,J,FQ,X,O,D,q);if(V)Q.push(V)}if(this.isLineLoop){let q=U.getX(F-1),R=U.getX(N),O=E$(this,J,FQ,X,q,R,F-1);if(O)Q.push(O)}}else{let N=Math.max(0,K.start),F=Math.min(G.count,K.start+K.count);for(let q=N,R=F-1;q<R;q+=Y){let O=E$(this,J,FQ,X,q,q+1,q);if(O)Q.push(O)}if(this.isLineLoop){let q=E$(this,J,FQ,X,F-1,N,F-1);if(q)Q.push(q)}}}updateMorphTargets(){let Q=this.geometry.morphAttributes,Z=Object.keys(Q);if(Z.length>0){let $=Q[Z[0]];if($!==void 0){this.morphTargetInfluences=[],this.morphTargetDictionary={};for(let W=0,K=$.length;W<K;W++){let H=$[W].name||String(W);this.morphTargetInfluences.push(0),this.morphTargetDictionary[H]=W}}}}}function E$(J,Q,Z,$,W,K,H){let X=J.geometry.attributes.position;if(w$.fromBufferAttribute(X,W),S$.fromBufferAttribute(X,K),Z.distanceSqToSegment(w$,S$,FH,oU)>$)return;FH.applyMatrix4(J.matrixWorld);let U=Q.ray.origin.distanceTo(FH);if(U<Q.near||U>Q.far)return;return{distance:U,point:oU.clone().applyMatrix4(J.matrixWorld),index:H,face:null,faceIndex:null,barycoord:null,object:J}}var aU=new C,rU=new C;class m9 extends F8{constructor(J,Q){super(J,Q);this.isLineSegments=!0,this.type="LineSegments"}computeLineDistances(){let J=this.geometry;if(J.index===null){let Q=J.attributes.position,Z=[];for(let $=0,W=Q.count;$<W;$+=2)aU.fromBufferAttribute(Q,$),rU.fromBufferAttribute(Q,$+1),Z[$]=$===0?0:Z[$-1],Z[$+1]=Z[$]+aU.distanceTo(rU);J.setAttribute("lineDistance",new q0(Z,1))}else k0("LineSegments.computeLineDistances(): Computation only possible with non-indexed BufferGeometry.");return this}}class mW extends F8{constructor(J,Q){super(J,Q);this.isLineLoop=!0,this.type="LineLoop"}}class mQ extends cJ{constructor(J){super();this.isPointsMaterial=!0,this.type="PointsMaterial",this.color=new S0(16777215),this.map=null,this.alphaMap=null,this.size=1,this.sizeAttenuation=!0,this.fog=!0,this.setValues(J)}copy(J){return super.copy(J),this.color.copy(J.color),this.map=J.map,this.alphaMap=J.alphaMap,this.size=J.size,this.sizeAttenuation=J.sizeAttenuation,this.fog=J.fog,this}}var tU=new u0,PH=new $6,F$=new mJ,q$=new C;class lW extends BJ{constructor(J=new i0,Q=new mQ){super();this.isPoints=!0,this.type="Points",this.geometry=J,this.material=Q,this.morphTargetDictionary=void 0,this.morphTargetInfluences=void 0,this.updateMorphTargets()}copy(J,Q){if(super.copy(J,Q),J.morphTargetInfluences!==void 0)this.morphTargetInfluences=J.morphTargetInfluences.slice();else this.morphTargetInfluences=void 0;if(J.morphTargetDictionary!==void 0)this.morphTargetDictionary=Object.assign({},J.morphTargetDictionary);else this.morphTargetDictionary=void 0;return this.material=Array.isArray(J.material)?J.material.slice():J.material,this.geometry=J.geometry,this}intersectsFrustum(J){return J.intersectsObject(this)}raycast(J,Q){let Z=this.geometry,$=this.matrixWorld,W=J.params.Points.threshold,K=Z.drawRange;if(Z.boundingSphere===null)Z.computeBoundingSphere();if(F$.copy(Z.boundingSphere),F$.applyMatrix4($),F$.radius+=W,J.ray.intersectsSphere(F$)===!1)return;tU.copy($).invert(),PH.copy(J.ray).applyMatrix4(tU);let H=W/$.getMaxScaleOnAxis(),X=H*H,Y=Z.index,E=Z.attributes.position;if(Y!==null){let G=Math.max(0,K.start),N=Math.min(Y.count,K.start+K.count);for(let F=G,q=N;F<q;F++){let R=Y.getX(F);q$.fromBufferAttribute(E,R),eU(q$,R,X,$,J,Q,this)}}else{let G=Math.max(0,K.start),N=Math.min(E.count,K.start+K.count);for(let F=G,q=N;F<q;F++)q$.fromBufferAttribute(E,F),eU(q$,F,X,$,J,Q,this)}}updateMorphTargets(){let Q=this.geometry.morphAttributes,Z=Object.keys(Q);if(Z.length>0){let $=Q[Z[0]];if($!==void 0){this.morphTargetInfluences=[],this.morphTargetDictionary={};for(let W=0,K=$.length;W<K;W++){let H=$[W].name||String(W);this.morphTargetInfluences.push(0),this.morphTargetDictionary[H]=W}}}}}function eU(J,Q,Z,$,W,K,H){let X=PH.distanceSqToPoint(J);if(X<Z){let Y=new C;PH.closestPointToPoint(J,Y),Y.applyMatrix4($);let U=W.ray.origin.distanceTo(Y);if(U<W.near||U>W.far)return;K.push({distance:U,distanceToRay:Math.sqrt(X),point:Y,index:Q,face:null,faceIndex:null,barycoord:null,object:H})}}class dW extends wJ{constructor(J,Q,Z,$,W=1006,K=1006,H,X,Y){super(J,Q,Z,$,W,K,H,X,Y);this.isVideoTexture=!0,this.generateMipmaps=!1,this._requestVideoFrameCallbackId=0;let U=this;function E(){U.needsUpdate=!0,U._requestVideoFrameCallbackId=J.requestVideoFrameCallback(E)}if("requestVideoFrameCallback"in J)this._requestVideoFrameCallbackId=J.requestVideoFrameCallback(E)}clone(){return new this.constructor(this.image).copy(this)}update(){let J=this.image;if("requestVideoFrameCallback"in J===!1&&J.readyState>=J.HAVE_CURRENT_DATA)this.needsUpdate=!0}dispose(){if(this._requestVideoFrameCallbackId!==0)this.source.data.cancelVideoFrameCallback(this._requestVideoFrameCallbackId),this._requestVideoFrameCallbackId=0;super.dispose()}}class xX extends dW{constructor(J,Q,Z,$,W,K,H,X){super({},J,Q,Z,$,W,K,H,X);this.isVideoFrameTexture=!0}update(){}clone(){return new this.constructor().copy(this)}setFrame(J){this.image=J,this.needsUpdate=!0}}class pX extends wJ{constructor(J,Q){super({width:J,height:Q});this.isFramebufferTexture=!0,this.magFilter=1003,this.minFilter=1003,this.generateMipmaps=!1,this.needsUpdate=!0}copy(J){return super.copy(J),this.source=new y9(Object.assign({},J.image)),this}}class b7 extends wJ{constructor(J=[],Q,Z,$,W,K,H,X,Y,U,E,G){super(null,K,H,X,Y,U,$,W,E,G);this.isCompressedTexture=!0,this.image={width:Q,height:Z},this.mipmaps=J,this.flipY=!1,this.generateMipmaps=!1}}class gX extends b7{constructor(J,Q,Z,$,W,K){super(J,Q,Z,W,K);this.isCompressedArrayTexture=!0,this.image.depth=$,this.wrapR=1001,this.layerUpdates=new Set}copy(J){return super.copy(J),this.wrapR=J.wrapR,this}addLayerUpdate(J){this.layerUpdates.add(J)}clearLayerUpdates(){this.layerUpdates.clear()}}class mX extends b7{constructor(J,Q,Z){super(void 0,J[0].width,J[0].height,Q,Z,301);this.isCompressedCubeTexture=!0,this.isCubeTexture=!0,this.image=J}}class d6 extends wJ{constructor(J=[],Q=301,Z,$,W,K,H,X,Y,U){super(J,Q,Z,$,W,K,H,X,Y,U);this.isCubeTexture=!0,this.flipY=!1}get images(){return this.image}set images(J){this.image=J}}class u6 extends wJ{constructor(J,Q,Z,$,W,K,H,X,Y){super(J,Q,Z,$,W,K,H,X,Y);this.isCanvasTexture=!0,this.needsUpdate=!0}}class lX extends wJ{constructor(J,Q,Z,$,W,K,H,X,Y){super(J,Q,Z,$,W,K,H,X,Y);this.isHTMLTexture=!0,this.generateMipmaps=!1,this.needsUpdate=!0;let U=J?J.parentNode:null;if(U!==null&&"requestPaint"in U)U.onpaint=()=>{this.needsUpdate=!0},U.requestPaint()}dispose(){let J=this.image?this.image.parentNode:null;if(J!==null&&"onpaint"in J)J.onpaint=null;super.dispose()}}class Q8 extends wJ{constructor(J,Q,Z=1014,$,W,K,H=1003,X=1003,Y,U=1026,E=1){if(U!==1026&&U!==1027)throw Error("THREE.DepthTexture: format must be either THREE.DepthFormat or THREE.DepthStencilFormat");let G={width:J,height:Q,depth:E};super(G,$,W,K,H,X,U,Z,Y);this.isDepthTexture=!0,this.flipY=!1,this.generateMipmaps=!1,this.compareFunction=null}copy(J){return super.copy(J),this.source=new y9(Object.assign({},J.image)),this.compareFunction=J.compareFunction,this}toJSON(J){let Q=super.toJSON(J);return Q.compareFunction=this.compareFunction,Q}}class lQ extends Q8{constructor(J,Q=1014,Z=301,$,W,K=1003,H=1003,X,Y=1026){let U={width:J,height:J,depth:1},E=[U,U,U,U,U,U];super(J,J,Q,Z,$,W,K,H,X,Y);this.image=E,this.isCubeDepthTexture=!0,this.isCubeTexture=!0}get images(){return this.image}set images(J){this.image=J}}class dQ extends wJ{constructor(J=null){super();this.sourceTexture=J,this.isExternalTexture=!0}copy(J){return super.copy(J),this.sourceTexture=J.sourceTexture,this}}class D8 extends i0{constructor(J=1,Q=1,Z=1,$=1,W=1,K=1){super();this.type="BoxGeometry",this.parameters={width:J,height:Q,depth:Z,widthSegments:$,heightSegments:W,depthSegments:K};let H=this;$=Math.floor($),W=Math.floor(W),K=Math.floor(K);let X=[],Y=[],U=[],E=[],G=0,N=0;F("z","y","x",-1,-1,Z,Q,J,K,W,0),F("z","y","x",1,-1,Z,Q,-J,K,W,1),F("x","z","y",1,1,J,Z,Q,$,K,2),F("x","z","y",1,-1,J,Z,-Q,$,K,3),F("x","y","z",1,-1,J,Q,Z,$,W,4),F("x","y","z",-1,-1,J,Q,-Z,$,W,5),this.setIndex(X),this.setAttribute("position",new q0(Y,3)),this.setAttribute("normal",new q0(U,3)),this.setAttribute("uv",new q0(E,2));function F(q,R,O,D,V,L,B,_,k,M,I){let A=L/k,j=B/M,S=L/2,v=B/2,f=_/2,y=k+1,m=M+1,s=0,h=0,e=new C;for(let c=0;c<m;c++){let i=c*j-v;for(let G0=0;G0<y;G0++){let U0=G0*A-S;e[q]=U0*D,e[R]=i*V,e[O]=f,Y.push(e.x,e.y,e.z),e[q]=0,e[R]=0,e[O]=_>0?1:-1,U.push(e.x,e.y,e.z),E.push(G0/k),E.push(1-c/M),s+=1}}for(let c=0;c<M;c++)for(let i=0;i<k;i++){let G0=G+i+y*c,U0=G+i+y*(c+1),o=G+(i+1)+y*(c+1),$0=G+(i+1)+y*c;X.push(G0,U0,$0),X.push(U0,o,$0),h+=6}H.addGroup(N,h,I),N+=h,G+=s}}copy(J){return super.copy(J),this.parameters=Object.assign({},J.parameters),this}static fromJSON(J){return new D8(J.width,J.height,J.depth,J.widthSegments,J.heightSegments,J.depthSegments)}}class uQ extends i0{constructor(J=1,Q=1,Z=4,$=8,W=1){super();this.type="CapsuleGeometry",this.parameters={radius:J,height:Q,capSegments:Z,radialSegments:$,heightSegments:W},Q=Math.max(0,Q),Z=Math.max(1,Math.floor(Z)),$=Math.max(3,Math.floor($)),W=Math.max(1,Math.floor(W));let K=[],H=[],X=[],Y=[],U=Q/2,E=Math.PI/2*J,G=Q,N=2*E+G,F=Z*2+W,q=$+1,R=new C,O=new C;for(let D=0;D<=F;D++){let V=0,L=0,B=0,_=0;if(D<=Z){let I=D/Z,A=I*Math.PI/2;L=-U-J*Math.cos(A),B=J*Math.sin(A),_=-J*Math.cos(A),V=I*E}else if(D<=Z+W){let I=(D-Z)/W;L=-U+I*Q,B=J,_=0,V=E+I*G}else{let I=(D-Z-W)/Z,A=I*Math.PI/2;L=U+J*Math.sin(A),B=J*Math.cos(A),_=J*Math.sin(A),V=E+G+I*E}let k=Math.max(0,Math.min(1,V/N)),M=0;if(D===0)M=-0.5/$;else if(D===F)M=0.5/$;for(let I=0;I<=$;I++){let A=I/$,j=A*Math.PI*2,S=Math.sin(j),v=Math.cos(j);O.x=-B*v,O.y=L,O.z=B*S,H.push(O.x,O.y,O.z),R.set(-B*v,_,B*S),R.normalize(),X.push(R.x,R.y,R.z),Y.push(A+M,k)}if(D>0){let I=(D-1)*q;for(let A=0;A<$;A++){let j=I+A,S=I+A+1,v=D*q+A,f=D*q+A+1;K.push(j,S,v),K.push(S,f,v)}}}this.setIndex(K),this.setAttribute("position",new q0(H,3)),this.setAttribute("normal",new q0(X,3)),this.setAttribute("uv",new q0(Y,2))}copy(J){return super.copy(J),this.parameters=Object.assign({},J.parameters),this}static fromJSON(J){return new uQ(J.radius,J.height,J.capSegments,J.radialSegments,J.heightSegments)}}class cQ extends i0{constructor(J=1,Q=32,Z=0,$=Math.PI*2){super();this.type="CircleGeometry",this.parameters={radius:J,segments:Q,thetaStart:Z,thetaLength:$},Q=Math.max(3,Q);let W=[],K=[],H=[],X=[],Y=new C,U=new J0;K.push(0,0,0),H.push(0,0,1),X.push(0.5,0.5);for(let E=0,G=3;E<=Q;E++,G+=3){let N=Z+E/Q*$;Y.x=J*Math.cos(N),Y.y=J*Math.sin(N),K.push(Y.x,Y.y,Y.z),H.push(0,0,1),U.x=(K[G]/J+1)/2,U.y=(K[G+1]/J+1)/2,X.push(U.x,U.y)}for(let E=1;E<=Q;E++)W.push(E,E+1,0);this.setIndex(W),this.setAttribute("position",new q0(K,3)),this.setAttribute("normal",new q0(H,3)),this.setAttribute("uv",new q0(X,2))}copy(J){return super.copy(J),this.parameters=Object.assign({},J.parameters),this}static fromJSON(J){return new cQ(J.radius,J.segments,J.thetaStart,J.thetaLength)}}class h7 extends i0{constructor(J=1,Q=1,Z=1,$=32,W=1,K=!1,H=0,X=Math.PI*2){super();this.type="CylinderGeometry",this.parameters={radiusTop:J,radiusBottom:Q,height:Z,radialSegments:$,heightSegments:W,openEnded:K,thetaStart:H,thetaLength:X};let Y=this;$=Math.floor($),W=Math.floor(W);let U=[],E=[],G=[],N=[],F=0,q=[],R=Z/2,O=0;if(D(),K===!1){if(J>0)V(!0);if(Q>0)V(!1)}this.setIndex(U),this.setAttribute("position",new q0(E,3)),this.setAttribute("normal",new q0(G,3)),this.setAttribute("uv",new q0(N,2));function D(){let L=new C,B=new C,_=0,k=(Q-J)/Z;for(let M=0;M<=W;M++){let I=[],A=M/W,j=A*(Q-J)+J;for(let S=0;S<=$;S++){let v=S/$,f=v*X+H,y=Math.sin(f),m=Math.cos(f);B.x=j*y,B.y=-A*Z+R,B.z=j*m,E.push(B.x,B.y,B.z),L.set(y,k,m).normalize(),G.push(L.x,L.y,L.z),N.push(v,1-A),I.push(F++)}q.push(I)}for(let M=0;M<$;M++)for(let I=0;I<W;I++){let A=q[I][M],j=q[I+1][M],S=q[I+1][M+1],v=q[I][M+1];if(J>0||I!==0)U.push(A,j,v),_+=3;if(Q>0||I!==W-1)U.push(j,S,v),_+=3}Y.addGroup(O,_,0),O+=_}function V(L){let B=F,_=new J0,k=new C,M=0,I=L===!0?J:Q,A=L===!0?1:-1;for(let S=1;S<=$;S++)E.push(0,R*A,0),G.push(0,A,0),N.push(0.5,0.5),F++;let j=F;for(let S=0;S<=$;S++){let f=S/$*X+H,y=Math.cos(f),m=Math.sin(f);k.x=I*m,k.y=R*A,k.z=I*y,E.push(k.x,k.y,k.z),G.push(0,A,0),_.x=y*0.5+0.5,_.y=m*0.5*A+0.5,N.push(_.x,_.y),F++}for(let S=0;S<$;S++){let v=B+S,f=j+S;if(L===!0)U.push(f,f+1,v);else U.push(f+1,f,v);M+=3}Y.addGroup(O,M,L===!0?1:2),O+=M}}copy(J){return super.copy(J),this.parameters=Object.assign({},J.parameters),this}static fromJSON(J){return new h7(J.radiusTop,J.radiusBottom,J.height,J.radialSegments,J.heightSegments,J.openEnded,J.thetaStart,J.thetaLength)}}class x7 extends h7{constructor(J=1,Q=1,Z=32,$=1,W=!1,K=0,H=Math.PI*2){super(0,J,Q,Z,$,W,K,H);this.type="ConeGeometry",this.parameters={radius:J,height:Q,radialSegments:Z,heightSegments:$,openEnded:W,thetaStart:K,thetaLength:H}}static fromJSON(J){return new x7(J.radius,J.height,J.radialSegments,J.heightSegments,J.openEnded,J.thetaStart,J.thetaLength)}}class j8 extends i0{constructor(J=[],Q=[],Z=1,$=0){super();this.type="PolyhedronGeometry",this.parameters={vertices:J,indices:Q,radius:Z,detail:$};let W=[],K=[];if(H($),Y(Z),U(),this.setAttribute("position",new q0(W,3)),this.setAttribute("normal",new q0(W.slice(),3)),this.setAttribute("uv",new q0(K,2)),$===0)this.computeVertexNormals();else this.normalizeNormals();function H(D){let V=new C,L=new C,B=new C;for(let _=0;_<Q.length;_+=3)N(Q[_+0],V),N(Q[_+1],L),N(Q[_+2],B),X(V,L,B,D)}function X(D,V,L,B){let _=B+1,k=[];for(let M=0;M<=_;M++){k[M]=[];let I=D.clone().lerp(L,M/_),A=V.clone().lerp(L,M/_),j=_-M;for(let S=0;S<=j;S++)if(S===0&&M===_)k[M][S]=I;else k[M][S]=I.clone().lerp(A,S/j)}for(let M=0;M<_;M++)for(let I=0;I<2*(_-M)-1;I++){let A=Math.floor(I/2);if(I%2===0)G(k[M][A+1]),G(k[M+1][A]),G(k[M][A]);else G(k[M][A+1]),G(k[M+1][A+1]),G(k[M+1][A])}}function Y(D){let V=new C;for(let L=0;L<W.length;L+=3)V.x=W[L+0],V.y=W[L+1],V.z=W[L+2],V.normalize().multiplyScalar(D),W[L+0]=V.x,W[L+1]=V.y,W[L+2]=V.z}function U(){let D=new C;for(let V=0;V<W.length;V+=3){D.x=W[V+0],D.y=W[V+1],D.z=W[V+2];let L=R(D)/2/Math.PI+0.5,B=O(D)/Math.PI+0.5;K.push(L,1-B)}F(),E()}function E(){for(let D=0;D<K.length;D+=6){let V=K[D+0],L=K[D+2],B=K[D+4],_=Math.max(V,L,B),k=Math.min(V,L,B);if(_>0.9&&k<0.1){if(V<0.2)K[D+0]+=1;if(L<0.2)K[D+2]+=1;if(B<0.2)K[D+4]+=1}}}function G(D){W.push(D.x,D.y,D.z)}function N(D,V){let L=D*3;V.x=J[L+0],V.y=J[L+1],V.z=J[L+2]}function F(){let D=new C,V=new C,L=new C,B=new C,_=new J0,k=new J0,M=new J0;for(let I=0,A=0;I<W.length;I+=9,A+=6){D.set(W[I+0],W[I+1],W[I+2]),V.set(W[I+3],W[I+4],W[I+5]),L.set(W[I+6],W[I+7],W[I+8]),_.set(K[A+0],K[A+1]),k.set(K[A+2],K[A+3]),M.set(K[A+4],K[A+5]),B.copy(D).add(V).add(L).divideScalar(3);let j=R(B);q(_,A+0,D,j),q(k,A+2,V,j),q(M,A+4,L,j)}}function q(D,V,L,B){if(B<0&&D.x===1)K[V]=D.x-1;if(L.x===0&&L.z===0)K[V]=B/2/Math.PI+0.5}function R(D){return Math.atan2(D.z,-D.x)}function O(D){return Math.atan2(-D.y,Math.sqrt(D.x*D.x+D.z*D.z))}}copy(J){return super.copy(J),this.parameters=Object.assign({},J.parameters),this}static fromJSON(J){return new j8(J.vertices,J.indices,J.radius,J.detail)}}class nQ extends j8{constructor(J=1,Q=0){let Z=(1+Math.sqrt(5))/2,$=1/Z,W=[-1,-1,-1,-1,-1,1,-1,1,-1,-1,1,1,1,-1,-1,1,-1,1,1,1,-1,1,1,1,0,-$,-Z,0,-$,Z,0,$,-Z,0,$,Z,-$,-Z,0,-$,Z,0,$,-Z,0,$,Z,0,-Z,0,-$,Z,0,-$,-Z,0,$,Z,0,$],K=[3,11,7,3,7,15,3,15,13,7,19,17,7,17,6,7,6,15,17,4,8,17,8,10,17,10,6,8,0,16,8,16,2,8,2,10,0,12,1,0,1,18,0,18,16,6,10,2,6,2,13,6,13,15,2,16,18,2,18,3,2,3,13,18,1,9,18,9,11,18,11,3,4,14,12,4,12,0,4,0,8,11,9,5,11,5,19,11,19,7,19,5,14,19,14,4,19,4,17,1,12,14,1,14,5,1,5,9];super(W,K,J,Q);this.type="DodecahedronGeometry",this.parameters={radius:J,detail:Q}}static fromJSON(J){return new nQ(J.radius,J.detail)}}var D$=new C,O$=new C,qH=new C,M$=new f9;class uW extends i0{constructor(J=null,Q=1){super();if(this.type="EdgesGeometry",this.parameters={geometry:J,thresholdAngle:Q},J!==null){let $=Math.pow(10,4),W=Math.cos(j6*Q),K=J.getIndex(),H=J.getAttribute("position"),X=K?K.count:H.count,Y=[0,0,0],U=["a","b","c"],E=[,,,],G=new Map,N=[];for(let F=0;F<X;F+=3){if(K)Y[0]=K.getX(F),Y[1]=K.getX(F+1),Y[2]=K.getX(F+2);else Y[0]=F,Y[1]=F+1,Y[2]=F+2;let{a:q,b:R,c:O}=M$;if(q.fromBufferAttribute(H,Y[0]),R.fromBufferAttribute(H,Y[1]),O.fromBufferAttribute(H,Y[2]),M$.getNormal(qH),E[0]=`${Math.round(q.x*$)},${Math.round(q.y*$)},${Math.round(q.z*$)}`,E[1]=`${Math.round(R.x*$)},${Math.round(R.y*$)},${Math.round(R.z*$)}`,E[2]=`${Math.round(O.x*$)},${Math.round(O.y*$)},${Math.round(O.z*$)}`,E[0]===E[1]||E[1]===E[2]||E[2]===E[0])continue;for(let D=0;D<3;D++){let V=(D+1)%3,L=E[D],B=E[V],_=M$[U[D]],k=M$[U[V]],M=`${L}_${B}`,I=`${B}_${L}`,A=G.get(I);if(A){if(qH.dot(A.normal)<=W)N.push(_.x,_.y,_.z),N.push(k.x,k.y,k.z);G.set(I,null)}else if(!G.has(M))G.set(M,{index0:Y[D],index1:Y[V],normal:qH.clone()})}}for(let F of G.values())if(F){let{index0:q,index1:R}=F;D$.fromBufferAttribute(H,q),O$.fromBufferAttribute(H,R),N.push(D$.x,D$.y,D$.z),N.push(O$.x,O$.y,O$.z)}this.setAttribute("position",new q0(N,3))}}copy(J){return super.copy(J),this.parameters=Object.assign({},J.parameters),this}}class w9{constructor(){this.type="Curve",this.arcLengthDivisions=200,this.needsUpdate=!1,this.cacheArcLengths=null}getPoint(){k0("Curve: .getPoint() not implemented.")}getPointAt(J,Q){let Z=this.getUtoTmapping(J);return this.getPoint(Z,Q)}getPoints(J=5){let Q=[];for(let Z=0;Z<=J;Z++)Q.push(this.getPoint(Z/J));return Q}getSpacedPoints(J=5){let Q=[];for(let Z=0;Z<=J;Z++)Q.push(this.getPointAt(Z/J));return Q}getLength(){let J=this.getLengths();return J[J.length-1]}getLengths(J=this.arcLengthDivisions){if(this.cacheArcLengths&&this.cacheArcLengths.length===J+1&&!this.needsUpdate)return this.cacheArcLengths;this.needsUpdate=!1;let Q=[],Z,$=this.getPoint(0),W=0;Q.push(0);for(let K=1;K<=J;K++)Z=this.getPoint(K/J),W+=Z.distanceTo($),Q.push(W),$=Z;return this.cacheArcLengths=Q,Q}updateArcLengths(){this.needsUpdate=!0,this.getLengths()}getUtoTmapping(J,Q=null){let Z=this.getLengths(),$=0,W=Z.length,K;if(Q)K=Q;else K=J*Z[W-1];let H=0,X=W-1,Y;while(H<=X)if($=Math.floor(H+(X-H)/2),Y=Z[$]-K,Y<0)H=$+1;else if(Y>0)X=$-1;else{X=$;break}if($=X,Z[$]===K)return $/(W-1);let U=Z[$],G=Z[$+1]-U,N=(K-U)/G;return($+N)/(W-1)}getTangent(J,Q){let $=J-0.0001,W=J+0.0001;if($<0)$=0;if(W>1)W=1;let K=this.getPoint($),H=this.getPoint(W),X=Q||(K.isVector2?new J0:new C);return X.copy(H).sub(K).normalize(),X}getTangentAt(J,Q){let Z=this.getUtoTmapping(J);return this.getTangent(Z,Q)}computeFrenetFrames(J,Q=!1){let Z=new C,$=[],W=[],K=[],H=new C,X=new u0;for(let N=0;N<=J;N++){let F=N/J;$[N]=this.getTangentAt(F,new C)}W[0]=new C,K[0]=new C;let Y=Number.MAX_VALUE,U=Math.abs($[0].x),E=Math.abs($[0].y),G=Math.abs($[0].z);if(U<=Y)Y=U,Z.set(1,0,0);if(E<=Y)Y=E,Z.set(0,1,0);if(G<=Y)Z.set(0,0,1);H.crossVectors($[0],Z).normalize(),W[0].crossVectors($[0],H),K[0].crossVectors($[0],W[0]);for(let N=1;N<=J;N++){if(W[N]=W[N-1].clone(),K[N]=K[N-1].clone(),H.crossVectors($[N-1],$[N]),H.length()>Number.EPSILON){H.normalize();let F=Math.acos(a0($[N-1].dot($[N]),-1,1));W[N].applyMatrix4(X.makeRotationAxis(H,F))}K[N].crossVectors($[N],W[N])}if(Q===!0){let N=Math.acos(a0(W[0].dot(W[J]),-1,1));if(N/=J,$[0].dot(H.crossVectors(W[0],W[J]))>0)N=-N;for(let F=1;F<=J;F++)W[F].applyMatrix4(X.makeRotationAxis($[F],N*F)),K[F].crossVectors($[F],W[F])}return{tangents:$,normals:W,binormals:K}}clone(){return new this.constructor().copy(this)}copy(J){return this.arcLengthDivisions=J.arcLengthDivisions,this.cacheArcLengths=null,this}toJSON(){let J={metadata:{version:4.7,type:"Curve",generator:"Curve.toJSON"}};return J.arcLengthDivisions=this.arcLengthDivisions,J.type=this.type,J}fromJSON(J){return this.arcLengthDivisions=J.arcLengthDivisions,this.cacheArcLengths=null,this}}class p7 extends w9{constructor(J=0,Q=0,Z=1,$=1,W=0,K=Math.PI*2,H=!1,X=0){super();this.isEllipseCurve=!0,this.type="EllipseCurve",this.aX=J,this.aY=Q,this.xRadius=Z,this.yRadius=$,this.aStartAngle=W,this.aEndAngle=K,this.aClockwise=H,this.aRotation=X}getPoint(J,Q=new J0){let Z=Q,$=Math.PI*2,W=this.aEndAngle-this.aStartAngle,K=Math.abs(W)<Number.EPSILON;while(W<0)W+=$;while(W>$)W-=$;if(W<Number.EPSILON)if(K)W=0;else W=$;if(this.aClockwise===!0&&!K)if(W===$)W=-$;else W=W-$;let H=this.aStartAngle+J*W,X=this.aX+this.xRadius*Math.cos(H),Y=this.aY+this.yRadius*Math.sin(H);if(this.aRotation!==0){let U=Math.cos(this.aRotation),E=Math.sin(this.aRotation),G=X-this.aX,N=Y-this.aY;X=G*U-N*E+this.aX,Y=G*E+N*U+this.aY}return Z.set(X,Y)}copy(J){return super.copy(J),this.aX=J.aX,this.aY=J.aY,this.xRadius=J.xRadius,this.yRadius=J.yRadius,this.aStartAngle=J.aStartAngle,this.aEndAngle=J.aEndAngle,this.aClockwise=J.aClockwise,this.aRotation=J.aRotation,this}toJSON(){let J=super.toJSON();return J.aX=this.aX,J.aY=this.aY,J.xRadius=this.xRadius,J.yRadius=this.yRadius,J.aStartAngle=this.aStartAngle,J.aEndAngle=this.aEndAngle,J.aClockwise=this.aClockwise,J.aRotation=this.aRotation,J}fromJSON(J){return super.fromJSON(J),this.aX=J.aX,this.aY=J.aY,this.xRadius=J.xRadius,this.yRadius=J.yRadius,this.aStartAngle=J.aStartAngle,this.aEndAngle=J.aEndAngle,this.aClockwise=J.aClockwise,this.aRotation=J.aRotation,this}}class cW extends p7{constructor(J,Q,Z,$,W,K){super(J,Q,Z,Z,$,W,K);this.isArcCurve=!0,this.type="ArcCurve"}}function dX(){let J=0,Q=0,Z=0,$=0;function W(K,H,X,Y){J=K,Q=X,Z=-3*K+3*H-2*X-Y,$=2*K-2*H+X+Y}return{initCatmullRom:function(K,H,X,Y,U){W(H,X,U*(X-K),U*(Y-H))},initNonuniformCatmullRom:function(K,H,X,Y,U,E,G){let N=(H-K)/U-(X-K)/(U+E)+(X-H)/E,F=(X-H)/E-(Y-H)/(E+G)+(Y-X)/G;N*=E,F*=E,W(H,X,N,F)},calc:function(K){let H=K*K,X=H*K;return J+Q*K+Z*H+$*X}}}var J5=new C,Q5=new C,DH=new dX,OH=new dX,MH=new dX;class nW extends w9{constructor(J=[],Q=!1,Z="centripetal",$=0.5){super();this.isCatmullRomCurve3=!0,this.type="CatmullRomCurve3",this.points=J,this.closed=Q,this.curveType=Z,this.tension=$}getPoint(J,Q=new C){let Z=Q,$=this.points,W=$.length,K=(W-(this.closed?0:1))*J,H=Math.floor(K),X=K-H;if(this.closed)H+=H>0?0:(Math.floor(Math.abs(H)/W)+1)*W;else if(X===0&&H===W-1)H=W-2,X=1;let Y,U;if(this.closed||H>0)Y=$[(H-1)%W];else Q5.subVectors($[0],$[1]).add($[0]),Y=Q5;let E=$[H%W],G=$[(H+1)%W];if(this.closed||H+2<W)U=$[(H+2)%W];else J5.subVectors($[W-1],$[W-2]).add($[W-1]),U=J5;if(this.curveType==="centripetal"||this.curveType==="chordal"){let N=this.curveType==="chordal"?0.5:0.25,F=Math.pow(Y.distanceToSquared(E),N),q=Math.pow(E.distanceToSquared(G),N),R=Math.pow(G.distanceToSquared(U),N);if(q<0.0001)q=1;if(F<0.0001)F=q;if(R<0.0001)R=q;DH.initNonuniformCatmullRom(Y.x,E.x,G.x,U.x,F,q,R),OH.initNonuniformCatmullRom(Y.y,E.y,G.y,U.y,F,q,R),MH.initNonuniformCatmullRom(Y.z,E.z,G.z,U.z,F,q,R)}else if(this.curveType==="catmullrom")DH.initCatmullRom(Y.x,E.x,G.x,U.x,this.tension),OH.initCatmullRom(Y.y,E.y,G.y,U.y,this.tension),MH.initCatmullRom(Y.z,E.z,G.z,U.z,this.tension);return Z.set(DH.calc(X),OH.calc(X),MH.calc(X)),Z}copy(J){super.copy(J),this.points=[];for(let Q=0,Z=J.points.length;Q<Z;Q++){let $=J.points[Q];this.points.push($.clone())}return this.closed=J.closed,this.curveType=J.curveType,this.tension=J.tension,this}toJSON(){let J=super.toJSON();J.points=[];for(let Q=0,Z=this.points.length;Q<Z;Q++){let $=this.points[Q];J.points.push($.toArray())}return J.closed=this.closed,J.curveType=this.curveType,J.tension=this.tension,J}fromJSON(J){super.fromJSON(J),this.points=[];for(let Q=0,Z=J.points.length;Q<Z;Q++){let $=J.points[Q];this.points.push(new C().fromArray($))}return this.closed=J.closed,this.curveType=J.curveType,this.tension=J.tension,this}}function Z5(J,Q,Z,$,W){let K=($-Q)*0.5,H=(W-Z)*0.5,X=J*J,Y=J*X;return(2*Z-2*$+K+H)*Y+(-3*Z+3*$-2*K-H)*X+K*J+Z}function gF(J,Q){let Z=1-J;return Z*Z*Q}function mF(J,Q){return 2*(1-J)*J*Q}function lF(J,Q){return J*J*Q}function OQ(J,Q,Z,$){return gF(J,Q)+mF(J,Z)+lF(J,$)}function dF(J,Q){let Z=1-J;return Z*Z*Z*Q}function uF(J,Q){let Z=1-J;return 3*Z*Z*J*Q}function cF(J,Q){return 3*(1-J)*J*J*Q}function nF(J,Q){return J*J*J*Q}function MQ(J,Q,Z,$,W){return dF(J,Q)+uF(J,Z)+cF(J,$)+nF(J,W)}class sQ extends w9{constructor(J=new J0,Q=new J0,Z=new J0,$=new J0){super();this.isCubicBezierCurve=!0,this.type="CubicBezierCurve",this.v0=J,this.v1=Q,this.v2=Z,this.v3=$}getPoint(J,Q=new J0){let Z=Q,$=this.v0,W=this.v1,K=this.v2,H=this.v3;return Z.set(MQ(J,$.x,W.x,K.x,H.x),MQ(J,$.y,W.y,K.y,H.y)),Z}copy(J){return super.copy(J),this.v0.copy(J.v0),this.v1.copy(J.v1),this.v2.copy(J.v2),this.v3.copy(J.v3),this}toJSON(){let J=super.toJSON();return J.v0=this.v0.toArray(),J.v1=this.v1.toArray(),J.v2=this.v2.toArray(),J.v3=this.v3.toArray(),J}fromJSON(J){return super.fromJSON(J),this.v0.fromArray(J.v0),this.v1.fromArray(J.v1),this.v2.fromArray(J.v2),this.v3.fromArray(J.v3),this}}class sW extends w9{constructor(J=new C,Q=new C,Z=new C,$=new C){super();this.isCubicBezierCurve3=!0,this.type="CubicBezierCurve3",this.v0=J,this.v1=Q,this.v2=Z,this.v3=$}getPoint(J,Q=new C){let Z=Q,$=this.v0,W=this.v1,K=this.v2,H=this.v3;return Z.set(MQ(J,$.x,W.x,K.x,H.x),MQ(J,$.y,W.y,K.y,H.y),MQ(J,$.z,W.z,K.z,H.z)),Z}copy(J){return super.copy(J),this.v0.copy(J.v0),this.v1.copy(J.v1),this.v2.copy(J.v2),this.v3.copy(J.v3),this}toJSON(){let J=super.toJSON();return J.v0=this.v0.toArray(),J.v1=this.v1.toArray(),J.v2=this.v2.toArray(),J.v3=this.v3.toArray(),J}fromJSON(J){return super.fromJSON(J),this.v0.fromArray(J.v0),this.v1.fromArray(J.v1),this.v2.fromArray(J.v2),this.v3.fromArray(J.v3),this}}class iQ extends w9{constructor(J=new J0,Q=new J0){super();this.isLineCurve=!0,this.type="LineCurve",this.v1=J,this.v2=Q}getPoint(J,Q=new J0){let Z=Q;if(J===1)Z.copy(this.v2);else Z.copy(this.v2).sub(this.v1),Z.multiplyScalar(J).add(this.v1);return Z}getPointAt(J,Q){return this.getPoint(J,Q)}getTangent(J,Q=new J0){return Q.subVectors(this.v2,this.v1).normalize()}getTangentAt(J,Q){return this.getTangent(J,Q)}copy(J){return super.copy(J),this.v1.copy(J.v1),this.v2.copy(J.v2),this}toJSON(){let J=super.toJSON();return J.v1=this.v1.toArray(),J.v2=this.v2.toArray(),J}fromJSON(J){return super.fromJSON(J),this.v1.fromArray(J.v1),this.v2.fromArray(J.v2),this}}class iW extends w9{constructor(J=new C,Q=new C){super();this.isLineCurve3=!0,this.type="LineCurve3",this.v1=J,this.v2=Q}getPoint(J,Q=new C){let Z=Q;if(J===1)Z.copy(this.v2);else Z.copy(this.v2).sub(this.v1),Z.multiplyScalar(J).add(this.v1);return Z}getPointAt(J,Q){return this.getPoint(J,Q)}getTangent(J,Q=new C){return Q.subVectors(this.v2,this.v1).normalize()}getTangentAt(J,Q){return this.getTangent(J,Q)}copy(J){return super.copy(J),this.v1.copy(J.v1),this.v2.copy(J.v2),this}toJSON(){let J=super.toJSON();return J.v1=this.v1.toArray(),J.v2=this.v2.toArray(),J}fromJSON(J){return super.fromJSON(J),this.v1.fromArray(J.v1),this.v2.fromArray(J.v2),this}}class oQ extends w9{constructor(J=new J0,Q=new J0,Z=new J0){super();this.isQuadraticBezierCurve=!0,this.type="QuadraticBezierCurve",this.v0=J,this.v1=Q,this.v2=Z}getPoint(J,Q=new J0){let Z=Q,$=this.v0,W=this.v1,K=this.v2;return Z.set(OQ(J,$.x,W.x,K.x),OQ(J,$.y,W.y,K.y)),Z}copy(J){return super.copy(J),this.v0.copy(J.v0),this.v1.copy(J.v1),this.v2.copy(J.v2),this}toJSON(){let J=super.toJSON();return J.v0=this.v0.toArray(),J.v1=this.v1.toArray(),J.v2=this.v2.toArray(),J}fromJSON(J){return super.fromJSON(J),this.v0.fromArray(J.v0),this.v1.fromArray(J.v1),this.v2.fromArray(J.v2),this}}class aQ extends w9{constructor(J=new C,Q=new C,Z=new C){super();this.isQuadraticBezierCurve3=!0,this.type="QuadraticBezierCurve3",this.v0=J,this.v1=Q,this.v2=Z}getPoint(J,Q=new C){let Z=Q,$=this.v0,W=this.v1,K=this.v2;return Z.set(OQ(J,$.x,W.x,K.x),OQ(J,$.y,W.y,K.y),OQ(J,$.z,W.z,K.z)),Z}copy(J){return super.copy(J),this.v0.copy(J.v0),this.v1.copy(J.v1),this.v2.copy(J.v2),this}toJSON(){let J=super.toJSON();return J.v0=this.v0.toArray(),J.v1=this.v1.toArray(),J.v2=this.v2.toArray(),J}fromJSON(J){return super.fromJSON(J),this.v0.fromArray(J.v0),this.v1.fromArray(J.v1),this.v2.fromArray(J.v2),this}}class rQ extends w9{constructor(J=[]){super();this.isSplineCurve=!0,this.type="SplineCurve",this.points=J}getPoint(J,Q=new J0){let Z=Q,$=this.points,W=($.length-1)*J,K=Math.floor(W),H=W-K,X=$[K===0?K:K-1],Y=$[K],U=$[K>$.length-2?$.length-1:K+1],E=$[K>$.length-3?$.length-1:K+2];return Z.set(Z5(H,X.x,Y.x,U.x,E.x),Z5(H,X.y,Y.y,U.y,E.y)),Z}copy(J){super.copy(J),this.points=[];for(let Q=0,Z=J.points.length;Q<Z;Q++){let $=J.points[Q];this.points.push($.clone())}return this}toJSON(){let J=super.toJSON();J.points=[];for(let Q=0,Z=this.points.length;Q<Z;Q++){let $=this.points[Q];J.points.push($.toArray())}return J}fromJSON(J){super.fromJSON(J),this.points=[];for(let Q=0,Z=J.points.length;Q<Z;Q++){let $=J.points[Q];this.points.push(new J0().fromArray($))}return this}}var j$=Object.freeze({__proto__:null,ArcCurve:cW,CatmullRomCurve3:nW,CubicBezierCurve:sQ,CubicBezierCurve3:sW,EllipseCurve:p7,LineCurve:iQ,LineCurve3:iW,QuadraticBezierCurve:oQ,QuadraticBezierCurve3:aQ,SplineCurve:rQ});class oW extends w9{constructor(){super();this.type="CurvePath",this.curves=[],this.autoClose=!1,this.cacheLengths=null}add(J){this.curves.push(J)}closePath(){let J=this.curves[0].getPoint(0),Q=this.curves[this.curves.length-1].getPoint(1);if(!J.equals(Q)){let Z=J.isVector2===!0?"LineCurve":"LineCurve3";this.curves.push(new j$[Z](Q,J))}return this}getPoint(J,Q){let Z=J*this.getLength(),$=this.getCurveLengths(),W=0;while(W<$.length){if($[W]>=Z){let K=$[W]-Z,H=this.curves[W],X=H.getLength(),Y=X===0?0:1-K/X;return H.getPointAt(Y,Q)}W++}return null}getLength(){let J=this.getCurveLengths();return J[J.length-1]}updateArcLengths(){this.needsUpdate=!0,this.cacheLengths=null,this.getCurveLengths()}getCurveLengths(){if(this.cacheLengths&&this.cacheLengths.length===this.curves.length)return this.cacheLengths;let J=[],Q=0;for(let Z=0,$=this.curves.length;Z<$;Z++)Q+=this.curves[Z].getLength(),J.push(Q);return this.cacheLengths=J,J}getSpacedPoints(J=40){let Q=[];for(let Z=0;Z<=J;Z++)Q.push(this.getPoint(Z/J));if(this.autoClose)Q.push(Q[0]);return Q}getPoints(J=12){let Q=[],Z;for(let $=0,W=this.curves;$<W.length;$++){let K=W[$],H=K.isEllipseCurve?J*2:K.isLineCurve||K.isLineCurve3?1:K.isSplineCurve?J*K.points.length:J,X=K.getPoints(H);for(let Y=0;Y<X.length;Y++){let U=X[Y];if(Z&&Z.equals(U))continue;Q.push(U),Z=U}}if(this.autoClose&&Q.length>1&&!Q[Q.length-1].equals(Q[0]))Q.push(Q[0]);return Q}copy(J){super.copy(J),this.curves=[];for(let Q=0,Z=J.curves.length;Q<Z;Q++){let $=J.curves[Q];this.curves.push($.clone())}return this.autoClose=J.autoClose,this.cacheLengths=null,this}toJSON(){let J=super.toJSON();J.autoClose=this.autoClose,J.curves=[];for(let Q=0,Z=this.curves.length;Q<Z;Q++){let $=this.curves[Q];J.curves.push($.toJSON())}return J}fromJSON(J){super.fromJSON(J),this.autoClose=J.autoClose,this.curves=[];for(let Q=0,Z=J.curves.length;Q<Z;Q++){let $=J.curves[Q];this.curves.push(new j$[$.type]().fromJSON($))}return this.cacheLengths=null,this}}class f6 extends oW{constructor(J){super();if(this.type="Path",this.currentPoint=new J0,J)this.setFromPoints(J)}setFromPoints(J){this.moveTo(J[0].x,J[0].y);for(let Q=1,Z=J.length;Q<Z;Q++)this.lineTo(J[Q].x,J[Q].y);return this}moveTo(J,Q){return this.currentPoint.set(J,Q),this}lineTo(J,Q){let Z=new iQ(this.currentPoint.clone(),new J0(J,Q));return this.curves.push(Z),this.currentPoint.set(J,Q),this}quadraticCurveTo(J,Q,Z,$){let W=new oQ(this.currentPoint.clone(),new J0(J,Q),new J0(Z,$));return this.curves.push(W),this.currentPoint.set(Z,$),this}bezierCurveTo(J,Q,Z,$,W,K){let H=new sQ(this.currentPoint.clone(),new J0(J,Q),new J0(Z,$),new J0(W,K));return this.curves.push(H),this.currentPoint.set(W,K),this}splineThru(J){let Q=[this.currentPoint.clone()].concat(J),Z=new rQ(Q);return this.curves.push(Z),this.currentPoint.copy(J[J.length-1]),this}arc(J,Q,Z,$,W,K){let H=this.currentPoint.x,X=this.currentPoint.y;return this.absarc(J+H,Q+X,Z,$,W,K),this}absarc(J,Q,Z,$,W,K){return this.absellipse(J,Q,Z,Z,$,W,K),this}ellipse(J,Q,Z,$,W,K,H,X){let Y=this.currentPoint.x,U=this.currentPoint.y;return this.absellipse(J+Y,Q+U,Z,$,W,K,H,X),this}absellipse(J,Q,Z,$,W,K,H,X){let Y=new p7(J,Q,Z,$,W,K,H,X);if(this.curves.length>0){let E=Y.getPoint(0);if(!E.equals(this.currentPoint))this.lineTo(E.x,E.y)}this.curves.push(Y);let U=Y.getPoint(1);return this.currentPoint.copy(U),this}copy(J){return super.copy(J),this.currentPoint.copy(J.currentPoint),this}toJSON(){let J=super.toJSON();return J.currentPoint=this.currentPoint.toArray(),J}fromJSON(J){return super.fromJSON(J),this.currentPoint.fromArray(J.currentPoint),this}}class v8 extends f6{constructor(J){super(J);this.uuid=g9(),this.type="Shape",this.holes=[]}getPointsHoles(J){let Q=[];for(let Z=0,$=this.holes.length;Z<$;Z++)Q[Z]=this.holes[Z].getPoints(J);return Q}extractPoints(J){return{shape:this.getPoints(J),holes:this.getPointsHoles(J)}}copy(J){super.copy(J),this.holes=[];for(let Q=0,Z=J.holes.length;Q<Z;Q++){let $=J.holes[Q];this.holes.push($.clone())}return this}toJSON(){let J=super.toJSON();J.uuid=this.uuid,J.holes=[];for(let Q=0,Z=this.holes.length;Q<Z;Q++){let $=this.holes[Q];J.holes.push($.toJSON())}return J}fromJSON(J){super.fromJSON(J),this.uuid=J.uuid,this.holes=[];for(let Q=0,Z=J.holes.length;Q<Z;Q++){let $=J.holes[Q];this.holes.push(new f6().fromJSON($))}return this}}function sF(J,Q,Z=2){let $=Q&&Q.length,W=$?Q[0]*Z:J.length,K=JN(J,0,W,Z,!0),H=[];if(!K||K.next===K.prev)return H;let X,Y,U;if($)K=tF(J,Q,K,Z);if(J.length>80*Z){X=J[0],Y=J[1];let E=X,G=Y;for(let N=Z;N<W;N+=Z){let F=J[N],q=J[N+1];if(F<X)X=F;if(q<Y)Y=q;if(F>E)E=F;if(q>G)G=q}U=Math.max(E-X,G-Y),U=U!==0?32767/U:0}return RQ(K,H,Z,X,Y,U,0),H}function JN(J,Q,Z,$,W){let K;if(W===Uq(J,Q,Z,$)>0)for(let H=Q;H<Z;H+=$)K=$5(H/$|0,J[H],J[H+1],K);else for(let H=Z-$;H>=Q;H-=$)K=$5(H/$|0,J[H],J[H+1],K);if(K&&I7(K,K.next))LQ(K),K=K.next;return K}function y6(J,Q){if(!J)return J;if(!Q)Q=J;let Z=J,$;do if($=!1,!Z.steiner&&(I7(Z,Z.next)||SJ(Z.prev,Z,Z.next)===0)){if(LQ(Z),Z=Q=Z.prev,Z===Z.next)break;$=!0}else Z=Z.next;while($||Z!==Q);return Q}function RQ(J,Q,Z,$,W,K,H){if(!J)return;if(!H&&K)$q(J,$,W,K);let X=J;while(J.prev!==J.next){let{prev:Y,next:U}=J;if(K?oF(J,$,W,K):iF(J)){Q.push(Y.i,J.i,U.i),LQ(J),J=U.next,X=U.next;continue}if(J=U,J===X){if(!H)RQ(y6(J),Q,Z,$,W,K,1);else if(H===1)J=aF(y6(J),Q),RQ(J,Q,Z,$,W,K,2);else if(H===2)rF(J,Q,Z,$,W,K);break}}}function iF(J){let Q=J.prev,Z=J,$=J.next;if(SJ(Q,Z,$)>=0)return!1;let W=Q.x,K=Z.x,H=$.x,X=Q.y,Y=Z.y,U=$.y,E=Math.min(W,K,H),G=Math.min(X,Y,U),N=Math.max(W,K,H),F=Math.max(X,Y,U),q=$.next;while(q!==Q){if(q.x>=E&&q.x<=N&&q.y>=G&&q.y<=F&&qQ(W,X,K,Y,H,U,q.x,q.y)&&SJ(q.prev,q,q.next)>=0)return!1;q=q.next}return!0}function oF(J,Q,Z,$){let W=J.prev,K=J,H=J.next;if(SJ(W,K,H)>=0)return!1;let X=W.x,Y=K.x,U=H.x,E=W.y,G=K.y,N=H.y,F=Math.min(X,Y,U),q=Math.min(E,G,N),R=Math.max(X,Y,U),O=Math.max(E,G,N),D=AH(F,q,Q,Z,$),V=AH(R,O,Q,Z,$),L=J.prevZ,B=J.nextZ;while(L&&L.z>=D&&B&&B.z<=V){if(L.x>=F&&L.x<=R&&L.y>=q&&L.y<=O&&L!==W&&L!==H&&qQ(X,E,Y,G,U,N,L.x,L.y)&&SJ(L.prev,L,L.next)>=0)return!1;if(L=L.prevZ,B.x>=F&&B.x<=R&&B.y>=q&&B.y<=O&&B!==W&&B!==H&&qQ(X,E,Y,G,U,N,B.x,B.y)&&SJ(B.prev,B,B.next)>=0)return!1;B=B.nextZ}while(L&&L.z>=D){if(L.x>=F&&L.x<=R&&L.y>=q&&L.y<=O&&L!==W&&L!==H&&qQ(X,E,Y,G,U,N,L.x,L.y)&&SJ(L.prev,L,L.next)>=0)return!1;L=L.prevZ}while(B&&B.z<=V){if(B.x>=F&&B.x<=R&&B.y>=q&&B.y<=O&&B!==W&&B!==H&&qQ(X,E,Y,G,U,N,B.x,B.y)&&SJ(B.prev,B,B.next)>=0)return!1;B=B.nextZ}return!0}function aF(J,Q){let Z=J;do{let $=Z.prev,W=Z.next.next;if(!I7($,W)&&ZN($,Z,Z.next,W)&&VQ($,W)&&VQ(W,$))Q.push($.i,Z.i,W.i),LQ(Z),LQ(Z.next),Z=J=W;Z=Z.next}while(Z!==J);return y6(Z)}function rF(J,Q,Z,$,W,K){let H=J;do{let X=H.next.next;while(X!==H.prev){if(H.i!==X.i&&Hq(H,X)){let Y=$N(H,X);H=y6(H,H.next),Y=y6(Y,Y.next),RQ(H,Q,Z,$,W,K,0),RQ(Y,Q,Z,$,W,K,0);return}X=X.next}H=H.next}while(H!==J)}function tF(J,Q,Z,$){let W=[];for(let K=0,H=Q.length;K<H;K++){let X=Q[K]*$,Y=K<H-1?Q[K+1]*$:J.length,U=JN(J,X,Y,$,!1);if(U===U.next)U.steiner=!0;W.push(Kq(U))}W.sort(eF);for(let K=0;K<W.length;K++)Z=Jq(W[K],Z);return Z}function eF(J,Q){let Z=J.x-Q.x;if(Z===0){if(Z=J.y-Q.y,Z===0){let $=(J.next.y-J.y)/(J.next.x-J.x),W=(Q.next.y-Q.y)/(Q.next.x-Q.x);Z=$-W}}return Z}function Jq(J,Q){let Z=Qq(J,Q);if(!Z)return Q;let $=$N(Z,J);return y6($,$.next),y6(Z,Z.next)}function Qq(J,Q){let Z=Q,$=J.x,W=J.y,K=-1/0,H;if(I7(J,Z))return Z;do{if(I7(J,Z.next))return Z.next;else if(W<=Z.y&&W>=Z.next.y&&Z.next.y!==Z.y){let G=Z.x+(W-Z.y)*(Z.next.x-Z.x)/(Z.next.y-Z.y);if(G<=$&&G>K){if(K=G,H=Z.x<Z.next.x?Z:Z.next,G===$)return H}}Z=Z.next}while(Z!==Q);if(!H)return null;let X=H,Y=H.x,U=H.y,E=1/0;Z=H;do{if($>=Z.x&&Z.x>=Y&&$!==Z.x&&QN(W<U?$:K,W,Y,U,W<U?K:$,W,Z.x,Z.y)){let G=Math.abs(W-Z.y)/($-Z.x);if(VQ(Z,J)&&(G<E||G===E&&(Z.x>H.x||Z.x===H.x&&Zq(H,Z))))H=Z,E=G}Z=Z.next}while(Z!==X);return H}function Zq(J,Q){return SJ(J.prev,J,Q.prev)<0&&SJ(Q.next,J,J.next)<0}function $q(J,Q,Z,$){let W=J;do{if(W.z===0)W.z=AH(W.x,W.y,Q,Z,$);W.prevZ=W.prev,W.nextZ=W.next,W=W.next}while(W!==J);W.prevZ.nextZ=null,W.prevZ=null,Wq(W)}function Wq(J){let Q,Z=1;do{let $=J,W;J=null;let K=null;Q=0;while($){Q++;let H=$,X=0;for(let U=0;U<Z;U++)if(X++,H=H.nextZ,!H)break;let Y=Z;while(X>0||Y>0&&H){if(X!==0&&(Y===0||!H||$.z<=H.z))W=$,$=$.nextZ,X--;else W=H,H=H.nextZ,Y--;if(K)K.nextZ=W;else J=W;W.prevZ=K,K=W}$=H}K.nextZ=null,Z*=2}while(Q>1);return J}function AH(J,Q,Z,$,W){return J=(J-Z)*W|0,Q=(Q-$)*W|0,J=(J|J<<8)&16711935,J=(J|J<<4)&252645135,J=(J|J<<2)&858993459,J=(J|J<<1)&1431655765,Q=(Q|Q<<8)&16711935,Q=(Q|Q<<4)&252645135,Q=(Q|Q<<2)&858993459,Q=(Q|Q<<1)&1431655765,J|Q<<1}function Kq(J){let Q=J,Z=J;do{if(Q.x<Z.x||Q.x===Z.x&&Q.y<Z.y)Z=Q;Q=Q.next}while(Q!==J);return Z}function QN(J,Q,Z,$,W,K,H,X){return(W-H)*(Q-X)>=(J-H)*(K-X)&&(J-H)*($-X)>=(Z-H)*(Q-X)&&(Z-H)*(K-X)>=(W-H)*($-X)}function qQ(J,Q,Z,$,W,K,H,X){return!(J===H&&Q===X)&&QN(J,Q,Z,$,W,K,H,X)}function Hq(J,Q){return J.next.i!==Q.i&&J.prev.i!==Q.i&&!Xq(J,Q)&&(VQ(J,Q)&&VQ(Q,J)&&Yq(J,Q)&&(SJ(J.prev,J,Q.prev)||SJ(J,Q.prev,Q))||I7(J,Q)&&SJ(J.prev,J,J.next)>0&&SJ(Q.prev,Q,Q.next)>0)}function SJ(J,Q,Z){return(Q.y-J.y)*(Z.x-Q.x)-(Q.x-J.x)*(Z.y-Q.y)}function I7(J,Q){return J.x===Q.x&&J.y===Q.y}function ZN(J,Q,Z,$){let W=V$(SJ(J,Q,Z)),K=V$(SJ(J,Q,$)),H=V$(SJ(Z,$,J)),X=V$(SJ(Z,$,Q));if(W!==K&&H!==X)return!0;if(W===0&&R$(J,Z,Q))return!0;if(K===0&&R$(J,$,Q))return!0;if(H===0&&R$(Z,J,$))return!0;if(X===0&&R$(Z,Q,$))return!0;return!1}function R$(J,Q,Z){return Q.x<=Math.max(J.x,Z.x)&&Q.x>=Math.min(J.x,Z.x)&&Q.y<=Math.max(J.y,Z.y)&&Q.y>=Math.min(J.y,Z.y)}function V$(J){return J>0?1:J<0?-1:0}function Xq(J,Q){let Z=J;do{if(Z.i!==J.i&&Z.next.i!==J.i&&Z.i!==Q.i&&Z.next.i!==Q.i&&ZN(Z,Z.next,J,Q))return!0;Z=Z.next}while(Z!==J);return!1}function VQ(J,Q){return SJ(J.prev,J,J.next)<0?SJ(J,Q,J.next)>=0&&SJ(J,J.prev,Q)>=0:SJ(J,Q,J.prev)<0||SJ(J,J.next,Q)<0}function Yq(J,Q){let Z=J,$=!1,W=(J.x+Q.x)/2,K=(J.y+Q.y)/2;do{if(Z.y>K!==Z.next.y>K&&Z.next.y!==Z.y&&W<(Z.next.x-Z.x)*(K-Z.y)/(Z.next.y-Z.y)+Z.x)$=!$;Z=Z.next}while(Z!==J);return $}function $N(J,Q){let Z=kH(J.i,J.x,J.y),$=kH(Q.i,Q.x,Q.y),W=J.next,K=Q.prev;return J.next=Q,Q.prev=J,Z.next=W,W.prev=Z,$.next=Z,Z.prev=$,K.next=$,$.prev=K,$}function $5(J,Q,Z,$){let W=kH(J,Q,Z);if(!$)W.prev=W,W.next=W;else W.next=$.next,W.prev=$,$.next.prev=W,$.next=W;return W}function LQ(J){if(J.next.prev=J.prev,J.prev.next=J.next,J.prevZ)J.prevZ.nextZ=J.nextZ;if(J.nextZ)J.nextZ.prevZ=J.prevZ}function kH(J,Q,Z){return{i:J,x:Q,y:Z,prev:null,next:null,z:0,prevZ:null,nextZ:null,steiner:!1}}function Uq(J,Q,Z,$){let W=0;for(let K=Q,H=Z-$;K<Z;K+=$)W+=(J[H]-J[K])*(J[K+1]+J[H+1]),H=K;return W}class WN{static triangulate(J,Q,Z=2){return sF(J,Q,Z)}}class F9{static area(J){let Q=J.length,Z=0;for(let $=Q-1,W=0;W<Q;$=W++)Z+=J[$].x*J[W].y-J[W].x*J[$].y;return Z*0.5}static isClockWise(J){return F9.area(J)<0}static triangulateShape(J,Q){let Z=[],$=[],W=[];W5(J),K5(Z,J);let K=J.length;Q.forEach(W5);for(let X=0;X<Q.length;X++)$.push(K),K+=Q[X].length,K5(Z,Q[X]);let H=WN.triangulate(Z,$);for(let X=0;X<H.length;X+=3)W.push(H.slice(X,X+3));return W}}function W5(J){let Q=J.length;if(Q>2&&J[Q-1].equals(J[0]))J.pop()}function K5(J,Q){for(let Z=0;Z<Q.length;Z++)J.push(Q[Z].x),J.push(Q[Z].y)}class c6 extends i0{constructor(J=new v8([new J0(0.5,0.5),new J0(-0.5,0.5),new J0(-0.5,-0.5),new J0(0.5,-0.5)]),Q={}){super();this.type="ExtrudeGeometry",this.parameters={shapes:J,options:Q},J=Array.isArray(J)?J:[J];let Z=this,$=[],W=[];for(let H=0,X=J.length;H<X;H++){let Y=J[H];K(Y)}this.setAttribute("position",new q0($,3)),this.setAttribute("uv",new q0(W,2)),this.computeVertexNormals();function K(H){let X=[],Y=Q.curveSegments!==void 0?Q.curveSegments:12,U=Q.steps!==void 0?Q.steps:1,E=Q.depth!==void 0?Q.depth:1,G=Q.bevelEnabled!==void 0?Q.bevelEnabled:!0,N=Q.bevelThickness!==void 0?Q.bevelThickness:0.2,F=Q.bevelSize!==void 0?Q.bevelSize:N-0.1,q=Q.bevelOffset!==void 0?Q.bevelOffset:0,R=Q.bevelSegments!==void 0?Q.bevelSegments:3,O=Q.extrudePath,D=Q.UVGenerator!==void 0?Q.UVGenerator:Gq,V,L=!1,B,_,k,M;if(O){V=O.getSpacedPoints(U),L=!0,G=!1;let K0=O.isCatmullRomCurve3?O.closed:!1;B=O.computeFrenetFrames(U,K0),_=new C,k=new C,M=new C}if(!G)R=0,N=0,F=0,q=0;let I=H.extractPoints(Y),A=I.shape,j=I.holes;if(!F9.isClockWise(A))A=A.reverse();for(let K0=0,N0=j.length;K0<N0;K0++){let M0=j[K0];if(F9.isClockWise(M0))j[K0]=M0.reverse()}function v(K0){let T0=K0[0];for(let v0=1;v0<=K0.length;v0++){let d0=v0%K0.length,y0=K0[d0],o0=y0.x-T0.x,$J=y0.y-T0.y,OJ=o0*o0+$J*$J,p=Math.max(Math.abs(y0.x),Math.abs(y0.y),Math.abs(T0.x),Math.abs(T0.y)),hJ=0.000000000000000000010000000000000001*p*p;if(OJ<=hJ){K0.splice(d0,1),v0--;continue}T0=y0}}v(A),j.forEach(v);let f=j.length,y=A;for(let K0=0;K0<f;K0++){let N0=j[K0];A=A.concat(N0)}function m(K0,N0,M0){if(!N0)m0("ExtrudeGeometry: vec does not exist");return K0.clone().addScaledVector(N0,M0)}let s=A.length;function h(K0,N0,M0){let T0,v0,d0,y0=K0.x-N0.x,o0=K0.y-N0.y,$J=M0.x-K0.x,OJ=M0.y-K0.y,p=y0*y0+o0*o0,hJ=y0*OJ-o0*$J;if(Math.abs(hJ)>Number.EPSILON){let w0=Math.sqrt(p),PJ=Math.sqrt($J*$J+OJ*OJ),V0=N0.x-o0/w0,RJ=N0.y+y0/w0,s0=M0.x-OJ/PJ,r0=M0.y+$J/PJ,TJ=((s0-V0)*OJ-(r0-RJ)*$J)/(y0*OJ-o0*$J);T0=V0+y0*TJ-K0.x,v0=RJ+o0*TJ-K0.y;let w=T0*T0+v0*v0;if(w<=2)return new J0(T0,v0);else d0=Math.sqrt(w/2)}else{let w0=!1;if(y0>Number.EPSILON){if($J>Number.EPSILON)w0=!0}else if(y0<-Number.EPSILON){if($J<-Number.EPSILON)w0=!0}else if(Math.sign(o0)===Math.sign(OJ))w0=!0;if(w0)T0=-o0,v0=y0,d0=Math.sqrt(p);else T0=y0,v0=o0,d0=Math.sqrt(p/2)}return new J0(T0/d0,v0/d0)}let e=[];for(let K0=0,N0=y.length,M0=N0-1,T0=K0+1;K0<N0;K0++,M0++,T0++){if(M0===N0)M0=0;if(T0===N0)T0=0;e[K0]=h(y[K0],y[M0],y[T0])}let c=[],i,G0=e.concat();for(let K0=0,N0=f;K0<N0;K0++){let M0=j[K0];i=[];for(let T0=0,v0=M0.length,d0=v0-1,y0=T0+1;T0<v0;T0++,d0++,y0++){if(d0===v0)d0=0;if(y0===v0)y0=0;i[T0]=h(M0[T0],M0[d0],M0[y0])}c.push(i),G0=G0.concat(i)}let U0;if(R===0)U0=F9.triangulateShape(y,j);else{let K0=[],N0=[];for(let M0=0;M0<R;M0++){let T0=M0/R,v0=N*Math.cos(T0*Math.PI/2),d0=F*Math.sin(T0*Math.PI/2)+q;for(let y0=0,o0=y.length;y0<o0;y0++){let $J=m(y[y0],e[y0],d0);if(A0($J.x,$J.y,-v0),T0===0)K0.push($J)}for(let y0=0,o0=f;y0<o0;y0++){let $J=j[y0];i=c[y0];let OJ=[];for(let p=0,hJ=$J.length;p<hJ;p++){let w0=m($J[p],i[p],d0);if(A0(w0.x,w0.y,-v0),T0===0)OJ.push(w0)}if(T0===0)N0.push(OJ)}}U0=F9.triangulateShape(K0,N0)}let o=U0.length,$0=F+q;for(let K0=0;K0<s;K0++){let N0=G?m(A[K0],G0[K0],$0):A[K0];if(!L)A0(N0.x,N0.y,0);else k.copy(B.normals[0]).multiplyScalar(N0.x),_.copy(B.binormals[0]).multiplyScalar(N0.y),M.copy(V[0]).add(k).add(_),A0(M.x,M.y,M.z)}for(let K0=1;K0<=U;K0++)for(let N0=0;N0<s;N0++){let M0=G?m(A[N0],G0[N0],$0):A[N0];if(!L)A0(M0.x,M0.y,E/U*K0);else k.copy(B.normals[K0]).multiplyScalar(M0.x),_.copy(B.binormals[K0]).multiplyScalar(M0.y),M.copy(V[K0]).add(k).add(_),A0(M.x,M.y,M.z)}for(let K0=R-1;K0>=0;K0--){let N0=K0/R,M0=N*Math.cos(N0*Math.PI/2),T0=F*Math.sin(N0*Math.PI/2)+q;for(let v0=0,d0=y.length;v0<d0;v0++){let y0=m(y[v0],e[v0],T0);A0(y0.x,y0.y,E+M0)}for(let v0=0,d0=j.length;v0<d0;v0++){let y0=j[v0];i=c[v0];for(let o0=0,$J=y0.length;o0<$J;o0++){let OJ=m(y0[o0],i[o0],T0);if(!L)A0(OJ.x,OJ.y,E+M0);else A0(OJ.x,OJ.y+V[U-1].y,V[U-1].x+M0)}}}R0(),p0();function R0(){let K0=$.length/3;if(G){let N0=0,M0=s*N0;for(let T0=0;T0<o;T0++){let v0=U0[T0];XJ(v0[2]+M0,v0[1]+M0,v0[0]+M0)}N0=U+R*2,M0=s*N0;for(let T0=0;T0<o;T0++){let v0=U0[T0];XJ(v0[0]+M0,v0[1]+M0,v0[2]+M0)}}else{for(let N0=0;N0<o;N0++){let M0=U0[N0];XJ(M0[2],M0[1],M0[0])}for(let N0=0;N0<o;N0++){let M0=U0[N0];XJ(M0[0]+s*U,M0[1]+s*U,M0[2]+s*U)}}Z.addGroup(K0,$.length/3-K0,0)}function p0(){let K0=$.length/3,N0=0;b0(y,N0),N0+=y.length;for(let M0=0,T0=j.length;M0<T0;M0++){let v0=j[M0];b0(v0,N0),N0+=v0.length}Z.addGroup(K0,$.length/3-K0,1)}function b0(K0,N0){let M0=K0.length;while(--M0>=0){let T0=M0,v0=M0-1;if(v0<0)v0=K0.length-1;for(let d0=0,y0=U+R*2;d0<y0;d0++){let o0=s*d0,$J=s*(d0+1),OJ=N0+T0+o0,p=N0+v0+o0,hJ=N0+v0+$J,w0=N0+T0+$J;t0(OJ,p,hJ,w0)}}}function A0(K0,N0,M0){X.push(K0),X.push(N0),X.push(M0)}function XJ(K0,N0,M0){c0(K0),c0(N0),c0(M0);let T0=$.length/3,v0=D.generateTopUV(Z,$,T0-3,T0-2,T0-1);UJ(v0[0]),UJ(v0[1]),UJ(v0[2])}function t0(K0,N0,M0,T0){c0(K0),c0(N0),c0(T0),c0(N0),c0(M0),c0(T0);let v0=$.length/3,d0=D.generateSideWallUV(Z,$,v0-6,v0-3,v0-2,v0-1);UJ(d0[0]),UJ(d0[1]),UJ(d0[3]),UJ(d0[1]),UJ(d0[2]),UJ(d0[3])}function c0(K0){$.push(X[K0*3+0]),$.push(X[K0*3+1]),$.push(X[K0*3+2])}function UJ(K0){W.push(K0.x),W.push(K0.y)}}}copy(J){return super.copy(J),this.parameters=Object.assign({},J.parameters),this}toJSON(){let J=super.toJSON(),Q=this.parameters.shapes,Z=this.parameters.options;return Nq(Q,Z,J)}static fromJSON(J,Q){let Z=[];for(let W=0,K=J.shapes.length;W<K;W++){let H=Q[J.shapes[W]];Z.push(H)}let $=J.options.extrudePath;if($!==void 0)J.options.extrudePath=new j$[$.type]().fromJSON($);return new c6(Z,J.options)}}var Gq={generateTopUV:function(J,Q,Z,$,W){let K=Q[Z*3],H=Q[Z*3+1],X=Q[$*3],Y=Q[$*3+1],U=Q[W*3],E=Q[W*3+1];return[new J0(K,H),new J0(X,Y),new J0(U,E)]},generateSideWallUV:function(J,Q,Z,$,W,K){let H=Q[Z*3],X=Q[Z*3+1],Y=Q[Z*3+2],U=Q[$*3],E=Q[$*3+1],G=Q[$*3+2],N=Q[W*3],F=Q[W*3+1],q=Q[W*3+2],R=Q[K*3],O=Q[K*3+1],D=Q[K*3+2];if(Math.abs(X-E)<Math.abs(H-U))return[new J0(H,1-Y),new J0(U,1-G),new J0(N,1-q),new J0(R,1-D)];else return[new J0(X,1-Y),new J0(E,1-G),new J0(F,1-q),new J0(O,1-D)]}};function Nq(J,Q,Z){if(Z.shapes=[],Array.isArray(J))for(let $=0,W=J.length;$<W;$++){let K=J[$];Z.shapes.push(K.uuid)}else Z.shapes.push(J.uuid);if(Z.options=Object.assign({},Q),Q.extrudePath!==void 0)Z.options.extrudePath=Q.extrudePath.toJSON();return Z}class tQ extends j8{constructor(J=1,Q=0){let Z=(1+Math.sqrt(5))/2,$=[-1,Z,0,1,Z,0,-1,-Z,0,1,-Z,0,0,-1,Z,0,1,Z,0,-1,-Z,0,1,-Z,Z,0,-1,Z,0,1,-Z,0,-1,-Z,0,1],W=[0,11,5,0,5,1,0,1,7,0,7,10,0,10,11,1,5,9,5,11,4,11,10,2,10,7,6,7,1,8,3,9,4,3,4,2,3,2,6,3,6,8,3,8,9,4,9,5,2,4,11,6,2,10,8,6,7,9,8,1];super($,W,J,Q);this.type="IcosahedronGeometry",this.parameters={radius:J,detail:Q}}static fromJSON(J){return new tQ(J.radius,J.detail)}}class eQ extends i0{constructor(J=[new J0(0,-0.5),new J0(0.5,0),new J0(0,0.5)],Q=12,Z=0,$=Math.PI*2){super();this.type="LatheGeometry",this.parameters={points:J,segments:Q,phiStart:Z,phiLength:$},Q=Math.floor(Q),$=a0($,0,Math.PI*2);let W=[],K=[],H=[],X=[],Y=[],U=1/Q,E=new C,G=new J0,N=new C,F=new C,q=new C,R=0,O=0;for(let D=0;D<=J.length-1;D++)switch(D){case 0:R=J[D+1].x-J[D].x,O=J[D+1].y-J[D].y,N.x=O*1,N.y=-R,N.z=O*0,q.copy(N),N.normalize(),X.push(N.x,N.y,N.z);break;case J.length-1:q.normalize(),X.push(q.x,q.y,q.z);break;default:R=J[D+1].x-J[D].x,O=J[D+1].y-J[D].y,N.x=O*1,N.y=-R,N.z=O*0,F.copy(N),N.x+=q.x,N.y+=q.y,N.z+=q.z,N.normalize(),X.push(N.x,N.y,N.z),q.copy(F)}for(let D=0;D<=Q;D++){let V=Z+D*U*$,L=Math.sin(V),B=Math.cos(V);for(let _=0;_<=J.length-1;_++){E.x=J[_].x*L,E.y=J[_].y,E.z=J[_].x*B,K.push(E.x,E.y,E.z),G.x=D/Q,G.y=_/(J.length-1),H.push(G.x,G.y);let k=X[3*_+0]*L,M=X[3*_+1],I=X[3*_+0]*B;Y.push(k,M,I)}}for(let D=0;D<Q;D++)for(let V=0;V<J.length-1;V++){let L=V+D*J.length,B=L,_=L+J.length,k=L+J.length+1,M=L+1;W.push(B,_,M),W.push(k,M,_)}this.setIndex(W),this.setAttribute("position",new q0(K,3)),this.setAttribute("uv",new q0(H,2)),this.setAttribute("normal",new q0(Y,3))}copy(J){return super.copy(J),this.parameters=Object.assign({},J.parameters),this}static fromJSON(J){return new eQ(J.points,J.segments,J.phiStart,J.phiLength)}}class g7 extends j8{constructor(J=1,Q=0){let Z=[1,0,0,-1,0,0,0,1,0,0,-1,0,0,0,1,0,0,-1],$=[0,2,4,0,4,3,0,3,5,0,5,2,1,2,5,1,5,3,1,3,4,1,4,2];super(Z,$,J,Q);this.type="OctahedronGeometry",this.parameters={radius:J,detail:Q}}static fromJSON(J){return new g7(J.radius,J.detail)}}class n6 extends i0{constructor(J=1,Q=1,Z=1,$=1){super();this.type="PlaneGeometry",this.parameters={width:J,height:Q,widthSegments:Z,heightSegments:$};let W=J/2,K=Q/2,H=Math.floor(Z),X=Math.floor($),Y=H+1,U=X+1,E=J/H,G=Q/X,N=[],F=[],q=[],R=[];for(let O=0;O<U;O++){let D=O*G-K;for(let V=0;V<Y;V++){let L=V*E-W;F.push(L,-D,0),q.push(0,0,1),R.push(V/H),R.push(1-O/X)}}for(let O=0;O<X;O++)for(let D=0;D<H;D++){let V=D+Y*O,L=D+Y*(O+1),B=D+1+Y*(O+1),_=D+1+Y*O;N.push(V,L,_),N.push(L,B,_)}this.setIndex(N),this.setAttribute("position",new q0(F,3)),this.setAttribute("normal",new q0(q,3)),this.setAttribute("uv",new q0(R,2))}copy(J){return super.copy(J),this.parameters=Object.assign({},J.parameters),this}static fromJSON(J){return new n6(J.width,J.height,J.widthSegments,J.heightSegments)}}class JZ extends i0{constructor(J=0.5,Q=1,Z=32,$=1,W=0,K=Math.PI*2){super();this.type="RingGeometry",this.parameters={innerRadius:J,outerRadius:Q,thetaSegments:Z,phiSegments:$,thetaStart:W,thetaLength:K},Z=Math.max(3,Z),$=Math.max(1,$);let H=[],X=[],Y=[],U=[],E=J,G=(Q-J)/$,N=new C,F=new J0;for(let q=0;q<=$;q++){for(let R=0;R<=Z;R++){let O=W+R/Z*K;N.x=E*Math.cos(O),N.y=E*Math.sin(O),X.push(N.x,N.y,N.z),Y.push(0,0,1),F.x=(N.x/Q+1)/2,F.y=(N.y/Q+1)/2,U.push(F.x,F.y)}E+=G}for(let q=0;q<$;q++){let R=q*(Z+1);for(let O=0;O<Z;O++){let D=O+R,V=D,L=D+Z+1,B=D+Z+2,_=D+1;H.push(V,L,_),H.push(L,B,_)}}this.setIndex(H),this.setAttribute("position",new q0(X,3)),this.setAttribute("normal",new q0(Y,3)),this.setAttribute("uv",new q0(U,2))}copy(J){return super.copy(J),this.parameters=Object.assign({},J.parameters),this}static fromJSON(J){return new JZ(J.innerRadius,J.outerRadius,J.thetaSegments,J.phiSegments,J.thetaStart,J.thetaLength)}}class QZ extends i0{constructor(J=new v8([new J0(0,0.5),new J0(-0.5,-0.5),new J0(0.5,-0.5)]),Q=12){super();this.type="ShapeGeometry",this.parameters={shapes:J,curveSegments:Q};let Z=[],$=[],W=[],K=[],H=0,X=0;if(Array.isArray(J)===!1)Y(J);else for(let U=0;U<J.length;U++)Y(J[U]),this.addGroup(H,X,U),H+=X,X=0;this.setIndex(Z),this.setAttribute("position",new q0($,3)),this.setAttribute("normal",new q0(W,3)),this.setAttribute("uv",new q0(K,2));function Y(U){let E=$.length/3,G=U.extractPoints(Q),N=G.shape,F=G.holes;if(F9.isClockWise(N)===!1)N=N.reverse();for(let R=0,O=F.length;R<O;R++){let D=F[R];if(F9.isClockWise(D)===!0)F[R]=D.reverse()}let q=F9.triangulateShape(N,F);for(let R=0,O=F.length;R<O;R++){let D=F[R];N=N.concat(D)}for(let R=0,O=N.length;R<O;R++){let D=N[R];$.push(D.x,D.y,0),W.push(0,0,1),K.push(D.x,D.y)}for(let R=0,O=q.length;R<O;R++){let D=q[R],V=D[0]+E,L=D[1]+E,B=D[2]+E;Z.push(V,L,B),X+=3}}}copy(J){return super.copy(J),this.parameters=Object.assign({},J.parameters),this}toJSON(){let J=super.toJSON(),Q=this.parameters.shapes;return Eq(Q,J)}static fromJSON(J,Q){let Z=[];for(let $=0,W=J.shapes.length;$<W;$++){let K=Q[J.shapes[$]];Z.push(K)}return new QZ(Z,J.curveSegments)}}function Eq(J,Q){if(Q.shapes=[],Array.isArray(J))for(let Z=0,$=J.length;Z<$;Z++){let W=J[Z];Q.shapes.push(W.uuid)}else Q.shapes.push(J.uuid);return Q}class W6 extends i0{constructor(J=1,Q=32,Z=16,$=0,W=Math.PI*2,K=0,H=Math.PI){super();this.type="SphereGeometry",this.parameters={radius:J,widthSegments:Q,heightSegments:Z,phiStart:$,phiLength:W,thetaStart:K,thetaLength:H},Q=Math.max(3,Math.floor(Q)),Z=Math.max(2,Math.floor(Z));let X=Math.min(K+H,Math.PI),Y=0,U=[],E=new C,G=new C,N=[],F=[],q=[],R=[];for(let O=0;O<=Z;O++){let D=[],V=O/Z,L=K+V*H,B=J*Math.cos(L),_=Math.sqrt(J*J-B*B),k=0;if(O===0&&K===0)k=0.5/Q;else if(O===Z&&X===Math.PI)k=-0.5/Q;for(let M=0;M<=Q;M++){let I=M/Q,A=$+I*W;E.x=-_*Math.cos(A),E.y=B,E.z=_*Math.sin(A),F.push(E.x,E.y,E.z),G.copy(E).normalize(),q.push(G.x,G.y,G.z),R.push(I+k,1-V),D.push(Y++)}U.push(D)}for(let O=0;O<Z;O++)for(let D=0;D<Q;D++){let V=U[O][D+1],L=U[O][D],B=U[O+1][D],_=U[O+1][D+1];if(O!==0||K>0)N.push(V,L,_);if(O!==Z-1||X<Math.PI)N.push(L,B,_)}this.setIndex(N),this.setAttribute("position",new q0(F,3)),this.setAttribute("normal",new q0(q,3)),this.setAttribute("uv",new q0(R,2))}copy(J){return super.copy(J),this.parameters=Object.assign({},J.parameters),this}static fromJSON(J){return new W6(J.radius,J.widthSegments,J.heightSegments,J.phiStart,J.phiLength,J.thetaStart,J.thetaLength)}}class ZZ extends j8{constructor(J=1,Q=0){let Z=[1,1,1,-1,-1,1,-1,1,-1,1,-1,-1],$=[2,1,0,0,3,2,1,3,0,2,3,1];super(Z,$,J,Q);this.type="TetrahedronGeometry",this.parameters={radius:J,detail:Q}}static fromJSON(J){return new ZZ(J.radius,J.detail)}}class $Z extends i0{constructor(J=1,Q=0.4,Z=12,$=48,W=Math.PI*2,K=0,H=Math.PI*2){super();this.type="TorusGeometry",this.parameters={radius:J,tube:Q,radialSegments:Z,tubularSegments:$,arc:W,thetaStart:K,thetaLength:H},Z=Math.floor(Z),$=Math.floor($);let X=[],Y=[],U=[],E=[],G=new C,N=new C,F=new C;for(let q=0;q<=Z;q++){let R=K+q/Z*H;for(let O=0;O<=$;O++){let D=O/$*W;N.x=(J+Q*Math.cos(R))*Math.cos(D),N.y=(J+Q*Math.cos(R))*Math.sin(D),N.z=Q*Math.sin(R),Y.push(N.x,N.y,N.z),G.x=J*Math.cos(D),G.y=J*Math.sin(D),F.subVectors(N,G).normalize(),U.push(F.x,F.y,F.z),E.push(O/$),E.push(q/Z)}}for(let q=1;q<=Z;q++)for(let R=1;R<=$;R++){let O=($+1)*q+R-1,D=($+1)*(q-1)+R-1,V=($+1)*(q-1)+R,L=($+1)*q+R;X.push(O,D,L),X.push(D,V,L)}this.setIndex(X),this.setAttribute("position",new q0(Y,3)),this.setAttribute("normal",new q0(U,3)),this.setAttribute("uv",new q0(E,2))}copy(J){return super.copy(J),this.parameters=Object.assign({},J.parameters),this}static fromJSON(J){return new $Z(J.radius,J.tube,J.radialSegments,J.tubularSegments,J.arc,J.thetaStart,J.thetaLength)}}class WZ extends i0{constructor(J=1,Q=0.4,Z=64,$=8,W=2,K=3){super();this.type="TorusKnotGeometry",this.parameters={radius:J,tube:Q,tubularSegments:Z,radialSegments:$,p:W,q:K},Z=Math.floor(Z),$=Math.floor($);let H=[],X=[],Y=[],U=[],E=new C,G=new C,N=new C,F=new C,q=new C,R=new C,O=new C;for(let V=0;V<=Z;++V){let L=V/Z*W*Math.PI*2;D(L,W,K,J,N),D(L+0.01,W,K,J,F),R.subVectors(F,N),O.addVectors(F,N),q.crossVectors(R,O),O.crossVectors(q,R),q.normalize(),O.normalize();for(let B=0;B<=$;++B){let _=B/$*Math.PI*2,k=-Q*Math.cos(_),M=Q*Math.sin(_);E.x=N.x+(k*O.x+M*q.x),E.y=N.y+(k*O.y+M*q.y),E.z=N.z+(k*O.z+M*q.z),X.push(E.x,E.y,E.z),G.subVectors(E,N).normalize(),Y.push(G.x,G.y,G.z),U.push(V/Z),U.push(B/$)}}for(let V=1;V<=Z;V++)for(let L=1;L<=$;L++){let B=($+1)*(V-1)+(L-1),_=($+1)*V+(L-1),k=($+1)*V+L,M=($+1)*(V-1)+L;H.push(B,_,M),H.push(_,k,M)}this.setIndex(H),this.setAttribute("position",new q0(X,3)),this.setAttribute("normal",new q0(Y,3)),this.setAttribute("uv",new q0(U,2));function D(V,L,B,_,k){let M=Math.cos(V),I=Math.sin(V),A=B/L*V,j=Math.cos(A);k.x=_*(2+j)*0.5*M,k.y=_*(2+j)*I*0.5,k.z=_*Math.sin(A)*0.5}}copy(J){return super.copy(J),this.parameters=Object.assign({},J.parameters),this}static fromJSON(J){return new WZ(J.radius,J.tube,J.tubularSegments,J.radialSegments,J.p,J.q)}}class KZ extends i0{constructor(J=new aQ(new C(-1,-1,0),new C(-1,1,0),new C(1,1,0)),Q=64,Z=1,$=8,W=!1){super();this.type="TubeGeometry",this.parameters={path:J,tubularSegments:Q,radius:Z,radialSegments:$,closed:W};let K=J.computeFrenetFrames(Q,W);this.tangents=K.tangents,this.normals=K.normals,this.binormals=K.binormals;let H=new C,X=new C,Y=new J0,U=new C,E=[],G=[],N=[],F=[];q(),this.setIndex(F),this.setAttribute("position",new q0(E,3)),this.setAttribute("normal",new q0(G,3)),this.setAttribute("uv",new q0(N,2));function q(){for(let V=0;V<Q;V++)R(V);R(W===!1?Q:0),D(),O()}function R(V){U=J.getPointAt(V/Q,U);let L=K.normals[V],B=K.binormals[V];for(let _=0;_<=$;_++){let k=_/$*Math.PI*2,M=Math.sin(k),I=-Math.cos(k);X.x=I*L.x+M*B.x,X.y=I*L.y+M*B.y,X.z=I*L.z+M*B.z,X.normalize(),G.push(X.x,X.y,X.z),H.x=U.x+Z*X.x,H.y=U.y+Z*X.y,H.z=U.z+Z*X.z,E.push(H.x,H.y,H.z)}}function O(){for(let V=1;V<=Q;V++)for(let L=1;L<=$;L++){let B=($+1)*(V-1)+(L-1),_=($+1)*V+(L-1),k=($+1)*V+L,M=($+1)*(V-1)+L;F.push(B,_,M),F.push(_,k,M)}}function D(){for(let V=0;V<=Q;V++)for(let L=0;L<=$;L++)Y.x=V/Q,Y.y=L/$,N.push(Y.x,Y.y)}}copy(J){return super.copy(J),this.parameters=Object.assign({},J.parameters),this.tangents=J.tangents,this.normals=J.normals,this.binormals=J.binormals,this}toJSON(){let J=super.toJSON();return J.path=this.parameters.path.toJSON(),J}static fromJSON(J){return new KZ(new j$[J.path.type]().fromJSON(J.path),J.tubularSegments,J.radius,J.radialSegments,J.closed)}}class aW extends i0{constructor(J=null){super();if(this.type="WireframeGeometry",this.parameters={geometry:J},J!==null){let Q=[],Z=new Set,$=new C,W=new C;if(J.index!==null){let K=J.attributes.position,H=J.index,X=J.groups;if(X.length===0)X=[{start:0,count:H.count,materialIndex:0}];for(let Y=0,U=X.length;Y<U;++Y){let E=X[Y],G=E.start,N=E.count;for(let F=G,q=Math.min(H.count,G+N);F<q;F+=3)for(let R=0;R<3;R++){let O=H.getX(F+R),D=H.getX(F+(R+1)%3);if($.fromBufferAttribute(K,O),W.fromBufferAttribute(K,D),H5($,W,Z)===!0)Q.push($.x,$.y,$.z),Q.push(W.x,W.y,W.z)}}}else{let K=J.attributes.position;for(let H=0,X=K.count/3;H<X;H++)for(let Y=0;Y<3;Y++){let U=3*H+Y,E=3*H+(Y+1)%3;if($.fromBufferAttribute(K,U),W.fromBufferAttribute(K,E),H5($,W,Z)===!0)Q.push($.x,$.y,$.z),Q.push(W.x,W.y,W.z)}}this.setAttribute("position",new q0(Q,3))}}copy(J){return super.copy(J),this.parameters=Object.assign({},J.parameters),this}}function H5(J,Q,Z){let $=`${J.x},${J.y},${J.z}-${Q.x},${Q.y},${Q.z}`,W=`${Q.x},${Q.y},${Q.z}-${J.x},${J.y},${J.z}`;if(Z.has($)===!0||Z.has(W)===!0)return!1;else return Z.add($),Z.add(W),!0}var X5=Object.freeze({__proto__:null,BoxGeometry:D8,CapsuleGeometry:uQ,CircleGeometry:cQ,ConeGeometry:x7,CylinderGeometry:h7,DodecahedronGeometry:nQ,EdgesGeometry:uW,ExtrudeGeometry:c6,IcosahedronGeometry:tQ,LatheGeometry:eQ,OctahedronGeometry:g7,PlaneGeometry:n6,PolyhedronGeometry:j8,RingGeometry:JZ,ShapeGeometry:QZ,SphereGeometry:W6,TetrahedronGeometry:ZZ,TorusGeometry:$Z,TorusKnotGeometry:WZ,TubeGeometry:KZ,WireframeGeometry:aW});class rW extends cJ{constructor(J){super();this.isShadowMaterial=!0,this.type="ShadowMaterial",this.color=new S0(0),this.transparent=!0,this.fog=!0,this.setValues(J)}copy(J){return super.copy(J),this.color.copy(J.color),this.fog=J.fog,this}}function s6(J){let Q={};for(let Z in J){Q[Z]={};for(let $ in J[Z]){let W=J[Z][$];if(Y5(W))if(W.isRenderTargetTexture)k0("UniformsUtils: Textures of render targets cannot be cloned via cloneUniforms() or mergeUniforms()."),Q[Z][$]=null;else Q[Z][$]=W.clone();else if(Array.isArray(W))if(Y5(W[0])){let K=[];for(let H=0,X=W.length;H<X;H++)K[H]=W[H].clone();Q[Z][$]=K}else Q[Z][$]=W.slice();else Q[Z][$]=W}}return Q}function Y9(J){let Q={};for(let Z=0;Z<J.length;Z++){let $=s6(J[Z]);for(let W in $)Q[W]=$[W]}return Q}function Y5(J){return J&&(J.isColor||J.isMatrix3||J.isMatrix4||J.isVector2||J.isVector3||J.isVector4||J.isTexture||J.isQuaternion)}function Fq(J){let Q=[];for(let Z=0;Z<J.length;Z++)Q.push(J[Z].clone());return Q}function uX(J){let Q=J.getRenderTarget();if(Q===null)return J.outputColorSpace;if(Q.isXRRenderTarget===!0)return Q.texture.colorSpace;return NJ.workingColorSpace}var cX={clone:s6,merge:Y9},qq=`void main() {
	gl_Position = projectionMatrix * modelViewMatrix * vec4( position, 1.0 );
}`,Dq=`void main() {
	gl_FragColor = vec4( 1.0, 0.0, 0.0, 1.0 );
}`;class rJ extends cJ{constructor(J){super();if(this.isShaderMaterial=!0,this.type="ShaderMaterial",this.defines={},this.uniforms={},this.uniformsGroups=[],this.vertexShader=qq,this.fragmentShader=Dq,this.linewidth=1,this.wireframe=!1,this.wireframeLinewidth=1,this.fog=!1,this.lights=!1,this.clipping=!1,this.forceSinglePass=!0,this.extensions={clipCullDistance:!1,multiDraw:!1},this.defaultAttributeValues={color:[1,1,1],uv:[0,0],uv1:[0,0]},this.index0AttributeName=void 0,this.uniformsNeedUpdate=!1,this.glslVersion=null,J!==void 0)this.setValues(J)}copy(J){return super.copy(J),this.fragmentShader=J.fragmentShader,this.vertexShader=J.vertexShader,this.uniforms=s6(J.uniforms),this.uniformsGroups=Fq(J.uniformsGroups),this.defines=Object.assign({},J.defines),this.linewidth=J.linewidth,this.wireframe=J.wireframe,this.wireframeLinewidth=J.wireframeLinewidth,this.fog=J.fog,this.lights=J.lights,this.clipping=J.clipping,this.extensions=Object.assign({},J.extensions),this.glslVersion=J.glslVersion,this.defaultAttributeValues=Object.assign({},J.defaultAttributeValues),this.index0AttributeName=J.index0AttributeName,this.uniformsNeedUpdate=J.uniformsNeedUpdate,this}toJSON(J){let Q=super.toJSON(J);Q.glslVersion=this.glslVersion,Q.uniforms={};for(let $ in this.uniforms){let K=this.uniforms[$].value;if(K&&K.isTexture)Q.uniforms[$]={type:"t",value:K.toJSON(J).uuid};else if(K&&K.isColor)Q.uniforms[$]={type:"c",value:K.getHex()};else if(K&&K.isVector2)Q.uniforms[$]={type:"v2",value:K.toArray()};else if(K&&K.isVector3)Q.uniforms[$]={type:"v3",value:K.toArray()};else if(K&&K.isVector4)Q.uniforms[$]={type:"v4",value:K.toArray()};else if(K&&K.isMatrix3)Q.uniforms[$]={type:"m3",value:K.toArray()};else if(K&&K.isMatrix4)Q.uniforms[$]={type:"m4",value:K.toArray()};else Q.uniforms[$]={value:K}}if(Object.keys(this.defines).length>0)Q.defines=this.defines;Q.vertexShader=this.vertexShader,Q.fragmentShader=this.fragmentShader,Q.lights=this.lights,Q.clipping=this.clipping;let Z={};for(let $ in this.extensions)if(this.extensions[$]===!0)Z[$]=!0;if(Object.keys(Z).length>0)Q.extensions=Z;return Q}fromJSON(J,Q){if(super.fromJSON(J,Q),J.uniforms!==void 0)for(let Z in J.uniforms){let $=J.uniforms[Z];switch(this.uniforms[Z]={},$.type){case"t":this.uniforms[Z].value=Q[$.value]||null;break;case"c":this.uniforms[Z].value=new S0().setHex($.value);break;case"v2":this.uniforms[Z].value=new J0().fromArray($.value);break;case"v3":this.uniforms[Z].value=new C().fromArray($.value);break;case"v4":this.uniforms[Z].value=new HJ().fromArray($.value);break;case"m3":this.uniforms[Z].value=new JJ().fromArray($.value);break;case"m4":this.uniforms[Z].value=new u0().fromArray($.value);break;default:this.uniforms[Z].value=$.value}}if(J.defines!==void 0)this.defines=J.defines;if(J.vertexShader!==void 0)this.vertexShader=J.vertexShader;if(J.fragmentShader!==void 0)this.fragmentShader=J.fragmentShader;if(J.glslVersion!==void 0)this.glslVersion=J.glslVersion;if(J.extensions!==void 0)for(let Z in J.extensions)this.extensions[Z]=J.extensions[Z];if(J.lights!==void 0)this.lights=J.lights;if(J.clipping!==void 0)this.clipping=J.clipping;return this}}class HZ extends rJ{constructor(J){super(J);this.isRawShaderMaterial=!0,this.type="RawShaderMaterial"}}class XZ extends cJ{constructor(J){super();this.isMeshStandardMaterial=!0,this.type="MeshStandardMaterial",this.defines={STANDARD:""},this.color=new S0(16777215),this.roughness=1,this.metalness=0,this.map=null,this.lightMap=null,this.lightMapIntensity=1,this.aoMap=null,this.aoMapIntensity=1,this.emissive=new S0(0),this.emissiveIntensity=1,this.emissiveMap=null,this.bumpMap=null,this.bumpScale=1,this.normalMap=null,this.normalMapType=0,this.normalScale=new J0(1,1),this.displacementMap=null,this.displacementScale=1,this.displacementBias=0,this.roughnessMap=null,this.metalnessMap=null,this.alphaMap=null,this.envMap=null,this.envMapRotation=new q9,this.envMapIntensity=1,this.wireframe=!1,this.wireframeLinewidth=1,this.wireframeLinecap="round",this.wireframeLinejoin="round",this.flatShading=!1,this.fog=!0,this.setValues(J)}copy(J){return super.copy(J),this.defines={STANDARD:""},this.color.copy(J.color),this.roughness=J.roughness,this.metalness=J.metalness,this.map=J.map,this.lightMap=J.lightMap,this.lightMapIntensity=J.lightMapIntensity,this.aoMap=J.aoMap,this.aoMapIntensity=J.aoMapIntensity,this.emissive.copy(J.emissive),this.emissiveMap=J.emissiveMap,this.emissiveIntensity=J.emissiveIntensity,this.bumpMap=J.bumpMap,this.bumpScale=J.bumpScale,this.normalMap=J.normalMap,this.normalMapType=J.normalMapType,this.normalScale.copy(J.normalScale),this.displacementMap=J.displacementMap,this.displacementScale=J.displacementScale,this.displacementBias=J.displacementBias,this.roughnessMap=J.roughnessMap,this.metalnessMap=J.metalnessMap,this.alphaMap=J.alphaMap,this.envMap=J.envMap,this.envMapRotation.copy(J.envMapRotation),this.envMapIntensity=J.envMapIntensity,this.wireframe=J.wireframe,this.wireframeLinewidth=J.wireframeLinewidth,this.wireframeLinecap=J.wireframeLinecap,this.wireframeLinejoin=J.wireframeLinejoin,this.flatShading=J.flatShading,this.fog=J.fog,this}}class tW extends XZ{constructor(J){super();this.isMeshPhysicalMaterial=!0,this.defines={STANDARD:"",PHYSICAL:""},this.type="MeshPhysicalMaterial",this.anisotropyRotation=0,this.anisotropyMap=null,this.clearcoatMap=null,this.clearcoatRoughness=0,this.clearcoatRoughnessMap=null,this.clearcoatNormalScale=new J0(1,1),this.clearcoatNormalMap=null,this.diffuseRoughnessMap=null,this.ior=1.5,this.iridescenceMap=null,this.iridescenceIOR=1.3,this.iridescenceThicknessMinimum=100,this.iridescenceThicknessMaximum=400,this.iridescenceThicknessMap=null,this.sheenColor=new S0(0),this.sheenColorMap=null,this.sheenRoughness=1,this.sheenRoughnessMap=null,this.transmissionMap=null,this.thickness=0,this.thicknessMap=null,this.attenuationDistance=1/0,this.attenuationColor=new S0(1,1,1),this.specularIntensity=1,this.specularIntensityMap=null,this.specularColor=new S0(1,1,1),this.specularColorMap=null,this._anisotropy=0,this._clearcoat=0,this._diffuseRoughness=0,this._dispersion=0,this._iridescence=0,this._retroreflectivity=0,this._sheen=0,this._transmission=0,this.setValues(J)}get anisotropy(){return this._anisotropy}set anisotropy(J){if(this._anisotropy>0!==J>0)this.version++;this._anisotropy=J}get clearcoat(){return this._clearcoat}set clearcoat(J){if(this._clearcoat>0!==J>0)this.version++;this._clearcoat=J}get diffuseRoughness(){return this._diffuseRoughness}set diffuseRoughness(J){if(this._diffuseRoughness>0!==J>0)this.version++;this._diffuseRoughness=J}get iridescence(){return this._iridescence}set iridescence(J){if(this._iridescence>0!==J>0)this.version++;this._iridescence=J}get dispersion(){return this._dispersion}set dispersion(J){if(this._dispersion>0!==J>0)this.version++;this._dispersion=J}get reflectivity(){return a0(2.5*(this.ior-1)/(this.ior+1),0,1)}set reflectivity(J){this.ior=(1+0.4*J)/(1-0.4*J)}get retroreflectivity(){return this._retroreflectivity}set retroreflectivity(J){if(this._retroreflectivity>0!==J>0)this.version++;this._retroreflectivity=J}get sheen(){return this._sheen}set sheen(J){if(this._sheen>0!==J>0)this.version++;this._sheen=J}get transmission(){return this._transmission}set transmission(J){if(this._transmission>0!==J>0)this.version++;this._transmission=J}get iridescenceThicknessRange(){return tJ('MeshPhysicalMaterial: The "iridescenceThicknessRange" property has been replaced by "iridescenceThicknessMinimum" and "iridescenceThicknessMaximum".'),[this.iridescenceThicknessMinimum,this.iridescenceThicknessMaximum]}set iridescenceThicknessRange(J){tJ('MeshPhysicalMaterial: The "iridescenceThicknessRange" property has been replaced by "iridescenceThicknessMinimum" and "iridescenceThicknessMaximum".'),this.iridescenceThicknessMinimum=J[0],this.iridescenceThicknessMaximum=J[1]}copy(J){return super.copy(J),this.defines={STANDARD:"",PHYSICAL:""},this.anisotropy=J.anisotropy,this.anisotropyRotation=J.anisotropyRotation,this.anisotropyMap=J.anisotropyMap,this.clearcoat=J.clearcoat,this.clearcoatMap=J.clearcoatMap,this.clearcoatRoughness=J.clearcoatRoughness,this.clearcoatRoughnessMap=J.clearcoatRoughnessMap,this.clearcoatNormalMap=J.clearcoatNormalMap,this.clearcoatNormalScale.copy(J.clearcoatNormalScale),this.diffuseRoughness=J.diffuseRoughness,this.diffuseRoughnessMap=J.diffuseRoughnessMap,this.dispersion=J.dispersion,this.ior=J.ior,this.iridescence=J.iridescence,this.iridescenceMap=J.iridescenceMap,this.iridescenceIOR=J.iridescenceIOR,this.iridescenceThicknessMinimum=J.iridescenceThicknessMinimum,this.iridescenceThicknessMaximum=J.iridescenceThicknessMaximum,this.iridescenceThicknessMap=J.iridescenceThicknessMap,this.retroreflectivity=J.retroreflectivity,this.sheen=J.sheen,this.sheenColor.copy(J.sheenColor),this.sheenColorMap=J.sheenColorMap,this.sheenRoughness=J.sheenRoughness,this.sheenRoughnessMap=J.sheenRoughnessMap,this.transmission=J.transmission,this.transmissionMap=J.transmissionMap,this.thickness=J.thickness,this.thicknessMap=J.thicknessMap,this.attenuationDistance=J.attenuationDistance,this.attenuationColor.copy(J.attenuationColor),this.specularIntensity=J.specularIntensity,this.specularIntensityMap=J.specularIntensityMap,this.specularColor.copy(J.specularColor),this.specularColorMap=J.specularColorMap,this}}class eW extends cJ{constructor(J){super();this.isMeshPhongMaterial=!0,this.type="MeshPhongMaterial",this.color=new S0(16777215),this.specular=new S0(1118481),this.shininess=30,this.map=null,this.lightMap=null,this.lightMapIntensity=1,this.aoMap=null,this.aoMapIntensity=1,this.emissive=new S0(0),this.emissiveIntensity=1,this.emissiveMap=null,this.bumpMap=null,this.bumpScale=1,this.normalMap=null,this.normalMapType=0,this.normalScale=new J0(1,1),this.displacementMap=null,this.displacementScale=1,this.displacementBias=0,this.specularMap=null,this.alphaMap=null,this.envMap=null,this.envMapRotation=new q9,this.combine=0,this.reflectivity=1,this.envMapIntensity=1,this.refractionRatio=0.98,this.wireframe=!1,this.wireframeLinewidth=1,this.wireframeLinecap="round",this.wireframeLinejoin="round",this.flatShading=!1,this.fog=!0,this.setValues(J)}copy(J){return super.copy(J),this.color.copy(J.color),this.specular.copy(J.specular),this.shininess=J.shininess,this.map=J.map,this.lightMap=J.lightMap,this.lightMapIntensity=J.lightMapIntensity,this.aoMap=J.aoMap,this.aoMapIntensity=J.aoMapIntensity,this.emissive.copy(J.emissive),this.emissiveMap=J.emissiveMap,this.emissiveIntensity=J.emissiveIntensity,this.bumpMap=J.bumpMap,this.bumpScale=J.bumpScale,this.normalMap=J.normalMap,this.normalMapType=J.normalMapType,this.normalScale.copy(J.normalScale),this.displacementMap=J.displacementMap,this.displacementScale=J.displacementScale,this.displacementBias=J.displacementBias,this.specularMap=J.specularMap,this.alphaMap=J.alphaMap,this.envMap=J.envMap,this.envMapRotation.copy(J.envMapRotation),this.combine=J.combine,this.reflectivity=J.reflectivity,this.envMapIntensity=J.envMapIntensity,this.refractionRatio=J.refractionRatio,this.wireframe=J.wireframe,this.wireframeLinewidth=J.wireframeLinewidth,this.wireframeLinecap=J.wireframeLinecap,this.wireframeLinejoin=J.wireframeLinejoin,this.flatShading=J.flatShading,this.fog=J.fog,this}}class JK extends cJ{constructor(J){super();this.isMeshToonMaterial=!0,this.defines={TOON:""},this.type="MeshToonMaterial",this.color=new S0(16777215),this.map=null,this.gradientMap=null,this.lightMap=null,this.lightMapIntensity=1,this.aoMap=null,this.aoMapIntensity=1,this.emissive=new S0(0),this.emissiveIntensity=1,this.emissiveMap=null,this.bumpMap=null,this.bumpScale=1,this.normalMap=null,this.normalMapType=0,this.normalScale=new J0(1,1),this.displacementMap=null,this.displacementScale=1,this.displacementBias=0,this.alphaMap=null,this.wireframe=!1,this.wireframeLinewidth=1,this.wireframeLinecap="round",this.wireframeLinejoin="round",this.fog=!0,this.setValues(J)}copy(J){return super.copy(J),this.color.copy(J.color),this.map=J.map,this.gradientMap=J.gradientMap,this.lightMap=J.lightMap,this.lightMapIntensity=J.lightMapIntensity,this.aoMap=J.aoMap,this.aoMapIntensity=J.aoMapIntensity,this.emissive.copy(J.emissive),this.emissiveMap=J.emissiveMap,this.emissiveIntensity=J.emissiveIntensity,this.bumpMap=J.bumpMap,this.bumpScale=J.bumpScale,this.normalMap=J.normalMap,this.normalMapType=J.normalMapType,this.normalScale.copy(J.normalScale),this.displacementMap=J.displacementMap,this.displacementScale=J.displacementScale,this.displacementBias=J.displacementBias,this.alphaMap=J.alphaMap,this.wireframe=J.wireframe,this.wireframeLinewidth=J.wireframeLinewidth,this.wireframeLinecap=J.wireframeLinecap,this.wireframeLinejoin=J.wireframeLinejoin,this.fog=J.fog,this}}class QK extends cJ{constructor(J){super();this.isMeshNormalMaterial=!0,this.type="MeshNormalMaterial",this.bumpMap=null,this.bumpScale=1,this.normalMap=null,this.normalMapType=0,this.normalScale=new J0(1,1),this.displacementMap=null,this.displacementScale=1,this.displacementBias=0,this.wireframe=!1,this.wireframeLinewidth=1,this.flatShading=!1,this.setValues(J)}copy(J){return super.copy(J),this.bumpMap=J.bumpMap,this.bumpScale=J.bumpScale,this.normalMap=J.normalMap,this.normalMapType=J.normalMapType,this.normalScale.copy(J.normalScale),this.displacementMap=J.displacementMap,this.displacementScale=J.displacementScale,this.displacementBias=J.displacementBias,this.wireframe=J.wireframe,this.wireframeLinewidth=J.wireframeLinewidth,this.flatShading=J.flatShading,this}}class ZK extends cJ{constructor(J){super();this.isMeshLambertMaterial=!0,this.type="MeshLambertMaterial",this.color=new S0(16777215),this.map=null,this.lightMap=null,this.lightMapIntensity=1,this.aoMap=null,this.aoMapIntensity=1,this.emissive=new S0(0),this.emissiveIntensity=1,this.emissiveMap=null,this.bumpMap=null,this.bumpScale=1,this.normalMap=null,this.normalMapType=0,this.normalScale=new J0(1,1),this.displacementMap=null,this.displacementScale=1,this.displacementBias=0,this.specularMap=null,this.alphaMap=null,this.envMap=null,this.envMapRotation=new q9,this.combine=0,this.reflectivity=1,this.envMapIntensity=1,this.refractionRatio=0.98,this.wireframe=!1,this.wireframeLinewidth=1,this.wireframeLinecap="round",this.wireframeLinejoin="round",this.flatShading=!1,this.fog=!0,this.setValues(J)}copy(J){return super.copy(J),this.color.copy(J.color),this.map=J.map,this.lightMap=J.lightMap,this.lightMapIntensity=J.lightMapIntensity,this.aoMap=J.aoMap,this.aoMapIntensity=J.aoMapIntensity,this.emissive.copy(J.emissive),this.emissiveMap=J.emissiveMap,this.emissiveIntensity=J.emissiveIntensity,this.bumpMap=J.bumpMap,this.bumpScale=J.bumpScale,this.normalMap=J.normalMap,this.normalMapType=J.normalMapType,this.normalScale.copy(J.normalScale),this.displacementMap=J.displacementMap,this.displacementScale=J.displacementScale,this.displacementBias=J.displacementBias,this.specularMap=J.specularMap,this.alphaMap=J.alphaMap,this.envMap=J.envMap,this.envMapRotation.copy(J.envMapRotation),this.combine=J.combine,this.reflectivity=J.reflectivity,this.envMapIntensity=J.envMapIntensity,this.refractionRatio=J.refractionRatio,this.wireframe=J.wireframe,this.wireframeLinewidth=J.wireframeLinewidth,this.wireframeLinecap=J.wireframeLinecap,this.wireframeLinejoin=J.wireframeLinejoin,this.flatShading=J.flatShading,this.fog=J.fog,this}}class YZ extends cJ{constructor(J){super();this.isMeshDepthMaterial=!0,this.type="MeshDepthMaterial",this.depthPacking=3200,this.map=null,this.alphaMap=null,this.displacementMap=null,this.displacementScale=1,this.displacementBias=0,this.wireframe=!1,this.wireframeLinewidth=1,this.setValues(J)}copy(J){return super.copy(J),this.depthPacking=J.depthPacking,this.map=J.map,this.alphaMap=J.alphaMap,this.displacementMap=J.displacementMap,this.displacementScale=J.displacementScale,this.displacementBias=J.displacementBias,this.wireframe=J.wireframe,this.wireframeLinewidth=J.wireframeLinewidth,this}}class UZ extends cJ{constructor(J){super();this.isMeshDistanceMaterial=!0,this.type="MeshDistanceMaterial",this.map=null,this.alphaMap=null,this.displacementMap=null,this.displacementScale=1,this.displacementBias=0,this.setValues(J)}copy(J){return super.copy(J),this.map=J.map,this.alphaMap=J.alphaMap,this.displacementMap=J.displacementMap,this.displacementScale=J.displacementScale,this.displacementBias=J.displacementBias,this}}class $K extends cJ{constructor(J){super();this.isMeshMatcapMaterial=!0,this.defines={MATCAP:""},this.type="MeshMatcapMaterial",this.color=new S0(16777215),this.matcap=null,this.map=null,this.bumpMap=null,this.bumpScale=1,this.normalMap=null,this.normalMapType=0,this.normalScale=new J0(1,1),this.displacementMap=null,this.displacementScale=1,this.displacementBias=0,this.alphaMap=null,this.wireframe=!1,this.wireframeLinewidth=1,this.flatShading=!1,this.fog=!0,this.setValues(J)}copy(J){return super.copy(J),this.defines={MATCAP:""},this.color.copy(J.color),this.matcap=J.matcap,this.map=J.map,this.bumpMap=J.bumpMap,this.bumpScale=J.bumpScale,this.normalMap=J.normalMap,this.normalMapType=J.normalMapType,this.normalScale.copy(J.normalScale),this.displacementMap=J.displacementMap,this.displacementScale=J.displacementScale,this.displacementBias=J.displacementBias,this.alphaMap=J.alphaMap,this.wireframe=J.wireframe,this.wireframeLinewidth=J.wireframeLinewidth,this.flatShading=J.flatShading,this.fog=J.fog,this}}class WK extends Q9{constructor(J){super();this.isLineDashedMaterial=!0,this.type="LineDashedMaterial",this.scale=1,this.dashSize=3,this.gapSize=1,this.setValues(J)}copy(J){return super.copy(J),this.scale=J.scale,this.dashSize=J.dashSize,this.gapSize=J.gapSize,this}}function a9(J,Q){if(!J||J.constructor===Q)return J;if(typeof Q.BYTES_PER_ELEMENT==="number")return new Q(J);return Array.prototype.slice.call(J)}function R7(J){return J!==void 0&&J.inTangents!==void 0&&J.outTangents!==void 0}function KN(J){function Q(W,K){return J[W]-J[K]}let Z=J.length,$=Array(Z);for(let W=0;W!==Z;++W)$[W]=W;return $.sort(Q),$}function CH(J,Q,Z){let $=J.length,W=new J.constructor($);for(let K=0,H=0;H!==$;++K){let X=Z[K]*Q;for(let Y=0;Y!==Q;++Y)W[H++]=J[X+Y]}return W}function HN(J,Q,Z,$){let W=1,K=J[0];while(K!==void 0&&K[$]===void 0)K=J[W++];if(K===void 0)return;let H=K[$];if(H===void 0)return;if(Array.isArray(H))do{if(H=K[$],H!==void 0)Q.push(K.time),Z.push(...H);K=J[W++]}while(K!==void 0);else if(H.toArray!==void 0)do{if(H=K[$],H!==void 0)Q.push(K.time),H.toArray(Z,Z.length);K=J[W++]}while(K!==void 0);else do{if(H=K[$],H!==void 0)Q.push(K.time),Z.push(H);K=J[W++]}while(K!==void 0)}function Oq(J,Q,Z,$,W=30){let K=J.clone();K.name=Q;let H=[];for(let Y=0;Y<K.tracks.length;++Y){let U=K.tracks[Y],E=U.getValueSize(),G=[],N=[];for(let F=0;F<U.times.length;++F){let q=U.times[F]*W;if(q<Z||q>=$)continue;G.push(U.times[F]);for(let R=0;R<E;++R)N.push(U.values[F*E+R])}if(G.length===0)continue;U.times=a9(G,U.times.constructor),U.values=a9(N,U.values.constructor),H.push(U)}K.tracks=H;let X=1/0;for(let Y=0;Y<K.tracks.length;++Y)if(X>K.tracks[Y].times[0])X=K.tracks[Y].times[0];for(let Y=0;Y<K.tracks.length;++Y)K.tracks[Y].shift(-1*X);return K.resetDuration(),K}function Mq(J,Q=0,Z=J,$=30){if($<=0)$=30;let W=Z.tracks.length,K=Q/$;for(let H=0;H<W;++H){let X=Z.tracks[H],Y=X.ValueTypeName;if(Y==="bool"||Y==="string")continue;let U=J.tracks.find(function(D){return D.name===X.name&&D.ValueTypeName===Y});if(U===void 0)continue;let E=0,G=X.getValueSize();if(X.createInterpolant.isInterpolantFactoryMethodGLTFCubicSpline)E=G/3;let N=0,F=U.getValueSize();if(U.createInterpolant.isInterpolantFactoryMethodGLTFCubicSpline)N=F/3;let q=X.times.length-1,R;if(K<=X.times[0]){let D=E,V=G-E;R=X.values.slice(D,V)}else if(K>=X.times[q]){let D=q*G+E,V=D+G-E;R=X.values.slice(D,V)}else{let D=X.createInterpolant();D.evaluate(K),R=D.resultBuffer.slice()}if(Y==="quaternion")new jJ().fromArray(R).normalize().conjugate().toArray(R);let O=U.times.length;for(let D=0;D<O;++D)if(Y==="quaternion")for(let V=0;V<F;V+=4){let L=D*F+V;jJ.multiplyQuaternionsFlat(U.values,L,R,0,U.values,L)}else{let V=D*F+N,L=F-N*2;for(let B=0;B<L;++B)U.values[V+B]-=R[B]}}return J.blendMode=2501,J}class nX{static convertArray(J,Q){return a9(J,Q)}static isTypedArray(J){return cG(J)}static hasTangents(J){return R7(J)}static getKeyframeOrder(J){return KN(J)}static sortedArray(J,Q,Z){return CH(J,Q,Z)}static flattenJSON(J,Q,Z,$){HN(J,Q,Z,$)}static subclip(J,Q,Z,$,W=30){return Oq(J,Q,Z,$,W)}static makeClipAdditive(J,Q=0,Z=J,$=30){return Mq(J,Q,Z,$)}}class K6{constructor(J,Q,Z,$){this.parameterPositions=J,this._cachedIndex=0,this.resultBuffer=$!==void 0?$:new Q.constructor(Z),this.sampleValues=Q,this.valueSize=Z,this.settings=null,this.DefaultSettings_={}}evaluate(J){let Q=this.parameterPositions,Z=this._cachedIndex,$=Q[Z],W=Q[Z-1];J:{Q:{let K;Z:{$:if(!(J<$)){for(let H=Z+2;;){if($===void 0){if(J<W)break $;return Z=Q.length,this._cachedIndex=Z,this.copySampleValue_(Z-1)}if(Z===H)break;if(W=$,$=Q[++Z],J<$)break Q}K=Q.length;break Z}if(!(J>=W)){let H=Q[1];if(J<H)Z=2,W=H;for(let X=Z-2;;){if(W===void 0)return this._cachedIndex=0,this.copySampleValue_(0);if(Z===X)break;if($=W,W=Q[--Z-1],J>=W)break Q}K=Z,Z=0;break Z}break J}while(Z<K){let H=Z+K>>>1;if(J<Q[H])K=H;else Z=H+1}if($=Q[Z],W=Q[Z-1],W===void 0)return this._cachedIndex=0,this.copySampleValue_(0);if($===void 0)return Z=Q.length,this._cachedIndex=Z,this.copySampleValue_(Z-1)}this._cachedIndex=Z,this.intervalChanged_(Z,W,$)}return this.interpolate_(Z,W,J,$)}getSettings_(){return this.settings||this.DefaultSettings_}copySampleValue_(J){let Q=this.resultBuffer,Z=this.sampleValues,$=this.valueSize,W=J*$;for(let K=0;K!==$;++K)Q[K]=Z[W+K];return Q}interpolate_(){throw Error("THREE.Interpolant: Call to abstract method.")}intervalChanged_(){}}class KK extends K6{constructor(J,Q,Z,$){super(J,Q,Z,$);this._weightPrev=-0,this._offsetPrev=-0,this._weightNext=-0,this._offsetNext=-0,this.DefaultSettings_={endingStart:2400,endingEnd:2400}}intervalChanged_(J,Q,Z){let $=this.parameterPositions,W=J-2,K=J+1,H=$[W],X=$[K];if(H===void 0)switch(this.getSettings_().endingStart){case 2401:W=J,H=2*Q-Z;break;case 2402:W=$.length-2,H=Q+$[W]-$[W+1];break;default:W=J,H=Z}if(X===void 0)switch(this.getSettings_().endingEnd){case 2401:K=J,X=2*Z-Q;break;case 2402:K=1,X=Z+$[1]-$[0];break;default:K=J-1,X=Q}let Y=(Z-Q)*0.5,U=this.valueSize;this._weightPrev=Y/(Q-H),this._weightNext=Y/(X-Z),this._offsetPrev=W*U,this._offsetNext=K*U}interpolate_(J,Q,Z,$){let W=this.resultBuffer,K=this.sampleValues,H=this.valueSize,X=J*H,Y=X-H,U=this._offsetPrev,E=this._offsetNext,G=this._weightPrev,N=this._weightNext,F=(Z-Q)/($-Q),q=F*F,R=q*F,O=-G*R+2*G*q-G*F,D=(1+G)*R+(-1.5-2*G)*q+(-0.5+G)*F+1,V=(-1-N)*R+(1.5+N)*q+0.5*F,L=N*R-N*q;for(let B=0;B!==H;++B)W[B]=O*K[U+B]+D*K[Y+B]+V*K[X+B]+L*K[E+B];return W}}class GZ extends K6{constructor(J,Q,Z,$){super(J,Q,Z,$)}interpolate_(J,Q,Z,$){let W=this.resultBuffer,K=this.sampleValues,H=this.valueSize,X=J*H,Y=X-H,U=(Z-Q)/($-Q),E=1-U;for(let G=0;G!==H;++G)W[G]=K[Y+G]*E+K[X+G]*U;return W}}class HK extends K6{constructor(J,Q,Z,$){super(J,Q,Z,$)}interpolate_(J){return this.copySampleValue_(J-1)}}class XK extends K6{interpolate_(J,Q,Z,$){let W=this.resultBuffer,K=this.sampleValues,H=this.valueSize,X=J*H,Y=X-H,U=this.inTangents,E=this.outTangents;if(!U||!E){let F=(Z-Q)/($-Q),q=1-F;for(let R=0;R!==H;++R)W[R]=K[Y+R]*q+K[X+R]*F;return W}let G=H*2,N=J-1;for(let F=0;F!==H;++F){let q=K[Y+F],R=K[X+F],O=N*G+F*2,D=E[O],V=E[O+1],L=J*G+F*2,B=U[L],_=U[L+1],k=Vq(Z,Q,D,B,$);W[F]=XN(k,q,V,_,R)}return W}}function XN(J,Q,Z,$,W){let K=1-J;return K*K*K*Q+3*K*K*J*Z+3*K*J*J*$+J*J*J*W}function Rq(J,Q,Z,$,W){let K=1-J;return 3*K*K*(Z-Q)+6*K*J*($-Z)+3*J*J*(W-$)}function Vq(J,Q,Z,$,W){let K=(J-Q)/(W-Q);for(let H=0;H<8;H++){let X=XN(K,Q,Z,$,W)-J;if(Math.abs(X)<0.0000000001)break;let Y=Rq(K,Q,Z,$,W);if(Math.abs(Y)<0.0000000001)break;K=Math.max(0,Math.min(1,K-X/Y))}return K}class B9{constructor(J,Q,Z,$){if(J===void 0)throw Error("THREE.KeyframeTrack: track name is undefined");if(Q===void 0||Q.length===0)throw Error("THREE.KeyframeTrack: no keyframes in track named "+J);this.name=J,this.times=a9(Q,this.TimeBufferType),this.values=a9(Z,this.ValueBufferType),this.setInterpolation($||this.DefaultInterpolation)}static toJSON(J){let Q=J.constructor,Z;if(Q.toJSON!==this.toJSON)Z=Q.toJSON(J);else{Z={name:J.name,times:a9(J.times,Array),values:a9(J.values,Array)};let $=J.getInterpolation();if($!==J.DefaultInterpolation)Z.interpolation=$;if(R7(J.settings))Z.settings={inTangents:a9(J.settings.inTangents,Array),outTangents:a9(J.settings.outTangents,Array)}}return Z.type=J.ValueTypeName,Z}InterpolantFactoryMethodDiscrete(J){return new HK(this.times,this.values,this.getValueSize(),J)}InterpolantFactoryMethodLinear(J){return new GZ(this.times,this.values,this.getValueSize(),J)}InterpolantFactoryMethodSmooth(J){return new KK(this.times,this.values,this.getValueSize(),J)}InterpolantFactoryMethodBezier(J){let Q=new XK(this.times,this.values,this.getValueSize(),J);if(this.settings)Q.inTangents=this.settings.inTangents,Q.outTangents=this.settings.outTangents;return Q}setInterpolation(J){let Q;switch(J){case 2300:Q=this.InterpolantFactoryMethodDiscrete;break;case 2301:Q=this.InterpolantFactoryMethodLinear;break;case 2302:Q=this.InterpolantFactoryMethodSmooth;break;case 2303:Q=this.InterpolantFactoryMethodBezier;break}if(Q===void 0){let Z="unsupported interpolation for "+this.ValueTypeName+" keyframe track named "+this.name;if(this.createInterpolant===void 0)if(J!==this.DefaultInterpolation)this.setInterpolation(this.DefaultInterpolation);else throw Error(Z);return k0("KeyframeTrack:",Z),this}return this.createInterpolant=Q,this}getInterpolation(){switch(this.createInterpolant){case this.InterpolantFactoryMethodDiscrete:return 2300;case this.InterpolantFactoryMethodLinear:return 2301;case this.InterpolantFactoryMethodSmooth:return 2302;case this.InterpolantFactoryMethodBezier:return 2303}}getValueSize(){return this.values.length/this.times.length}shift(J){if(J!==0){let Q=this.times;for(let Z=0,$=Q.length;Z!==$;++Z)Q[Z]+=J;if(R7(this.settings))U5(this.settings.inTangents,J),U5(this.settings.outTangents,J)}return this}scale(J){if(J!==1){let Q=this.times;for(let Z=0,$=Q.length;Z!==$;++Z)Q[Z]*=J;if(R7(this.settings))G5(this.settings.inTangents,J),G5(this.settings.outTangents,J)}return this}trim(J,Q){let Z=this.times,$=Z.length,W=0,K=$-1;while(W!==$&&Z[W]<J)++W;while(K!==-1&&Z[K]>Q)--K;if(++K,W!==0||K!==$){if(W>=K)K=Math.max(K,1),W=K-1;let H=this.getValueSize();this.times=Z.slice(W,K),this.values=this.values.slice(W*H,K*H)}return this}validate(){let J=!0,Q=this.getValueSize();if(Q-Math.floor(Q)!==0)m0("KeyframeTrack: Invalid value size in track.",this),J=!1;let Z=this.times,$=this.values,W=Z.length;if(W===0)m0("KeyframeTrack: Track is empty.",this),J=!1;let K=null;for(let H=0;H!==W;H++){let X=Z[H];if(typeof X==="number"&&isNaN(X)){m0("KeyframeTrack: Time is not a valid number.",this,H,X),J=!1;break}if(K!==null&&K>X){m0("KeyframeTrack: Out of order keys.",this,H,X,K),J=!1;break}K=X}if($!==void 0){if(cG($))for(let H=0,X=$.length;H!==X;++H){let Y=$[H];if(isNaN(Y)){m0("KeyframeTrack: Value is not a valid number.",this,H,Y),J=!1;break}}}return J}optimize(){let J=this.times.slice(),Q=this.values.slice(),Z=this.getValueSize(),$=this.getInterpolation()===2302,W=J.length-1,K=1;for(let H=1;H<W;++H){let X=!1,Y=J[H],U=J[H+1];if(Y!==U&&(H!==1||Y!==J[0]))if(!$){let E=H*Z,G=E-Z,N=E+Z;for(let F=0;F!==Z;++F){let q=Q[E+F];if(q!==Q[G+F]||q!==Q[N+F]){X=!0;break}}}else X=!0;if(X){if(H!==K){J[K]=J[H];let E=H*Z,G=K*Z;for(let N=0;N!==Z;++N)Q[G+N]=Q[E+N]}++K}}if(W>0){J[K]=J[W];for(let H=W*Z,X=K*Z,Y=0;Y!==Z;++Y)Q[X+Y]=Q[H+Y];++K}if(K!==J.length)this.times=J.slice(0,K),this.values=Q.slice(0,K*Z);else this.times=J,this.values=Q;return this}clone(){let J=this.times.slice(),Q=this.values.slice(),$=new this.constructor(this.name,J,Q);if($.createInterpolant=this.createInterpolant,R7(this.settings))$.settings={inTangents:this.settings.inTangents.slice(),outTangents:this.settings.outTangents.slice()};return $}}function U5(J,Q){for(let Z=0,$=J.length;Z!==$;Z+=2)J[Z]+=Q}function G5(J,Q){for(let Z=0,$=J.length;Z!==$;Z+=2)J[Z]*=Q}B9.prototype.ValueTypeName="";B9.prototype.TimeBufferType=Float32Array;B9.prototype.ValueBufferType=Float32Array;B9.prototype.DefaultInterpolation=2301;class f8 extends B9{constructor(J,Q,Z){super(J,Q,Z)}}f8.prototype.ValueTypeName="bool";f8.prototype.ValueBufferType=Array;f8.prototype.DefaultInterpolation=2300;f8.prototype.InterpolantFactoryMethodLinear=void 0;f8.prototype.InterpolantFactoryMethodSmooth=void 0;class NZ extends B9{constructor(J,Q,Z,$){super(J,Q,Z,$)}}NZ.prototype.ValueTypeName="color";class m7 extends B9{constructor(J,Q,Z,$){super(J,Q,Z,$)}}m7.prototype.ValueTypeName="number";class YK extends K6{constructor(J,Q,Z,$){super(J,Q,Z,$)}interpolate_(J,Q,Z,$){let W=this.resultBuffer,K=this.sampleValues,H=this.valueSize,X=(Z-Q)/($-Q),Y=J*H;for(let U=Y+H;Y!==U;Y+=4)jJ.slerpFlat(W,0,K,Y-H,K,Y,X);return W}}class l7 extends B9{constructor(J,Q,Z,$){super(J,Q,Z,$)}InterpolantFactoryMethodLinear(J){return new YK(this.times,this.values,this.getValueSize(),J)}}l7.prototype.ValueTypeName="quaternion";l7.prototype.InterpolantFactoryMethodSmooth=void 0;class y8 extends B9{constructor(J,Q,Z){super(J,Q,Z)}}y8.prototype.ValueTypeName="string";y8.prototype.ValueBufferType=Array;y8.prototype.DefaultInterpolation=2300;y8.prototype.InterpolantFactoryMethodLinear=void 0;y8.prototype.InterpolantFactoryMethodSmooth=void 0;class EZ extends B9{constructor(J,Q,Z,$){super(J,Q,Z,$)}}EZ.prototype.ValueTypeName="vector";class b6{constructor(J="",Q=-1,Z=[],$=2500){if(this.name=J,this.tracks=Z,this.duration=Q,this.blendMode=$,this.uuid=g9(),this.userData={},this.duration<0)this.resetDuration()}static parse(J){let Q=[],Z=J.tracks,$=1/(J.fps||1);for(let K=0,H=Z.length;K!==H;++K)Q.push(Bq(Z[K]).scale($));let W=new this(J.name,J.duration,Q,J.blendMode);return W.uuid=J.uuid,W.userData=JSON.parse(J.userData||"{}"),W}static toJSON(J){let Q=[],Z=J.tracks,$={name:J.name,duration:J.duration,tracks:Q,uuid:J.uuid,blendMode:J.blendMode,userData:JSON.stringify(J.userData)};for(let W=0,K=Z.length;W!==K;++W)Q.push(B9.toJSON(Z[W]));return $}static CreateFromMorphTargetSequence(J,Q,Z,$){let W=Q.length,K=[];for(let H=0;H<W;H++){let X=[],Y=[];X.push((H+W-1)%W,H,(H+1)%W),Y.push(0,1,0);let U=KN(X);if(X=CH(X,1,U),Y=CH(Y,1,U),!$&&X[0]===0)X.push(W),Y.push(Y[0]);K.push(new m7(".morphTargetInfluences["+Q[H].name+"]",X,Y).scale(1/Z))}return new this(J,-1,K)}static findByName(J,Q){let Z=J;if(!Array.isArray(J)){let $=J;Z=$.geometry&&$.geometry.animations||$.animations}for(let $=0;$<Z.length;$++)if(Z[$].name===Q)return Z[$];return null}static CreateClipsFromMorphTargetSequences(J,Q,Z){let $={},W=/^([\w-]*?)([\d]+)$/;for(let H=0,X=J.length;H<X;H++){let Y=J[H],U=Y.name.match(W);if(U&&U.length>1){let E=U[1],G=$[E];if(!G)$[E]=G=[];G.push(Y)}}let K=[];for(let H in $)K.push(this.CreateFromMorphTargetSequence(H,$[H],Q,Z));return K}resetDuration(){let J=this.tracks,Q=0;for(let Z=0,$=J.length;Z!==$;++Z){let W=this.tracks[Z];Q=Math.max(Q,W.times[W.times.length-1])}return this.duration=Q,this}trim(){for(let J=0;J<this.tracks.length;J++)this.tracks[J].trim(0,this.duration);return this}validate(){let J=!0;for(let Q=0;Q<this.tracks.length;Q++)J=J&&this.tracks[Q].validate();return J}optimize(){for(let J=0;J<this.tracks.length;J++)this.tracks[J].optimize();return this}clone(){let J=[];for(let Z=0;Z<this.tracks.length;Z++)J.push(this.tracks[Z].clone());let Q=new this.constructor(this.name,this.duration,J,this.blendMode);return Q.userData=JSON.parse(JSON.stringify(this.userData)),Q}toJSON(){return this.constructor.toJSON(this)}}function Lq(J){switch(J.toLowerCase()){case"scalar":case"double":case"float":case"number":case"integer":return m7;case"vector":case"vector2":case"vector3":case"vector4":return EZ;case"color":return NZ;case"quaternion":return l7;case"bool":case"boolean":return f8;case"string":return y8}throw Error("THREE.KeyframeTrack: Unsupported typeName: "+J)}function Bq(J){if(J.type===void 0)throw Error("THREE.KeyframeTrack: track type undefined, can not parse");let Q=Lq(J.type);if(J.times===void 0){let $=[],W=[];HN(J.keys,$,W,"value"),J.times=$,J.values=W}let Z;if(Q.parse!==void 0)Z=Q.parse(J);else Z=new Q(J.name,J.times,J.values,J.interpolation);if(R7(J.settings))Z.settings={inTangents:a9(J.settings.inTangents,Float32Array),outTangents:a9(J.settings.outTangents,Float32Array)};return Z}var r9={enabled:!1,files:{},add:function(J,Q){if(this.enabled===!1)return;if(N5(J))return;this.files[J]=Q},get:function(J){if(this.enabled===!1)return;if(N5(J))return;return this.files[J]},remove:function(J){delete this.files[J]},clear:function(){this.files={}}};function N5(J){try{let Q=J.slice(J.indexOf(":")+1);return new URL(Q).protocol==="blob:"}catch(Q){return!1}}class FZ{constructor(J,Q,Z){let $=this,W=!1,K=0,H=0,X=void 0,Y=[];this.onStart=void 0,this.onLoad=J,this.onProgress=Q,this.onError=Z,this._abortController=null,this.itemStart=function(U){if(H++,W===!1){if($.onStart!==void 0)$.onStart(U,K,H)}W=!0},this.itemEnd=function(U){if(K++,$.onProgress!==void 0)$.onProgress(U,K,H);if(K===H){if(W=!1,$.onLoad!==void 0)$.onLoad()}},this.itemError=function(U){if($.onError!==void 0)$.onError(U)},this.resolveURL=function(U){if(U=U.normalize("NFC"),X)return X(U);return U},this.setURLModifier=function(U){return X=U,this},this.addHandler=function(U,E){return Y.push(U,E),this},this.removeHandler=function(U){let E=Y.indexOf(U);if(E!==-1)Y.splice(E,2);return this},this.getHandler=function(U){for(let E=0,G=Y.length;E<G;E+=2){let N=Y[E],F=Y[E+1];if(N.global)N.lastIndex=0;if(N.test(U))return F}return null},this.abort=function(){return this.abortController.abort(),this._abortController=null,this}}get abortController(){if(!this._abortController)this._abortController=new AbortController;return this._abortController}}var sX=new FZ;class U9{constructor(J){if(this.manager=J!==void 0?J:sX,this.crossOrigin="anonymous",this.withCredentials=!1,this.path="",this.resourcePath="",this.requestHeader={},this.priority="auto",this.cache="default",typeof __THREE_DEVTOOLS__<"u")__THREE_DEVTOOLS__.dispatchEvent(new CustomEvent("observe",{detail:this}))}load(){}loadAsync(J,Q){let Z=this;return new Promise(function($,W){Z.load(J,$,Q,W)})}parse(){}setCrossOrigin(J){return this.crossOrigin=J,this}setWithCredentials(J){return this.withCredentials=J,this}setPath(J){return this.path=J,this}setResourcePath(J){return this.resourcePath=J,this}setRequestHeader(J){return this.requestHeader=J,this}setPriority(J){return this.priority=J,this}setCache(J){return this.cache=J,this}abort(){return this}}U9.DEFAULT_MATERIAL_NAME="__DEFAULT";var A8={};class YN extends Error{constructor(J,Q){super(J);this.response=Q}}class t9 extends U9{constructor(J){super(J);this.mimeType="",this.responseType="",this._abortController=new AbortController}load(J,Q,Z,$){if(J===void 0)J="";if(this.path!==void 0)J=this.path+J;J=this.manager.resolveURL(J);let W=r9.get(`file:${J}`);if(W!==void 0){this.manager.itemStart(J),setTimeout(()=>{if(Q)Q(W);this.manager.itemEnd(J)},0);return}if(A8[J]!==void 0){A8[J].push({onLoad:Q,onProgress:Z,onError:$});return}A8[J]=[],A8[J].push({onLoad:Q,onProgress:Z,onError:$});let K=new Request(J,{headers:new Headers(this.requestHeader),credentials:this.withCredentials?"include":"same-origin",priority:this.priority,cache:this.cache,signal:typeof AbortSignal.any==="function"?AbortSignal.any([this._abortController.signal,this.manager.abortController.signal]):this._abortController.signal}),H=this.mimeType,X=this.responseType;fetch(K).then((Y)=>{if(Y.status===200||Y.status===0){if(Y.status===0)k0("FileLoader: HTTP Status 0 received.");if(typeof ReadableStream>"u"||Y.body===void 0||Y.body.getReader===void 0)return Y;let U=A8[J],E=Y.body.getReader(),G=Y.headers.get("X-File-Size")||Y.headers.get("Content-Length"),N=G?parseInt(G):0,F=N!==0,q=0,R=new ReadableStream({start(O){D();function D(){E.read().then(({done:V,value:L})=>{if(V)O.close();else{q+=L.byteLength;let B=new ProgressEvent("progress",{lengthComputable:F,loaded:q,total:N});for(let _=0,k=U.length;_<k;_++){let M=U[_];if(M.onProgress)M.onProgress(B)}O.enqueue(L),D()}},(V)=>{O.error(V)})}}});return new Response(R)}else throw new YN(`fetch for "${Y.url}" responded with ${Y.status}: ${Y.statusText}`,Y)}).then((Y)=>{switch(X){case"arraybuffer":return Y.arrayBuffer();case"blob":return Y.blob();case"document":return Y.text().then((U)=>{return new DOMParser().parseFromString(U,H)});case"json":return Y.json();default:if(H==="")return Y.text();else{let E=/charset="?([^;"\s]*)"?/i.exec(H),G=E&&E[1]?E[1].toLowerCase():void 0,N=new TextDecoder(G);return Y.arrayBuffer().then((F)=>N.decode(F))}}}).then((Y)=>{r9.add(`file:${J}`,Y);let U=A8[J];delete A8[J];for(let E=0,G=U.length;E<G;E++){let N=U[E];if(N.onLoad)N.onLoad(Y)}}).catch((Y)=>{let U=A8[J];if(U===void 0)throw this.manager.itemError(J),Y;delete A8[J];for(let E=0,G=U.length;E<G;E++){let N=U[E];if(N.onError)N.onError(Y)}this.manager.itemError(J)}).finally(()=>{this.manager.itemEnd(J)}),this.manager.itemStart(J)}setResponseType(J){return this.responseType=J,this}setMimeType(J){return this.mimeType=J,this}abort(){return this._abortController.abort(),this._abortController=new AbortController,this}}class iX extends U9{constructor(J){super(J)}load(J,Q,Z,$){let W=this,K=new t9(this.manager);K.setPriority(this.priority),K.setCache(this.cache),K.setPath(this.path),K.setRequestHeader(this.requestHeader),K.setWithCredentials(this.withCredentials),K.load(J,function(H){try{Q(W.parse(JSON.parse(H)))}catch(X){if($)$(X);else m0(X);W.manager.itemError(J)}},Z,$)}parse(J){let Q=[];for(let Z=0;Z<J.length;Z++){let $=b6.parse(J[Z]);Q.push($)}return Q}}class oX extends U9{constructor(J){super(J)}load(J,Q,Z,$){let W=this,K=[],H=new b7,X=new t9(this.manager);X.setPriority(this.priority),X.setCache(this.cache),X.setPath(this.path),X.setResponseType("arraybuffer"),X.setRequestHeader(this.requestHeader),X.setWithCredentials(W.withCredentials);let Y=0;function U(E){X.load(J[E],function(G){let N=W.parse(G,!0);if(K[E]={width:N.width,height:N.height,format:N.format,mipmaps:N.mipmaps},Y+=1,Y===6){if(N.mipmapCount===1)H.minFilter=1006;if(H.image=K,H.format=N.format,H.needsUpdate=!0,Q)Q(H)}},Z,$)}if(Array.isArray(J))for(let E=0,G=J.length;E<G;++E)U(E);else X.load(J,function(E){let G=W.parse(E,!0);if(G.isCubemap){let N=G.mipmaps.length/G.mipmapCount;for(let F=0;F<N;F++){K[F]={mipmaps:[]};for(let q=0;q<G.mipmapCount;q++)K[F].mipmaps.push(G.mipmaps[F*G.mipmapCount+q]),K[F].format=G.format,K[F].width=G.width,K[F].height=G.height}H.image=K}else H.image.width=G.width,H.image.height=G.height,H.mipmaps=G.mipmaps;if(G.mipmapCount===1)H.minFilter=1006;if(H.format=G.format,H.needsUpdate=!0,Q)Q(H)},Z,$);return H}}var E7=new WeakMap;class h6 extends U9{constructor(J){super(J)}load(J,Q,Z,$){if(this.path!==void 0)J=this.path+J;J=this.manager.resolveURL(J);let W=this,K=r9.get(`image:${J}`);if(K!==void 0){if(K.complete===!0)W.manager.itemStart(J),setTimeout(function(){if(Q)Q(K);W.manager.itemEnd(J)},0);else{let E=E7.get(K);if(E===void 0)E=[],E7.set(K,E);E.push({onLoad:Q,onError:$})}return K}let H=L7("img");function X(){if(U(),Q)Q(this);let E=E7.get(this)||[];for(let G=0;G<E.length;G++){let N=E[G];if(N.onLoad)N.onLoad(this)}E7.delete(this),W.manager.itemEnd(J)}function Y(E){if(U(),$)$(E);r9.remove(`image:${J}`);let G=E7.get(this)||[];for(let N=0;N<G.length;N++){let F=G[N];if(F.onError)F.onError(E)}E7.delete(this),W.manager.itemError(J),W.manager.itemEnd(J)}function U(){H.removeEventListener("load",X,!1),H.removeEventListener("error",Y,!1)}if(H.addEventListener("load",X,!1),H.addEventListener("error",Y,!1),J.slice(0,5)!=="data:"){if(this.crossOrigin!==void 0)H.crossOrigin=this.crossOrigin}return r9.add(`image:${J}`,H),W.manager.itemStart(J),H.fetchPriority=this.priority,H.src=J,H}}class aX extends U9{constructor(J){super(J)}load(J,Q,Z,$){let W=new d6;W.colorSpace="srgb";let K=new h6(this.manager);K.setPriority(this.priority),K.setCache(this.cache),K.setCrossOrigin(this.crossOrigin),K.setPath(this.path);let H=0;function X(Y){K.load(J[Y],function(U){if(W.images[Y]=U,H++,H===6){if(W.needsUpdate=!0,Q)Q(W)}},void 0,$)}for(let Y=0;Y<J.length;++Y)X(Y);return W}}class rX extends U9{constructor(J){super(J)}load(J,Q,Z,$){let W=this,K=new X9,H=new t9(this.manager);return H.setPriority(this.priority),H.setCache(this.cache),H.setResponseType("arraybuffer"),H.setRequestHeader(this.requestHeader),H.setPath(this.path),H.setWithCredentials(W.withCredentials),H.load(J,function(X){let Y;try{Y=W.parse(X)}catch(U){if($!==void 0)$(U);else m0(U);return}if(W._applyTexData(K,Y),Q)Q(K,Y)},Z,$),K}createDataTexture(J){let Q=new X9;return this._applyTexData(Q,this.parse(J)),Q}_applyTexData(J,Q){if(Q.image!==void 0)J.image=Q.image;else if(Q.data!==void 0)J.image.width=Q.width,J.image.height=Q.height,J.image.data=Q.data;if(J.wrapS=Q.wrapS!==void 0?Q.wrapS:1001,J.wrapT=Q.wrapT!==void 0?Q.wrapT:1001,J.magFilter=Q.magFilter!==void 0?Q.magFilter:1006,J.minFilter=Q.minFilter!==void 0?Q.minFilter:1006,J.anisotropy=Q.anisotropy!==void 0?Q.anisotropy:1,Q.colorSpace!==void 0)J.colorSpace=Q.colorSpace;if(Q.flipY!==void 0)J.flipY=Q.flipY;if(Q.format!==void 0)J.format=Q.format;if(Q.type!==void 0)J.type=Q.type;if(Q.mipmaps!==void 0)J.mipmaps=Q.mipmaps,J.minFilter=1008;if(Q.mipmapCount===1)J.minFilter=1006;if(Q.generateMipmaps!==void 0)J.generateMipmaps=Q.generateMipmaps;J.needsUpdate=!0}}class qZ extends U9{constructor(J){super(J)}load(J,Q,Z,$){let W=new wJ,K=new h6(this.manager);return K.setPriority(this.priority),K.setCache(this.cache),K.setCrossOrigin(this.crossOrigin),K.setPath(this.path),K.load(J,function(H){if(W.image=H,W.needsUpdate=!0,Q!==void 0)Q(W)},Z,$),W}}class O8 extends BJ{static registerNode(J){this.prototype._lightNode=J}constructor(J,Q=1){super();this.isLight=!0,this.type="Light",this.color=new S0(J),this.intensity=Q}copy(J,Q){return super.copy(J,Q),this.color.copy(J.color),this.intensity=J.intensity,this}toJSON(J){let Q=super.toJSON(J);return Q.object.color=this.color.getHex(),Q.object.intensity=this.intensity,Q}}class UK extends O8{constructor(J,Q,Z){super(J,Z);this.isHemisphereLight=!0,this.type="HemisphereLight",this.position.copy(BJ.DEFAULT_UP),this.updateMatrix(),this.groundColor=new S0(Q)}copy(J,Q){return super.copy(J,Q),this.groundColor.copy(J.groundColor),this}toJSON(J){let Q=super.toJSON(J);return Q.object.groundColor=this.groundColor.getHex(),Q}}var RH=new u0,E5=new C,F5=new C;class d7{constructor(J){this.camera=J,this.intensity=1,this.bias=0,this.biasNode=null,this.filterNode=null,this.shadowNode=null,this.normalBias=0,this.radius=1,this.blurSamples=8,this.mapSize=new J0(512,512),this.mapType=1009,this.map=null,this.mapPass=null,this.matrix=new u0,this.autoUpdate=!0,this.needsUpdate=!1,this._frustum=new T8,this._frameExtents=new J0(1,1),this._viewportCount=1,this._viewports=[new HJ(0,0,1,1)]}getViewportCount(){return this._viewportCount}getCamera(){return this.camera}getFrustum(){return this._frustum}updateMatrices(J){let Q=this.camera;E5.setFromMatrixPosition(J.matrixWorld),Q.position.copy(E5),F5.setFromMatrixPosition(J.target.matrixWorld),Q.lookAt(F5),Q.updateMatrixWorld(),this._updateMatrix(Q,this.matrix,this._frustum)}_updateMatrix(J,Q,Z,$){RH.multiplyMatrices(J.projectionMatrix,J.matrixWorldInverse),Z.setFromProjectionMatrix(RH,J.coordinateSystem,J.reversedDepth);let W=this._frameExtents,K=$?$.z/W.x:1,H=$?$.w/W.y:1,X=$?$.x/W.x:0,Y=$?$.y/W.y:0;if(J.coordinateSystem===2001||J.reversedDepth)Q.set(0.5*K,0,0,0.5*K+X,0,0.5*H,0,0.5*H+Y,0,0,1,0,0,0,0,1);else Q.set(0.5*K,0,0,0.5*K+X,0,0.5*H,0,0.5*H+Y,0,0,0.5,0.5,0,0,0,1);Q.multiply(RH)}getViewport(J){return this._viewports[J]}getFrameExtents(){return this._frameExtents}dispose(){if(this.map)this.map.dispose();if(this.mapPass)this.mapPass.dispose()}copy(J){return this.camera=J.camera.clone(),this.intensity=J.intensity,this.bias=J.bias,this.radius=J.radius,this.autoUpdate=J.autoUpdate,this.needsUpdate=J.needsUpdate,this.normalBias=J.normalBias,this.blurSamples=J.blurSamples,this.mapSize.copy(J.mapSize),this.mapType=J.mapType,this.biasNode=J.biasNode,this.filterNode=J.filterNode,this}clone(){return new this.constructor().copy(this)}toJSON(){let J={};return J.intensity=this.intensity,J.bias=this.bias,J.normalBias=this.normalBias,J.radius=this.radius,J.autoUpdate=this.autoUpdate,J.blurSamples=this.blurSamples,J.mapSize=this.mapSize.toArray(),J.mapType=this.mapType,J.camera=this.camera.toJSON(!1).object,delete J.camera.matrix,J}}var L$=new C,B$=new jJ,E8=new C;class u7 extends BJ{constructor(){super();this.isCamera=!0,this.type="Camera",this.matrixWorldInverse=new u0,this.projectionMatrix=new u0,this.projectionMatrixInverse=new u0,this.coordinateSystem=2000,this._reversedDepth=!1}get reversedDepth(){return this._reversedDepth}copy(J,Q){return super.copy(J,Q),this.matrixWorldInverse.copy(J.matrixWorldInverse),this.projectionMatrix.copy(J.projectionMatrix),this.projectionMatrixInverse.copy(J.projectionMatrixInverse),this.coordinateSystem=J.coordinateSystem,this}getWorldDirection(J){return super.getWorldDirection(J).negate()}updateMatrixWorld(J){if(super.updateMatrixWorld(J),this.matrixWorld.decompose(L$,B$,E8),E8.x===1&&E8.y===1&&E8.z===1)this.matrixWorldInverse.copy(this.matrixWorld).invert();else this.matrixWorldInverse.compose(L$,B$,E8.set(1,1,1)).invert()}updateWorldMatrix(J,Q,Z=!1){let $=super.updateWorldMatrix(J,Q,Z);if(this.matrixWorld.decompose(L$,B$,E8),E8.x===1&&E8.y===1&&E8.z===1)this.matrixWorldInverse.copy(this.matrixWorld).invert();else this.matrixWorldInverse.compose(L$,B$,E8.set(1,1,1)).invert();return $}clone(){return new this.constructor().copy(this)}}var i8=new C,q5=new J0,D5=new J0;class pJ extends u7{constructor(J=50,Q=1,Z=0.1,$=2000){super();this.isPerspectiveCamera=!0,this.type="PerspectiveCamera",this.fov=J,this.zoom=1,this.near=Z,this.far=$,this.focus=10,this.aspect=Q,this.view=null,this.filmGauge=35,this.filmOffset=0,this.updateProjectionMatrix()}copy(J,Q){return super.copy(J,Q),this.fov=J.fov,this.zoom=J.zoom,this.near=J.near,this.far=J.far,this.focus=J.focus,this.aspect=J.aspect,this.view=J.view===null?null:Object.assign({},J.view),this.filmGauge=J.filmGauge,this.filmOffset=J.filmOffset,this}setFocalLength(J){let Q=0.5*this.getFilmHeight()/J;this.fov=v6*2*Math.atan(Q),this.updateProjectionMatrix()}getFocalLength(){let J=Math.tan(j6*0.5*this.fov);return 0.5*this.getFilmHeight()/J}getEffectiveFOV(){return v6*2*Math.atan(Math.tan(j6*0.5*this.fov)/this.zoom)}getFilmWidth(){return this.filmGauge*Math.min(this.aspect,1)}getFilmHeight(){return this.filmGauge/Math.max(this.aspect,1)}getViewBounds(J,Q,Z){i8.set(-1,-1,0.5).applyMatrix4(this.projectionMatrixInverse),Q.set(i8.x,i8.y).multiplyScalar(-J/i8.z),i8.set(1,1,0.5).applyMatrix4(this.projectionMatrixInverse),Z.set(i8.x,i8.y).multiplyScalar(-J/i8.z)}getViewSize(J,Q){return this.getViewBounds(J,q5,D5),Q.subVectors(D5,q5)}setViewOffset(J,Q,Z,$,W,K){if(this.aspect=J/Q,this.view===null)this.view={enabled:!0,fullWidth:1,fullHeight:1,offsetX:0,offsetY:0,width:1,height:1};this.view.enabled=!0,this.view.fullWidth=J,this.view.fullHeight=Q,this.view.offsetX=Z,this.view.offsetY=$,this.view.width=W,this.view.height=K,this.updateProjectionMatrix()}clearViewOffset(){if(this.view!==null)this.view.enabled=!1;this.updateProjectionMatrix()}updateProjectionMatrix(){let J=this.near,Q=J*Math.tan(j6*0.5*this.fov)/this.zoom,Z=2*Q,$=this.aspect*Z,W=-0.5*$,K=this.view;if(this.view!==null&&this.view.enabled){let{fullWidth:X,fullHeight:Y}=K;W+=K.offsetX*$/X,Q-=K.offsetY*Z/Y,$*=K.width/X,Z*=K.height/Y}let H=this.filmOffset;if(H!==0)W+=J*H/this.getFilmWidth();this.projectionMatrix.makePerspective(W,W+$,Q,Q-Z,J,this.far,this.coordinateSystem,this.reversedDepth),this.projectionMatrixInverse.copy(this.projectionMatrix).invert()}toJSON(J){let Q=super.toJSON(J);if(Q.object.fov=this.fov,Q.object.zoom=this.zoom,Q.object.near=this.near,Q.object.far=this.far,Q.object.focus=this.focus,Q.object.aspect=this.aspect,this.view!==null)Q.object.view=Object.assign({},this.view);return Q.object.filmGauge=this.filmGauge,Q.object.filmOffset=this.filmOffset,Q}}class UN extends d7{constructor(){super(new pJ(50,1,0.5,500));this.isSpotLightShadow=!0,this.focus=1,this.aspect=1}updateMatrices(J){let Q=this.camera,Z=v6*2*J.angle*this.focus,$=this.mapSize.width/this.mapSize.height*this.aspect,W=J.distance||Q.far;if(Z!==Q.fov||$!==Q.aspect||W!==Q.far)Q.fov=Z,Q.aspect=$,Q.far=W,Q.updateProjectionMatrix();super.updateMatrices(J)}copy(J){return super.copy(J),this.focus=J.focus,this.aspect=J.aspect,this}toJSON(){let J=super.toJSON();return J.focus=this.focus,J.aspect=this.aspect,J}}class GK extends O8{constructor(J,Q,Z=0,$=Math.PI/3,W=0,K=2){super(J,Q);this.isSpotLight=!0,this.type="SpotLight",this.position.copy(BJ.DEFAULT_UP),this.updateMatrix(),this.target=new BJ,this.distance=Z,this.angle=$,this.penumbra=W,this.decay=K,this.map=null,this.shadow=new UN}get power(){return this.intensity*Math.PI}set power(J){this.intensity=J/Math.PI}dispose(){super.dispose(),this.shadow.dispose()}copy(J,Q){return super.copy(J,Q),this.distance=J.distance,this.angle=J.angle,this.penumbra=J.penumbra,this.decay=J.decay,this.target=J.target.clone(),this.map=J.map,this.shadow=J.shadow.clone(),this}toJSON(J){let Q=super.toJSON(J);if(Q.object.distance=this.distance,Q.object.angle=this.angle,Q.object.decay=this.decay,Q.object.penumbra=this.penumbra,Q.object.target=this.target.uuid,this.map&&this.map.isTexture)Q.object.map=this.map.toJSON(J).uuid;return Q.object.shadow=this.shadow.toJSON(),Q}}class GN extends d7{constructor(){super(new pJ(90,1,0.5,500));this.isPointLightShadow=!0}}class NK extends O8{constructor(J,Q,Z=0,$=2){super(J,Q);this.isPointLight=!0,this.type="PointLight",this.distance=Z,this.decay=$,this.shadow=new GN}get power(){return this.intensity*4*Math.PI}set power(J){this.intensity=J/(4*Math.PI)}dispose(){super.dispose(),this.shadow.dispose()}copy(J,Q){return super.copy(J,Q),this.distance=J.distance,this.decay=J.decay,this.shadow=J.shadow.clone(),this}toJSON(J){let Q=super.toJSON(J);return Q.object.distance=this.distance,Q.object.decay=this.decay,Q.object.shadow=this.shadow.toJSON(),Q}}class M8 extends u7{constructor(J=-1,Q=1,Z=1,$=-1,W=0.1,K=2000){super();this.isOrthographicCamera=!0,this.type="OrthographicCamera",this.zoom=1,this.view=null,this.left=J,this.right=Q,this.top=Z,this.bottom=$,this.near=W,this.far=K,this.updateProjectionMatrix()}copy(J,Q){return super.copy(J,Q),this.left=J.left,this.right=J.right,this.top=J.top,this.bottom=J.bottom,this.near=J.near,this.far=J.far,this.zoom=J.zoom,this.view=J.view===null?null:Object.assign({},J.view),this}setViewOffset(J,Q,Z,$,W,K){if(this.view===null)this.view={enabled:!0,fullWidth:1,fullHeight:1,offsetX:0,offsetY:0,width:1,height:1};this.view.enabled=!0,this.view.fullWidth=J,this.view.fullHeight=Q,this.view.offsetX=Z,this.view.offsetY=$,this.view.width=W,this.view.height=K,this.updateProjectionMatrix()}clearViewOffset(){if(this.view!==null)this.view.enabled=!1;this.updateProjectionMatrix()}updateProjectionMatrix(){let J=(this.right-this.left)/(2*this.zoom),Q=(this.top-this.bottom)/(2*this.zoom),Z=(this.right+this.left)/2,$=(this.top+this.bottom)/2,W=Z-J,K=Z+J,H=$+Q,X=$-Q;if(this.view!==null&&this.view.enabled){let Y=(this.right-this.left)/this.view.fullWidth/this.zoom,U=(this.top-this.bottom)/this.view.fullHeight/this.zoom;W+=Y*this.view.offsetX,K=W+Y*this.view.width,H-=U*this.view.offsetY,X=H-U*this.view.height}this.projectionMatrix.makeOrthographic(W,K,H,X,this.near,this.far,this.coordinateSystem,this.reversedDepth),this.projectionMatrixInverse.copy(this.projectionMatrix).invert()}toJSON(J){let Q=super.toJSON(J);if(Q.object.zoom=this.zoom,Q.object.left=this.left,Q.object.right=this.right,Q.object.top=this.top,Q.object.bottom=this.bottom,Q.object.near=this.near,Q.object.far=this.far,this.view!==null)Q.object.view=Object.assign({},this.view);return Q}}class NN extends d7{constructor(){super(new M8(-5,5,5,-5,0.5,500));this.isDirectionalLightShadow=!0}}class EK extends O8{constructor(J,Q){super(J,Q);this.isDirectionalLight=!0,this.type="DirectionalLight",this.position.copy(BJ.DEFAULT_UP),this.updateMatrix(),this.target=new BJ,this.shadow=new NN}dispose(){super.dispose(),this.shadow.dispose()}copy(J,Q){return super.copy(J,Q),this.target=J.target.clone(),this.shadow=J.shadow.clone(),this}toJSON(J){let Q=super.toJSON(J);return Q.object.shadow=this.shadow.toJSON(),Q.object.target=this.target.uuid,Q}}class FK extends O8{constructor(J,Q){super(J,Q);this.isAmbientLight=!0,this.type="AmbientLight"}}class qK extends O8{constructor(J,Q,Z=10,$=10){super(J,Q);this.isRectAreaLight=!0,this.type="RectAreaLight",this.width=Z,this.height=$}get power(){return this.intensity*this.width*this.height*Math.PI}set power(J){this.intensity=J/(this.width*this.height*Math.PI)}copy(J,Q){return super.copy(J,Q),this.width=J.width,this.height=J.height,this}toJSON(J){let Q=super.toJSON(J);return Q.object.width=this.width,Q.object.height=this.height,Q}}class DZ{constructor(){this.isSphericalHarmonics3=!0,this.coefficients=[];for(let J=0;J<9;J++)this.coefficients.push(new C)}set(J){for(let Q=0;Q<9;Q++)this.coefficients[Q].copy(J[Q]);return this}zero(){for(let J=0;J<9;J++)this.coefficients[J].set(0,0,0);return this}getAt(J,Q){let{x:Z,y:$,z:W}=J,K=this.coefficients;return Q.copy(K[0]).multiplyScalar(0.282095),Q.addScaledVector(K[1],0.488603*$),Q.addScaledVector(K[2],0.488603*W),Q.addScaledVector(K[3],0.488603*Z),Q.addScaledVector(K[4],1.092548*(Z*$)),Q.addScaledVector(K[5],1.092548*($*W)),Q.addScaledVector(K[6],0.315392*(3*W*W-1)),Q.addScaledVector(K[7],1.092548*(Z*W)),Q.addScaledVector(K[8],0.546274*(Z*Z-$*$)),Q}getIrradianceAt(J,Q){let{x:Z,y:$,z:W}=J,K=this.coefficients;return Q.copy(K[0]).multiplyScalar(0.886227),Q.addScaledVector(K[1],1.023328*$),Q.addScaledVector(K[2],1.023328*W),Q.addScaledVector(K[3],1.023328*Z),Q.addScaledVector(K[4],0.858086*Z*$),Q.addScaledVector(K[5],0.858086*$*W),Q.addScaledVector(K[6],0.743125*W*W-0.247708),Q.addScaledVector(K[7],0.858086*Z*W),Q.addScaledVector(K[8],0.429043*(Z*Z-$*$)),Q}add(J){for(let Q=0;Q<9;Q++)this.coefficients[Q].add(J.coefficients[Q]);return this}addScaledSH(J,Q){for(let Z=0;Z<9;Z++)this.coefficients[Z].addScaledVector(J.coefficients[Z],Q);return this}scale(J){for(let Q=0;Q<9;Q++)this.coefficients[Q].multiplyScalar(J);return this}lerp(J,Q){for(let Z=0;Z<9;Z++)this.coefficients[Z].lerp(J.coefficients[Z],Q);return this}equals(J){for(let Q=0;Q<9;Q++)if(!this.coefficients[Q].equals(J.coefficients[Q]))return!1;return!0}copy(J){return this.set(J.coefficients)}clone(){return new this.constructor().copy(this)}fromArray(J,Q=0){let Z=this.coefficients;for(let $=0;$<9;$++)Z[$].fromArray(J,Q+$*3);return this}toArray(J=[],Q=0){let Z=this.coefficients;for(let $=0;$<9;$++)Z[$].toArray(J,Q+$*3);return J}static getBasisAt(J,Q){let{x:Z,y:$,z:W}=J;Q[0]=0.282095,Q[1]=0.488603*$,Q[2]=0.488603*W,Q[3]=0.488603*Z,Q[4]=1.092548*Z*$,Q[5]=1.092548*$*W,Q[6]=0.315392*(3*W*W-1),Q[7]=1.092548*Z*W,Q[8]=0.546274*(Z*Z-$*$)}}class DK extends O8{constructor(J=new DZ,Q=1){super(void 0,Q);tJ('LightProbe: "LightProbe" has been removed. Use "LightProbeGrid" or "Scene.environment" instead.'),this.isLightProbe=!0,this.type="LightProbe",this.sh=J}copy(J,Q){return super.copy(J,Q),this.sh.copy(J.sh),this}toJSON(J){let Q=super.toJSON(J);return Q.object.sh=this.sh.toArray(),Q}}var O5={};class OZ extends U9{constructor(J){super(J);this.textures={}}load(J,Q,Z,$){let W=this,K=new t9(W.manager);K.setPriority(W.priority),K.setCache(W.cache),K.setPath(W.path),K.setRequestHeader(W.requestHeader),K.setWithCredentials(W.withCredentials),K.load(J,function(H){try{Q(W.parse(JSON.parse(H)))}catch(X){if($)$(X);else m0(X);W.manager.itemError(J)}},Z,$)}parse(J){let Q=this.createMaterialFromType(J.type);return Q.fromJSON(J,this.textures),Q}setTextures(J){return this.textures=J,this}createMaterialFromType(J){return OZ.createMaterialFromType(J)}static createMaterialFromType(J){let Z={ShadowMaterial:rW,SpriteMaterial:xQ,RawShaderMaterial:HZ,ShaderMaterial:rJ,PointsMaterial:mQ,MeshPhysicalMaterial:tW,MeshStandardMaterial:XZ,MeshPhongMaterial:eW,MeshToonMaterial:JK,MeshNormalMaterial:QK,MeshLambertMaterial:ZK,MeshDepthMaterial:YZ,MeshDistanceMaterial:UZ,MeshBasicMaterial:S8,MeshMatcapMaterial:$K,LineDashedMaterial:WK,LineBasicMaterial:Q9,Material:cJ,...O5}[J],$;if(Z===void 0)tJ(`MaterialLoader: Unknown material type "${J}". Use .registerMaterial() before starting the deserialization process.`),$=new cJ;else $=new Z;return $}static registerMaterial(J,Q){O5[J]=Q}}class BQ{static extractUrlBase(J){let Q=J.lastIndexOf("/");if(Q===-1)return"./";return J.slice(0,Q+1)}static resolveURL(J,Q){if(typeof J!=="string"||J==="")return"";if(/^https?:\/\//i.test(Q)&&/^\//.test(J))Q=Q.replace(/(^https?:\/\/[^\/]+).*/i,"$1");if(/^(https?:)?\/\//i.test(J))return J;if(/^data:.*,.*$/i.test(J))return J;if(/^blob:.*$/i.test(J))return J;return Q+J}}class R8 extends i0{constructor(){super();this.isInstancedBufferGeometry=!0,this.type="InstancedBufferGeometry",this.instanceCount=1/0}copy(J){return super.copy(J),this.instanceCount=J.instanceCount,this}toJSON(){let J=super.toJSON();return J.instanceCount=this.instanceCount,J.isInstancedBufferGeometry=!0,J}}class OK extends f7{constructor(J,Q,Z=1){super(J,Q);this.isInstancedInterleavedBuffer=!0,this.meshPerAttribute=Z}copy(J){return super.copy(J),this.meshPerAttribute=J.meshPerAttribute,this}clone(J){let Q=super.clone(J);return Q.meshPerAttribute=this.meshPerAttribute,Q}toJSON(J){let Q=super.toJSON(J);return Q.isInstancedInterleavedBuffer=!0,Q.meshPerAttribute=this.meshPerAttribute,Q}}class MK extends U9{constructor(J){super(J)}load(J,Q,Z,$){let W=this,K=new t9(W.manager);K.setPriority(W.priority),K.setCache(W.cache),K.setPath(W.path),K.setRequestHeader(W.requestHeader),K.setWithCredentials(W.withCredentials),K.load(J,function(H){try{Q(W.parse(JSON.parse(H)))}catch(X){if($)$(X);else m0(X);W.manager.itemError(J)}},Z,$)}parse(J){let Q={},Z={};function $(N,F){if(Q[F]!==void 0)return Q[F];let R=N.interleavedBuffers[F],O=W(N,R.buffer),D=M7(R.type,O),V;if(R.isInstancedInterleavedBuffer)V=new OK(D,R.stride,R.meshPerAttribute);else V=new f7(D,R.stride);if(V.uuid=R.uuid,R.usage!==void 0)V.setUsage(R.usage);return Q[F]=V,V}function W(N,F){if(Z[F]!==void 0)return Z[F];let R=N.arrayBuffers[F],O=new Uint32Array(R).buffer;return Z[F]=O,O}let K=J.isInstancedBufferGeometry?new R8:new i0;if(J.isInstancedBufferGeometry&&typeof J.instanceCount==="number")K.instanceCount=J.instanceCount;let H=J.data.index;if(H!==void 0){let N=M7(H.type,H.array);K.setIndex(new EJ(N,1))}let X=J.data.attributes;for(let N in X){let F=X[N],q;if(F.isInterleavedBufferAttribute){let R=$(J.data,F.data);q=new r8(R,F.itemSize,F.offset,F.normalized)}else{let R=M7(F.type,F.array);if(F.isInstancedBufferAttribute)q=new L9(R,F.itemSize,F.normalized,F.meshPerAttribute);else q=new EJ(R,F.itemSize,F.normalized)}if(F.name!==void 0)q.name=F.name;if(F.usage!==void 0)q.setUsage(F.usage);if(F.gpuType!==void 0)q.gpuType=F.gpuType;K.setAttribute(N,q)}let Y=J.data.morphAttributes;if(Y)for(let N in Y){let F=Y[N],q=[];for(let R=0,O=F.length;R<O;R++){let D=F[R],V;if(D.isInterleavedBufferAttribute){let L=$(J.data,D.data);V=new r8(L,D.itemSize,D.offset,D.normalized)}else{let L=M7(D.type,D.array);V=new EJ(L,D.itemSize,D.normalized)}if(D.name!==void 0)V.name=D.name;if(D.usage!==void 0)V.setUsage(D.usage);if(D.gpuType!==void 0)V.gpuType=D.gpuType;q.push(V)}K.morphAttributes[N]=q}if(J.data.morphTargetsRelative)K.morphTargetsRelative=!0;let E=J.data.groups||J.data.drawcalls||J.data.offsets;if(E!==void 0)for(let N=0,F=E.length;N!==F;++N){let q=E[N],R=q.count===null?1/0:q.count;K.addGroup(q.start,R,q.materialIndex)}let G=J.data.boundingSphere;if(G!==void 0)K.boundingSphere=new mJ().fromJSON(G);if(J.name)K.name=J.name;if(J.userData)K.userData=J.userData;return K}}var VH={};class tX extends U9{constructor(J){super(J)}load(J,Q,Z,$){let W=this,K=this.path===""?BQ.extractUrlBase(J):this.path;this.resourcePath=this.resourcePath||K;let H=new t9(this.manager);H.setPriority(this.priority),H.setCache(this.cache),H.setPath(this.path),H.setRequestHeader(this.requestHeader),H.setWithCredentials(this.withCredentials),H.load(J,function(X){let Y=null;try{Y=JSON.parse(X)}catch(E){if($!==void 0)$(E);m0("ObjectLoader: Can't parse "+J+".",E.message);return}let U=Y.metadata;if(U===void 0||U.type===void 0||U.type.toLowerCase()==="geometry"){if($!==void 0)$(Error("THREE.ObjectLoader: Can't load "+J));m0("ObjectLoader: Can't load "+J);return}W.parse(Y,Q)},Z,$)}async loadAsync(J,Q){let Z=this,$=this.path===""?BQ.extractUrlBase(J):this.path;this.resourcePath=this.resourcePath||$;let W=new t9(this.manager);W.setPriority(this.priority),W.setCache(this.cache),W.setPath(this.path),W.setRequestHeader(this.requestHeader),W.setWithCredentials(this.withCredentials);let K=await W.loadAsync(J,Q),H;try{H=JSON.parse(K)}catch(Y){throw Error("THREE.ObjectLoader: Can't parse "+J+". "+Y.message)}let X=H.metadata;if(X===void 0||X.type===void 0||X.type.toLowerCase()==="geometry")throw Error("THREE.ObjectLoader: Can't load "+J);return await Z.parseAsync(H)}parse(J,Q){let Z=this.parseAnimations(J.animations),$=this.parseShapes(J.shapes),W=this.parseGeometries(J.geometries,$),K=this.parseImages(J.images,function(){if(Q!==void 0)Q(Y)}),H=this.parseTextures(J.textures,K),X=this.parseMaterials(J.materials,H),Y=this.parseObject(J.object,W,X,H,Z),U=this.parseSkeletons(J.skeletons,Y);if(this.bindSkeletons(Y,U),this.bindLightTargets(Y),Q!==void 0){let E=!1;for(let G in K)if(K[G].data instanceof HTMLImageElement){E=!0;break}if(E===!1)Q(Y)}return Y}async parseAsync(J){let Q=this.parseAnimations(J.animations),Z=this.parseShapes(J.shapes),$=this.parseGeometries(J.geometries,Z),W=await this.parseImagesAsync(J.images),K=this.parseTextures(J.textures,W),H=this.parseMaterials(J.materials,K),X=this.parseObject(J.object,$,H,K,Q),Y=this.parseSkeletons(J.skeletons,X);return this.bindSkeletons(X,Y),this.bindLightTargets(X),X}static registerGeometry(J,Q){VH[J]=Q}parseShapes(J){let Q={};if(J!==void 0)for(let Z=0,$=J.length;Z<$;Z++){let W=new v8().fromJSON(J[Z]);Q[W.uuid]=W}return Q}parseSkeletons(J,Q){let Z={},$={};if(Q.traverse(function(W){if(W.isBone)$[W.uuid]=W}),J!==void 0)for(let W=0,K=J.length;W<K;W++){let H=new gQ().fromJSON(J[W],$);Z[H.uuid]=H}return Z}parseGeometries(J,Q){let Z={};if(J!==void 0){let $=new MK;for(let W=0,K=J.length;W<K;W++){let H,X=J[W];switch(X.type){case"BufferGeometry":case"InstancedBufferGeometry":H=$.parse(X);break;default:if(X.type in X5)H=X5[X.type].fromJSON(X,Q);else if(X.type in VH)H=VH[X.type].fromJSON(X,Q);else k0(`ObjectLoader: Unknown geometry type "${X.type}". Use .registerGeometry() before starting the deserialization process.`)}if(H.uuid=X.uuid,X.name!==void 0)H.name=X.name;if(X.userData!==void 0)H.userData=X.userData;Z[X.uuid]=H}}return Z}parseMaterials(J,Q){let Z={},$={};if(J!==void 0){let W=new OZ;W.setTextures(Q);for(let K=0,H=J.length;K<H;K++){let X=J[K];if(Z[X.uuid]===void 0)Z[X.uuid]=W.parse(X);$[X.uuid]=Z[X.uuid]}}return $}parseAnimations(J){let Q={};if(J!==void 0)for(let Z=0;Z<J.length;Z++){let $=J[Z],W=b6.parse($);Q[W.uuid]=W}return Q}parseImages(J,Q){let Z=this,$={},W;function K(X){return X=Z.manager.resolveURL(X),Z.manager.itemStart(X),W.load(X,function(){Z.manager.itemEnd(X)},void 0,function(){Z.manager.itemError(X),Z.manager.itemEnd(X)})}function H(X){if(typeof X==="string"){let Y=X,U=/^(\/\/)|([a-z]+:(\/\/)?)/i.test(Y)?Y:Z.resourcePath+Y;return K(U)}else if(X.data)return{data:M7(X.type,X.data),width:X.width,height:X.height};else return null}if(J!==void 0&&J.length>0){let X=new FZ(Q);W=new h6(X),W.setPriority(this.priority),W.setCache(this.cache),W.setCrossOrigin(this.crossOrigin);for(let Y=0,U=J.length;Y<U;Y++){let E=J[Y],G=E.url;if(Array.isArray(G)){let N=[];for(let F=0,q=G.length;F<q;F++){let R=G[F],O=H(R);if(O!==null)if(O instanceof HTMLImageElement)N.push(O);else N.push(new X9(O.data,O.width,O.height))}$[E.uuid]=new y9(N)}else{let N=H(E.url);$[E.uuid]=new y9(N)}}}return $}async parseImagesAsync(J){let Q=this,Z={},$;async function W(K){if(typeof K==="string"){let H=K,X=/^(\/\/)|([a-z]+:(\/\/)?)/i.test(H)?H:Q.resourcePath+H;return await $.loadAsync(X)}else if(K.data)return{data:M7(K.type,K.data),width:K.width,height:K.height};else return null}if(J!==void 0&&J.length>0){$=new h6(this.manager),$.setPriority(this.priority),$.setCache(this.cache),$.setCrossOrigin(this.crossOrigin);for(let K=0,H=J.length;K<H;K++){let X=J[K],Y=X.url;if(Array.isArray(Y)){let U=[];for(let E=0,G=Y.length;E<G;E++){let N=Y[E],F=await W(N);if(F!==null)if(F instanceof HTMLImageElement)U.push(F);else U.push(new X9(F.data,F.width,F.height))}Z[X.uuid]=new y9(U)}else{let U=await W(X.url);Z[X.uuid]=new y9(U)}}}return Z}parseTextures(J,Q){function Z(W,K){if(typeof W==="number")return W;return k0("ObjectLoader.parseTexture: Constant should be in numeric form.",W),K[W]}let $={};if(J!==void 0)for(let W=0,K=J.length;W<K;W++){let H=J[W];if(H.image===void 0)k0('ObjectLoader: No "image" specified for',H.uuid);if(Q[H.image]===void 0)k0("ObjectLoader: Undefined image",H.image);let X=Q[H.image],Y=X.data,U;if(Array.isArray(Y)){if(U=new d6,Y.length===6)U.needsUpdate=!0}else{if(Y&&Y.data)U=new X9;else U=new wJ;if(Y)U.needsUpdate=!0}if(U.source=X,U.uuid=H.uuid,H.name!==void 0)U.name=H.name;if(H.mapping!==void 0)U.mapping=Z(H.mapping,Iq);if(H.channel!==void 0)U.channel=H.channel;if(H.offset!==void 0)U.offset.fromArray(H.offset);if(H.repeat!==void 0)U.repeat.fromArray(H.repeat);if(H.center!==void 0)U.center.fromArray(H.center);if(H.rotation!==void 0)U.rotation=H.rotation;if(H.wrap!==void 0)U.wrapS=Z(H.wrap[0],M5),U.wrapT=Z(H.wrap[1],M5);if(H.format!==void 0)U.format=H.format;if(H.internalFormat!==void 0)U.internalFormat=H.internalFormat;if(H.type!==void 0)U.type=H.type;if(H.colorSpace!==void 0)U.colorSpace=H.colorSpace;if(H.minFilter!==void 0)U.minFilter=Z(H.minFilter,R5);if(H.magFilter!==void 0)U.magFilter=Z(H.magFilter,R5);if(H.anisotropy!==void 0)U.anisotropy=H.anisotropy;if(H.flipY!==void 0)U.flipY=H.flipY;if(H.generateMipmaps!==void 0)U.generateMipmaps=H.generateMipmaps;if(H.mipmapsAutoUpdate!==void 0)U.mipmapsAutoUpdate=H.mipmapsAutoUpdate;if(H.premultiplyAlpha!==void 0)U.premultiplyAlpha=H.premultiplyAlpha;if(H.unpackAlignment!==void 0)U.unpackAlignment=H.unpackAlignment;if(H.compareFunction!==void 0)U.compareFunction=H.compareFunction;if(H.normalized!==void 0)U.normalized=H.normalized;if(H.userData!==void 0)U.userData=H.userData;$[H.uuid]=U}return $}parseObject(J,Q,Z,$,W){let K;function H(G){if(Q[G]===void 0)k0("ObjectLoader: Undefined geometry",G);return Q[G]}function X(G){if(G===void 0)return;if(Array.isArray(G)){let N=[];for(let F=0,q=G.length;F<q;F++){let R=G[F];if(Z[R]===void 0)k0("ObjectLoader: Undefined material",R);N.push(Z[R])}return N}if(Z[G]===void 0)k0("ObjectLoader: Undefined material",G);return Z[G]}function Y(G){if($[G]===void 0)k0("ObjectLoader: Undefined texture",G);return $[G]}let U,E;switch(J.type){case"Scene":if(K=new Z6,J.background!==void 0)if(Number.isInteger(J.background))K.background=new S0(J.background);else K.background=Y(J.background);if(J.environment!==void 0)K.environment=Y(J.environment);if(J.fog!==void 0){if(J.fog.type==="Fog")K.fog=new yQ(J.fog.color,J.fog.near,J.fog.far);else if(J.fog.type==="FogExp2")K.fog=new fQ(J.fog.color,J.fog.density);if(J.fog.name!=="")K.fog.name=J.fog.name}if(J.backgroundBlurriness!==void 0)K.backgroundBlurriness=J.backgroundBlurriness;if(J.backgroundIntensity!==void 0)K.backgroundIntensity=J.backgroundIntensity;if(J.backgroundRotation!==void 0)K.backgroundRotation.fromArray(J.backgroundRotation);if(J.environmentIntensity!==void 0)K.environmentIntensity=J.environmentIntensity;if(J.environmentRotation!==void 0)K.environmentRotation.fromArray(J.environmentRotation);break;case"PerspectiveCamera":if(K=new pJ(J.fov,J.aspect,J.near,J.far),J.focus!==void 0)K.focus=J.focus;if(J.zoom!==void 0)K.zoom=J.zoom;if(J.filmGauge!==void 0)K.filmGauge=J.filmGauge;if(J.filmOffset!==void 0)K.filmOffset=J.filmOffset;if(J.view!==void 0)K.view=Object.assign({},J.view);K.updateProjectionMatrix();break;case"OrthographicCamera":if(K=new M8(J.left,J.right,J.top,J.bottom,J.near,J.far),J.zoom!==void 0)K.zoom=J.zoom;if(J.view!==void 0)K.view=Object.assign({},J.view);K.updateProjectionMatrix();break;case"AmbientLight":K=new FK(J.color,J.intensity);break;case"DirectionalLight":K=new EK(J.color,J.intensity),K.target=J.target||"";break;case"PointLight":K=new NK(J.color,J.intensity,J.distance,J.decay);break;case"RectAreaLight":K=new qK(J.color,J.intensity,J.width,J.height);break;case"SpotLight":if(K=new GK(J.color,J.intensity,J.distance,J.angle,J.penumbra,J.decay),K.target=J.target||"",J.map!==void 0)K.map=Y(J.map);break;case"HemisphereLight":K=new UK(J.color,J.groundColor,J.intensity);break;case"LightProbe":let G=new DZ().fromArray(J.sh);K=new DK(G,J.intensity);break;case"SkinnedMesh":if(U=H(J.geometry),E=X(J.material),K=new xW(U,E),J.bindMode!==void 0)K.bindMode=J.bindMode;if(J.bindMatrix!==void 0)K.bindMatrix.fromArray(J.bindMatrix);if(J.skeleton!==void 0)K.skeleton=J.skeleton;break;case"Mesh":U=H(J.geometry),E=X(J.material),K=new FJ(U,E);break;case"InstancedMesh":U=H(J.geometry),E=X(J.material);let{count:N,instanceMatrix:F,instanceColor:q}=J;if(K=new pW(U,E,N),K.instanceMatrix=new L9(new Float32Array(F.array),16),q!==void 0)K.instanceColor=new L9(new Float32Array(q.array),q.itemSize);if(J.morphTexture!==void 0)K.morphTexture=Y(J.morphTexture.uuid);break;case"BatchedMesh":if(U=H(J.geometry),E=X(J.material),K=new gW(J.maxInstanceCount,J.maxVertexCount,J.maxIndexCount,E),K.geometry=U,K.perObjectFrustumCulled=J.perObjectFrustumCulled,K.sortObjects=J.sortObjects,K._drawRanges=J.drawRanges,K._reservedRanges=J.reservedRanges,K._geometryInfo=J.geometryInfo.map((R)=>{let O=null,D=null;if(R.boundingBox!==void 0)O=new oJ().fromJSON(R.boundingBox);if(R.boundingSphere!==void 0)D=new mJ().fromJSON(R.boundingSphere);return{...R,boundingBox:O,boundingSphere:D}}),K._instanceInfo=J.instanceInfo,K._availableInstanceIds=J.availableInstanceIds.slice().sort((R,O)=>R-O),K._availableGeometryIds=J.availableGeometryIds.slice().sort((R,O)=>R-O),K._nextIndexStart=J.nextIndexStart,K._nextVertexStart=J.nextVertexStart,K._geometryCount=J.geometryCount,K._maxInstanceCount=J.maxInstanceCount,K._maxVertexCount=J.maxVertexCount,K._maxIndexCount=J.maxIndexCount,K._geometryInitialized=J.geometryInitialized,K._matricesTexture=Y(J.matricesTexture.uuid),K._indirectTexture=Y(J.indirectTexture.uuid),J.colorsTexture!==void 0)K._colorsTexture=Y(J.colorsTexture.uuid);if(J.boundingSphere!==void 0)K.boundingSphere=new mJ().fromJSON(J.boundingSphere);if(J.boundingBox!==void 0)K.boundingBox=new oJ().fromJSON(J.boundingBox);break;case"LOD":K=new hW;break;case"Line":K=new F8(H(J.geometry),X(J.material));break;case"LineLoop":K=new mW(H(J.geometry),X(J.material));break;case"LineSegments":K=new m9(H(J.geometry),X(J.material));break;case"PointCloud":case"Points":K=new lW(H(J.geometry),X(J.material));break;case"Sprite":if(K=new bW(X(J.material)),J.center!==void 0)K.center.fromArray(J.center);break;case"Group":K=new gJ;break;case"Bone":K=new pQ;break;default:K=new BJ}if(K.uuid=J.uuid,J.name!==void 0)K.name=J.name;if(J.pivot!==void 0)K.pivot=new C().fromArray(J.pivot);if(J.matrix!==void 0){if(K.matrix.fromArray(J.matrix),J.matrixAutoUpdate!==void 0)K.matrixAutoUpdate=J.matrixAutoUpdate;if(K.matrixAutoUpdate){if(K.matrix.decompose(K.position,K.quaternion,K.scale),K.pivot!==null)K.position.copy(K.pivot).applyMatrix4(K.matrix).sub(K.pivot)}}else{if(J.position!==void 0)K.position.fromArray(J.position);if(J.rotation!==void 0)K.rotation.fromArray(J.rotation);if(J.quaternion!==void 0)K.quaternion.fromArray(J.quaternion);if(J.scale!==void 0)K.scale.fromArray(J.scale)}if(J.matrixWorldAutoUpdate!==void 0)K.matrixWorldAutoUpdate=J.matrixWorldAutoUpdate;if(J.up!==void 0)K.up.fromArray(J.up);if(J.morphTargetDictionary!==void 0)K.morphTargetDictionary=Object.assign({},J.morphTargetDictionary);if(J.morphTargetInfluences!==void 0)K.morphTargetInfluences=J.morphTargetInfluences.slice();if(J.castShadow!==void 0)K.castShadow=J.castShadow;if(J.receiveShadow!==void 0)K.receiveShadow=J.receiveShadow;if(J.shadow){if(J.shadow.intensity!==void 0)K.shadow.intensity=J.shadow.intensity;if(J.shadow.bias!==void 0)K.shadow.bias=J.shadow.bias;if(J.shadow.normalBias!==void 0)K.shadow.normalBias=J.shadow.normalBias;if(J.shadow.radius!==void 0)K.shadow.radius=J.shadow.radius;if(J.shadow.autoUpdate!==void 0)K.shadow.autoUpdate=J.shadow.autoUpdate;if(J.shadow.blurSamples!==void 0)K.shadow.blurSamples=J.shadow.blurSamples;if(J.shadow.focus!==void 0)K.shadow.focus=J.shadow.focus;if(J.shadow.aspect!==void 0)K.shadow.aspect=J.shadow.aspect;if(J.shadow.mapSize!==void 0)K.shadow.mapSize.fromArray(J.shadow.mapSize);if(J.shadow.mapType!==void 0)K.shadow.mapType=J.shadow.mapType;if(J.shadow.camera!==void 0)K.shadow.camera=this.parseObject(J.shadow.camera)}if(J.visible!==void 0)K.visible=J.visible;if(J.frustumCulled!==void 0)K.frustumCulled=J.frustumCulled;if(J.renderOrder!==void 0)K.renderOrder=J.renderOrder;if(J.static!==void 0)K.static=J.static;if(J.count!==void 0)K.count=J.count;if(J.userData!==void 0)K.userData=J.userData;if(J.layers!==void 0)K.layers.mask=J.layers;if(J.children!==void 0){let G=J.children;for(let N=0;N<G.length;N++)K.add(this.parseObject(G[N],Q,Z,$,W))}if(J.animations!==void 0){let G=J.animations;for(let N=0;N<G.length;N++){let F=G[N];K.animations.push(W[F])}}if(J.type==="LOD"){if(J.autoUpdate!==void 0)K.autoUpdate=J.autoUpdate;if(J.transition!==void 0)K.transition=J.transition;let G=J.levels;for(let N=0;N<G.length;N++){let F=G[N],q=K.getObjectByProperty("uuid",F.object);if(q!==void 0)K.addLevel(q,F.distance,F.hysteresis)}}return K}bindSkeletons(J,Q){if(Object.keys(Q).length===0)return;J.traverse(function(Z){if(Z.isSkinnedMesh===!0&&Z.skeleton!==void 0){let $=Q[Z.skeleton];if($===void 0)k0("ObjectLoader: No skeleton found with UUID:",Z.skeleton);else Z.bind($,Z.bindMatrix)}})}bindLightTargets(J){J.traverse(function(Q){if(Q.isDirectionalLight||Q.isSpotLight){let Z=Q.target,$=J.getObjectByProperty("uuid",Z);if($!==void 0)Q.target=$;else Q.target=new BJ}})}}var Iq={UVMapping:300,CubeReflectionMapping:301,CubeRefractionMapping:302,EquirectangularReflectionMapping:303,EquirectangularRefractionMapping:304},M5={RepeatWrapping:1000,ClampToEdgeWrapping:1001,MirroredRepeatWrapping:1002},R5={NearestFilter:1003,NearestMipmapNearestFilter:1004,NearestMipmapLinearFilter:1005,LinearFilter:1006,LinearMipmapNearestFilter:1007,LinearMipmapLinearFilter:1008},LH=new WeakMap;class eX extends U9{constructor(J){super(J);if(this.isImageBitmapLoader=!0,typeof createImageBitmap>"u")k0("ImageBitmapLoader: createImageBitmap() not supported.");if(typeof fetch>"u")k0("ImageBitmapLoader: fetch() not supported.");this.options={premultiplyAlpha:"none"},this._abortController=new AbortController}setOptions(J){return this.options=J,this}load(J,Q,Z,$){if(J===void 0)J="";if(this.path!==void 0)J=this.path+J;J=this.manager.resolveURL(J);let W=this,K=r9.get(`image-bitmap:${J}`);if(K!==void 0){if(W.manager.itemStart(J),K.then){K.then((Y)=>{if(LH.has(K)===!0){if($)$(LH.get(K));W.manager.itemError(J),W.manager.itemEnd(J)}else{if(Q)Q(Y);W.manager.itemEnd(J)}});return}setTimeout(function(){if(Q)Q(K);W.manager.itemEnd(J)},0);return}let H={};H.credentials=this.withCredentials||this.crossOrigin!=="anonymous"?"include":"same-origin",H.headers=this.requestHeader,H.priority=this.priority,H.cache=this.cache,H.signal=typeof AbortSignal.any==="function"?AbortSignal.any([this._abortController.signal,this.manager.abortController.signal]):this._abortController.signal;let X=fetch(J,H).then(function(Y){return Y.blob()}).then(function(Y){return createImageBitmap(Y,Object.assign({},W.options,{colorSpaceConversion:"none"}))}).then(function(Y){if(r9.add(`image-bitmap:${J}`,Y),Q)Q(Y);return W.manager.itemEnd(J),Y}).catch(function(Y){if($)$(Y);LH.set(X,Y),r9.remove(`image-bitmap:${J}`),W.manager.itemError(J),W.manager.itemEnd(J)});r9.add(`image-bitmap:${J}`,X),W.manager.itemStart(J)}abort(){return this._abortController.abort(),this._abortController=new AbortController,this}}var I$;class MZ{static getContext(){if(I$===void 0)I$=new(window.AudioContext||window.webkitAudioContext);return I$}static setContext(J){I$=J}}class JY extends U9{constructor(J){super(J)}load(J,Q,Z,$){let W=this,K=new t9(this.manager);K.setPriority(this.priority),K.setCache(this.cache),K.setResponseType("arraybuffer"),K.setPath(this.path),K.setRequestHeader(this.requestHeader),K.setWithCredentials(this.withCredentials),K.load(J,function(X){try{let Y=X.slice(0),U=MZ.getContext(),E=J+"#decode";W.manager.itemStart(E),U.decodeAudioData(Y,function(G){Q(G),W.manager.itemEnd(E)}).catch(function(G){H(G),W.manager.itemEnd(E)})}catch(Y){H(Y)}},Z,$);function H(X){if($)$(X);else m0(X);W.manager.itemError(J)}}}var V5=new u0,L5=new u0,A6=new u0;class QY{constructor(){this.type="StereoCamera",this.aspect=1,this.eyeSep=0.064,this.cameraL=new pJ,this.cameraL.layers.enable(1),this.cameraL.matrixAutoUpdate=!1,this.cameraR=new pJ,this.cameraR.layers.enable(2),this.cameraR.matrixAutoUpdate=!1,this._cache={focus:null,fov:null,aspect:null,near:null,far:null,zoom:null,eyeSep:null}}update(J){let Q=this._cache;if(Q.focus!==J.focus||Q.fov!==J.fov||Q.aspect!==J.aspect*this.aspect||Q.near!==J.near||Q.far!==J.far||Q.zoom!==J.zoom||Q.eyeSep!==this.eyeSep){Q.focus=J.focus,Q.fov=J.fov,Q.aspect=J.aspect*this.aspect,Q.near=J.near,Q.far=J.far,Q.zoom=J.zoom,Q.eyeSep=this.eyeSep,A6.copy(J.projectionMatrix);let $=Q.eyeSep/2,W=$*Q.near/Q.focus,K=Q.near*Math.tan(j6*Q.fov*0.5)/Q.zoom,H,X;L5.elements[12]=-$,V5.elements[12]=$,H=-K*Q.aspect+W,X=K*Q.aspect+W,A6.elements[0]=2*Q.near/(X-H),A6.elements[8]=(X+H)/(X-H),this.cameraL.projectionMatrix.copy(A6),H=-K*Q.aspect-W,X=K*Q.aspect-W,A6.elements[0]=2*Q.near/(X-H),A6.elements[8]=(X+H)/(X-H),this.cameraR.projectionMatrix.copy(A6)}this.cameraL.matrix.copy(J.matrixWorld).multiply(L5),this.cameraL.matrixWorldNeedsUpdate=!0,this.cameraR.matrix.copy(J.matrixWorld).multiply(V5),this.cameraR.matrixWorldNeedsUpdate=!0}}var F7=-90,q7=1;class c7 extends BJ{constructor(J,Q,Z){super();this.type="CubeCamera",this.renderTarget=Z,this.coordinateSystem=null,this.activeMipmapLevel=0;let $=new pJ(F7,q7,J,Q);$.layers=this.layers,this.add($);let W=new pJ(F7,q7,J,Q);W.layers=this.layers,this.add(W);let K=new pJ(F7,q7,J,Q);K.layers=this.layers,this.add(K);let H=new pJ(F7,q7,J,Q);H.layers=this.layers,this.add(H);let X=new pJ(F7,q7,J,Q);X.layers=this.layers,this.add(X);let Y=new pJ(F7,q7,J,Q);Y.layers=this.layers,this.add(Y)}updateCoordinateSystem(){let J=this.coordinateSystem,Q=this.children.concat(),[Z,$,W,K,H,X]=Q;for(let Y of Q)this.remove(Y);if(J===2000)Z.up.set(0,1,0),Z.lookAt(1,0,0),$.up.set(0,1,0),$.lookAt(-1,0,0),W.up.set(0,0,-1),W.lookAt(0,1,0),K.up.set(0,0,1),K.lookAt(0,-1,0),H.up.set(0,1,0),H.lookAt(0,0,1),X.up.set(0,1,0),X.lookAt(0,0,-1);else if(J===2001)Z.up.set(0,-1,0),Z.lookAt(-1,0,0),$.up.set(0,-1,0),$.lookAt(1,0,0),W.up.set(0,0,1),W.lookAt(0,1,0),K.up.set(0,0,-1),K.lookAt(0,-1,0),H.up.set(0,-1,0),H.lookAt(0,0,1),X.up.set(0,-1,0),X.lookAt(0,0,-1);else throw Error("THREE.CubeCamera.updateCoordinateSystem(): Invalid coordinate system: "+J);for(let Y of Q)this.add(Y),Y.updateMatrixWorld()}update(J,Q){if(this.parent===null)this.updateMatrixWorld();let{renderTarget:Z,activeMipmapLevel:$}=this;if(this.coordinateSystem!==J.coordinateSystem)this.coordinateSystem=J.coordinateSystem,this.updateCoordinateSystem();let[W,K,H,X,Y,U]=this.children,E=J.getRenderTarget(),G=J.getActiveCubeFace(),N=J.getActiveMipmapLevel(),F=J.xr.enabled;J.xr.enabled=!1;let q=Z.texture.mipmapsAutoUpdate;Z.texture.mipmapsAutoUpdate=!1;let R=!1;if(J.isWebGLRenderer===!0)R=J.state.buffers.depth.getReversed();else R=J.reversedDepthBuffer;if(J.setRenderTarget(Z,0,$),R&&J.autoClear===!1)J.clearDepth();if(J.render(Q,W),J.setRenderTarget(Z,1,$),R&&J.autoClear===!1)J.clearDepth();if(J.render(Q,K),J.setRenderTarget(Z,2,$),R&&J.autoClear===!1)J.clearDepth();if(J.render(Q,H),J.setRenderTarget(Z,3,$),R&&J.autoClear===!1)J.clearDepth();if(J.render(Q,X),J.setRenderTarget(Z,4,$),R&&J.autoClear===!1)J.clearDepth();if(J.render(Q,Y),Z.texture.mipmapsAutoUpdate=q,J.setRenderTarget(Z,5,$),R&&J.autoClear===!1)J.clearDepth();J.render(Q,U),J.setRenderTarget(E,G,N),J.xr.enabled=F,Z.texture.needsPMREMUpdate=!0}}class RK extends pJ{constructor(J=[]){super();this.isArrayCamera=!0,this.isMultiViewCamera=!1,this.cameras=J,this.perCameraFrustumCulled=!1}}class VK{constructor(){this._previousTime=0,this._currentTime=0,this._startTime=performance.now(),this._delta=0,this._elapsed=0,this._timescale=1,this._document=null,this._pageVisibilityHandler=null}connect(J){if(this._document=J,J.hidden!==void 0)this._pageVisibilityHandler=zq.bind(this),J.addEventListener("visibilitychange",this._pageVisibilityHandler,!1)}disconnect(){if(this._pageVisibilityHandler!==null)this._document.removeEventListener("visibilitychange",this._pageVisibilityHandler),this._pageVisibilityHandler=null;this._document=null}getDelta(){return this._delta/1000}getElapsed(){return this._elapsed/1000}getTimescale(){return this._timescale}setTimescale(J){return this._timescale=J,this}reset(){return this._currentTime=performance.now()-this._startTime,this}dispose(){this.disconnect()}update(J){if(this._pageVisibilityHandler!==null&&this._document.hidden===!0)this._delta=0;else this._previousTime=this._currentTime,this._currentTime=(J!==void 0?J:performance.now())-this._startTime,this._delta=(this._currentTime-this._previousTime)*this._timescale,this._elapsed+=this._delta;return this}}function zq(){if(this._document.hidden===!1)this.reset()}var k6=new C,BH=new jJ,_q=new C,C6=new C,T6=new C;class ZY extends BJ{constructor(){super();this.type="AudioListener",this.context=MZ.getContext(),this.gain=this.context.createGain(),this.gain.connect(this.context.destination),this.filter=null,this.timeDelta=0,this._timer=new VK}getInput(){return this.gain}removeFilter(){if(this.filter!==null)this.gain.disconnect(this.filter),this.filter.disconnect(this.context.destination),this.gain.connect(this.context.destination),this.filter=null;return this}getFilter(){return this.filter}setFilter(J){if(this.filter!==null)this.gain.disconnect(this.filter),this.filter.disconnect(this.context.destination);else this.gain.disconnect(this.context.destination);return this.filter=J,this.gain.connect(this.filter),this.filter.connect(this.context.destination),this}getMasterVolume(){return this.gain.gain.value}setMasterVolume(J){return this.gain.gain.setTargetAtTime(J,this.context.currentTime,0.01),this}updateMatrixWorld(J){super.updateMatrixWorld(J),this._timer.update();let Q=this.context.listener;if(this.timeDelta=this._timer.getDelta(),this.matrixWorld.decompose(k6,BH,_q),C6.set(0,0,-1).applyQuaternion(BH),T6.set(0,1,0).applyQuaternion(BH),Q.positionX){let Z=this.context.currentTime+this.timeDelta;Q.positionX.linearRampToValueAtTime(k6.x,Z),Q.positionY.linearRampToValueAtTime(k6.y,Z),Q.positionZ.linearRampToValueAtTime(k6.z,Z),Q.forwardX.linearRampToValueAtTime(C6.x,Z),Q.forwardY.linearRampToValueAtTime(C6.y,Z),Q.forwardZ.linearRampToValueAtTime(C6.z,Z),Q.upX.linearRampToValueAtTime(T6.x,Z),Q.upY.linearRampToValueAtTime(T6.y,Z),Q.upZ.linearRampToValueAtTime(T6.z,Z)}else Q.setPosition(k6.x,k6.y,k6.z),Q.setOrientation(C6.x,C6.y,C6.z,T6.x,T6.y,T6.z)}}class LK extends BJ{constructor(J){super();this.type="Audio",this.listener=J,this.context=J.context,this.gain=this.context.createGain(),this.gain.connect(J.getInput()),this.autoplay=!1,this.buffer=null,this.detune=0,this.loop=!1,this.loopStart=0,this.loopEnd=0,this.offset=0,this.duration=void 0,this.playbackRate=1,this.isPlaying=!1,this.hasPlaybackControl=!0,this.source=null,this.sourceType="empty",this._startedAt=0,this._progress=0,this._connected=!1,this.filters=[]}getOutput(){return this.gain}setNodeSource(J){return this.hasPlaybackControl=!1,this.sourceType="audioNode",this.source=J,this.connect(),this}setMediaElementSource(J){return this.hasPlaybackControl=!1,this.sourceType="mediaNode",this.source=this.context.createMediaElementSource(J),this.connect(),this}setMediaStreamSource(J){return this.hasPlaybackControl=!1,this.sourceType="mediaStreamNode",this.source=this.context.createMediaStreamSource(J),this.connect(),this}setBuffer(J){if(this.buffer=J,this.sourceType="buffer",this.autoplay)this.play();return this}play(J=0){if(this.isPlaying===!0){k0("Audio: Audio is already playing.");return}if(this.hasPlaybackControl===!1){k0("Audio: this Audio has no playback control.");return}this._startedAt=this.context.currentTime+J;let Q=this.context.createBufferSource();return Q.buffer=this.buffer,Q.loop=this.loop,Q.loopStart=this.loopStart,Q.loopEnd=this.loopEnd,Q.onended=this.onEnded.bind(this),Q.start(this._startedAt,this._progress+this.offset,this.duration),this.isPlaying=!0,this.source=Q,this.setDetune(this.detune),this.setPlaybackRate(this.playbackRate),this.connect()}pause(){if(this.hasPlaybackControl===!1){k0("Audio: this Audio has no playback control.");return}if(this.isPlaying===!0){if(this._progress+=Math.max(this.context.currentTime-this._startedAt,0)*this.playbackRate,this.loop===!0)this._progress=this._progress%(this.duration||this.buffer.duration);this.source.stop(),this.source.onended=null,this.isPlaying=!1}return this}stop(J=0){if(this.hasPlaybackControl===!1){k0("Audio: this Audio has no playback control.");return}if(this._progress=0,this.source!==null)this.source.stop(this.context.currentTime+J),this.source.onended=null;return this.isPlaying=!1,this}connect(){if(this.filters.length>0){this.source.connect(this.filters[0]);for(let J=1,Q=this.filters.length;J<Q;J++)this.filters[J-1].connect(this.filters[J]);this.filters[this.filters.length-1].connect(this.getOutput())}else this.source.connect(this.getOutput());return this._connected=!0,this}disconnect(){if(this._connected===!1)return;if(this.filters.length>0){this.source.disconnect(this.filters[0]);for(let J=1,Q=this.filters.length;J<Q;J++)this.filters[J-1].disconnect(this.filters[J]);this.filters[this.filters.length-1].disconnect(this.getOutput())}else this.source.disconnect(this.getOutput());return this._connected=!1,this}getFilters(){return this.filters}setFilters(J){if(!J)J=[];if(this._connected===!0)this.disconnect(),this.filters=J.slice(),this.connect();else this.filters=J.slice();return this}setDetune(J){if(this.detune=J,this.isPlaying===!0&&this.source.detune!==void 0)this.source.detune.setTargetAtTime(this.detune,this.context.currentTime,0.01);return this}getDetune(){return this.detune}getFilter(){return this.getFilters()[0]}setFilter(J){return this.setFilters(J?[J]:[])}setPlaybackRate(J){if(this.hasPlaybackControl===!1){k0("Audio: this Audio has no playback control.");return}if(this.playbackRate=J,this.isPlaying===!0)this.source.playbackRate.setTargetAtTime(this.playbackRate,this.context.currentTime,0.01);return this}getPlaybackRate(){return this.playbackRate}onEnded(){this.isPlaying=!1,this._progress=0}getLoop(){if(this.hasPlaybackControl===!1)return k0("Audio: this Audio has no playback control."),!1;return this.loop}setLoop(J){if(this.hasPlaybackControl===!1){k0("Audio: this Audio has no playback control.");return}if(this.loop=J,this.isPlaying===!0)this.source.loop=this.loop;return this}setLoopStart(J){return this.loopStart=J,this}setLoopEnd(J){return this.loopEnd=J,this}getVolume(){return this.gain.gain.value}setVolume(J){return this.gain.gain.setTargetAtTime(J,this.context.currentTime,0.01),this}copy(J,Q){if(super.copy(J,Q),J.sourceType!=="buffer")return k0("Audio: Audio source type cannot be copied."),this;return this.autoplay=J.autoplay,this.buffer=J.buffer,this.detune=J.detune,this.loop=J.loop,this.loopStart=J.loopStart,this.loopEnd=J.loopEnd,this.offset=J.offset,this.duration=J.duration,this.playbackRate=J.playbackRate,this.hasPlaybackControl=J.hasPlaybackControl,this.sourceType=J.sourceType,this.filters=J.filters.slice(),this}clone(J){return new this.constructor(this.listener).copy(this,J)}}var w6=new C,B5=new jJ,Pq=new C,S6=new C;class $Y extends LK{constructor(J){super(J);this.panner=this.context.createPanner(),this.panner.panningModel="HRTF",this.panner.connect(this.gain)}connect(){return super.connect(),this.panner.connect(this.gain),this}disconnect(){return super.disconnect(),this.panner.disconnect(this.gain),this}getOutput(){return this.panner}getRefDistance(){return this.panner.refDistance}setRefDistance(J){return this.panner.refDistance=J,this}getRolloffFactor(){return this.panner.rolloffFactor}setRolloffFactor(J){return this.panner.rolloffFactor=J,this}getDistanceModel(){return this.panner.distanceModel}setDistanceModel(J){return this.panner.distanceModel=J,this}getMaxDistance(){return this.panner.maxDistance}setMaxDistance(J){return this.panner.maxDistance=J,this}setDirectionalCone(J,Q,Z){return this.panner.coneInnerAngle=J,this.panner.coneOuterAngle=Q,this.panner.coneOuterGain=Z,this}updateMatrixWorld(J){if(super.updateMatrixWorld(J),this.hasPlaybackControl===!0&&this.isPlaying===!1)return;this.matrixWorld.decompose(w6,B5,Pq),S6.set(0,0,1).applyQuaternion(B5);let Q=this.panner;if(Q.positionX){let Z=this.context.currentTime+this.listener.timeDelta;Q.positionX.linearRampToValueAtTime(w6.x,Z),Q.positionY.linearRampToValueAtTime(w6.y,Z),Q.positionZ.linearRampToValueAtTime(w6.z,Z),Q.orientationX.linearRampToValueAtTime(S6.x,Z),Q.orientationY.linearRampToValueAtTime(S6.y,Z),Q.orientationZ.linearRampToValueAtTime(S6.z,Z)}else Q.setPosition(w6.x,w6.y,w6.z),Q.setOrientation(S6.x,S6.y,S6.z)}}class WY{constructor(J,Q=2048){this.analyser=J.context.createAnalyser(),this.analyser.fftSize=Q,this.data=new Uint8Array(this.analyser.frequencyBinCount),J.getOutput().connect(this.analyser)}getFrequencyData(){return this.analyser.getByteFrequencyData(this.data),this.data}getAverageFrequency(){let J=0,Q=this.getFrequencyData();for(let Z=0;Z<Q.length;Z++)J+=Q[Z];return J/Q.length}}class BK{constructor(J,Q,Z){this.binding=J,this.valueSize=Z;let $,W,K;switch(Q){case"quaternion":$=this._slerp,W=this._slerpAdditive,K=this._setAdditiveIdentityQuaternion,this.buffer=new Float64Array(Z*6),this._workIndex=5;break;case"string":case"bool":$=this._select,W=this._select,K=this._setAdditiveIdentityOther,this.buffer=Array(Z*5);break;default:$=this._lerp,W=this._lerpAdditive,K=this._setAdditiveIdentityNumeric,this.buffer=new Float64Array(Z*5)}this._mixBufferRegion=$,this._mixBufferRegionAdditive=W,this._setIdentity=K,this._origIndex=3,this._addIndex=4,this.cumulativeWeight=0,this.cumulativeWeightAdditive=0,this.useCount=0,this.referenceCount=0}accumulate(J,Q){let Z=this.buffer,$=this.valueSize,W=J*$+$,K=this.cumulativeWeight;if(K===0){for(let H=0;H!==$;++H)Z[W+H]=Z[H];K=Q}else{K+=Q;let H=Q/K;this._mixBufferRegion(Z,W,0,H,$)}this.cumulativeWeight=K}accumulateAdditive(J){let Q=this.buffer,Z=this.valueSize,$=Z*this._addIndex;if(this.cumulativeWeightAdditive===0)this._setIdentity();this._mixBufferRegionAdditive(Q,$,0,J,Z),this.cumulativeWeightAdditive+=J}apply(J){let Q=this.valueSize,Z=this.buffer,$=J*Q+Q,W=this.cumulativeWeight,K=this.cumulativeWeightAdditive,H=this.binding;if(this.cumulativeWeight=0,this.cumulativeWeightAdditive=0,W<1){let X=Q*this._origIndex;this._mixBufferRegion(Z,$,X,1-W,Q)}if(K>0)this._mixBufferRegionAdditive(Z,$,this._addIndex*Q,1,Q);for(let X=Q,Y=Q+Q;X!==Y;++X)if(Z[X]!==Z[X+Q]){H.setValue(Z,$);break}}saveOriginalState(){let J=this.binding,Q=this.buffer,Z=this.valueSize,$=Z*this._origIndex;J.getValue(Q,$);for(let W=Z,K=$;W!==K;++W)Q[W]=Q[$+W%Z];this._setIdentity(),this.cumulativeWeight=0,this.cumulativeWeightAdditive=0}restoreOriginalState(){let J=this.valueSize*3;this.binding.setValue(this.buffer,J)}_setAdditiveIdentityNumeric(){let J=this._addIndex*this.valueSize,Q=J+this.valueSize;for(let Z=J;Z<Q;Z++)this.buffer[Z]=0}_setAdditiveIdentityQuaternion(){this._setAdditiveIdentityNumeric(),this.buffer[this._addIndex*this.valueSize+3]=1}_setAdditiveIdentityOther(){let J=this._origIndex*this.valueSize,Q=this._addIndex*this.valueSize;for(let Z=0;Z<this.valueSize;Z++)this.buffer[Q+Z]=this.buffer[J+Z]}_select(J,Q,Z,$,W){if($>=0.5)for(let K=0;K!==W;++K)J[Q+K]=J[Z+K]}_slerp(J,Q,Z,$){jJ.slerpFlat(J,Q,J,Q,J,Z,$)}_slerpAdditive(J,Q,Z,$,W){let K=this._workIndex*W;jJ.multiplyQuaternionsFlat(J,K,J,Q,J,Z),jJ.slerpFlat(J,Q,J,Q,J,K,$)}_lerp(J,Q,Z,$,W){let K=1-$;for(let H=0;H!==W;++H){let X=Q+H;J[X]=J[X]*K+J[Z+H]*$}}_lerpAdditive(J,Q,Z,$,W){for(let K=0;K!==W;++K){let H=Q+K;J[H]=J[H]+J[Z+K]*$}}}var KY="\\[\\]\\.:\\/",Aq=new RegExp("["+KY+"]","g"),HY="[^"+KY+"]",kq="[^"+KY.replace("\\.","")+"]",Cq=/((?:WC+[\/:])*)/.source.replace("WC",HY),Tq=/(WCOD+)?/.source.replace("WCOD",kq),wq=/(?:\.(WC+)(?:\[(.+)\])?)?/.source.replace("WC",HY),Sq=/\.(WC+)(?:\[(.+)\])?/.source.replace("WC",HY),jq=new RegExp("^"+Cq+Tq+wq+Sq+"$"),vq=["material","materials","bones","map"],z$=["__proto__","constructor","prototype"];class EN{constructor(J,Q,Z){let $=Z||DJ.parseTrackName(Q);this._targetGroup=J,this._bindings=J.subscribe_(Q,$)}getValue(J,Q){this.bind();let Z=this._targetGroup.nCachedObjects_,$=this._bindings[Z];if($!==void 0)$.getValue(J,Q)}setValue(J,Q){let Z=this._bindings;for(let $=this._targetGroup.nCachedObjects_,W=Z.length;$!==W;++$)Z[$].setValue(J,Q)}bind(){let J=this._bindings;for(let Q=this._targetGroup.nCachedObjects_,Z=J.length;Q!==Z;++Q)J[Q].bind()}unbind(){let J=this._bindings;for(let Q=this._targetGroup.nCachedObjects_,Z=J.length;Q!==Z;++Q)J[Q].unbind()}}class DJ{constructor(J,Q,Z){this.path=Q,this.parsedPath=Z||DJ.parseTrackName(Q),this.node=DJ.findNode(J,this.parsedPath.nodeName),this.rootNode=J,this.getValue=this._getValue_unbound,this.setValue=this._setValue_unbound}static create(J,Q,Z){if(!(J&&J.isAnimationObjectGroup))return new DJ(J,Q,Z);else return new DJ.Composite(J,Q,Z)}static sanitizeNodeName(J){return J.replace(/\s/g,"_").replace(Aq,"")}static parseTrackName(J){let Q=jq.exec(J);if(Q===null)throw Error("THREE.PropertyBinding: Cannot parse trackName: "+J);let Z={nodeName:Q[2],objectName:Q[3],objectIndex:Q[4],propertyName:Q[5],propertyIndex:Q[6]},$=Z.nodeName&&Z.nodeName.lastIndexOf(".");if($!==void 0&&$!==-1){let W=Z.nodeName.substring($+1);if(vq.indexOf(W)!==-1)Z.nodeName=Z.nodeName.substring(0,$),Z.objectName=W}if(Z.propertyName===null||Z.propertyName.length===0)throw Error("THREE.PropertyBinding: can not parse propertyName from trackName: "+J);return Z}static findNode(J,Q){if(Q===void 0||Q===""||Q==="."||Q===-1||Q===J.name||Q===J.uuid)return J;if(J.skeleton){let Z=J.skeleton.getBoneByName(Q);if(Z!==void 0)return Z}if(J.children){let Z=function(W){for(let K=0;K<W.length;K++){let H=W[K];if(H.name===Q||H.uuid===Q)return H;let X=Z(H.children);if(X)return X}return null},$=Z(J.children);if($)return $}return null}_getValue_unavailable(){}_setValue_unavailable(){}_getValue_direct(J,Q){J[Q]=this.targetObject[this.propertyName]}_getValue_array(J,Q){let Z=this.resolvedProperty;for(let $=0,W=Z.length;$!==W;++$)J[Q++]=Z[$]}_getValue_arrayElement(J,Q){J[Q]=this.resolvedProperty[this.propertyIndex]}_getValue_toArray(J,Q){this.resolvedProperty.toArray(J,Q)}_setValue_direct(J,Q){this.targetObject[this.propertyName]=J[Q]}_setValue_direct_setNeedsUpdate(J,Q){this.targetObject[this.propertyName]=J[Q],this.targetObject.needsUpdate=!0}_setValue_direct_setMatrixWorldNeedsUpdate(J,Q){this.targetObject[this.propertyName]=J[Q],this.targetObject.matrixWorldNeedsUpdate=!0}_setValue_array(J,Q){let Z=this.resolvedProperty;for(let $=0,W=Z.length;$!==W;++$)Z[$]=J[Q++]}_setValue_array_setNeedsUpdate(J,Q){let Z=this.resolvedProperty;for(let $=0,W=Z.length;$!==W;++$)Z[$]=J[Q++];this.targetObject.needsUpdate=!0}_setValue_array_setMatrixWorldNeedsUpdate(J,Q){let Z=this.resolvedProperty;for(let $=0,W=Z.length;$!==W;++$)Z[$]=J[Q++];this.targetObject.matrixWorldNeedsUpdate=!0}_setValue_arrayElement(J,Q){this.resolvedProperty[this.propertyIndex]=J[Q]}_setValue_arrayElement_setNeedsUpdate(J,Q){this.resolvedProperty[this.propertyIndex]=J[Q],this.targetObject.needsUpdate=!0}_setValue_arrayElement_setMatrixWorldNeedsUpdate(J,Q){this.resolvedProperty[this.propertyIndex]=J[Q],this.targetObject.matrixWorldNeedsUpdate=!0}_setValue_fromArray(J,Q){this.resolvedProperty.fromArray(J,Q)}_setValue_fromArray_setNeedsUpdate(J,Q){this.resolvedProperty.fromArray(J,Q),this.targetObject.needsUpdate=!0}_setValue_fromArray_setMatrixWorldNeedsUpdate(J,Q){this.resolvedProperty.fromArray(J,Q),this.targetObject.matrixWorldNeedsUpdate=!0}_getValue_unbound(J,Q){this.bind(),this.getValue(J,Q)}_setValue_unbound(J,Q){this.bind(),this.setValue(J,Q)}bind(){let J=this.node,Q=this.parsedPath,Z=Q.objectName,$=Q.propertyName,W=Q.propertyIndex;if(!J)J=DJ.findNode(this.rootNode,Q.nodeName),this.node=J;if(this.getValue=this._getValue_unavailable,this.setValue=this._setValue_unavailable,!J){k0("PropertyBinding: No target node found for track: "+this.path+".");return}if(z$.includes(Z)||z$.includes(Q.objectIndex)||z$.includes($)||z$.includes(W)){m0("PropertyBinding: Can not bind to unsafe property for track: "+this.path+".");return}if(Z){let Y=Q.objectIndex;switch(Z){case"materials":if(!J.material){m0("PropertyBinding: Can not bind to material as node does not have a material.",this);return}if(!J.material.materials){m0("PropertyBinding: Can not bind to material.materials as node.material does not have a materials array.",this);return}J=J.material.materials;break;case"bones":if(!J.skeleton){m0("PropertyBinding: Can not bind to bones as node does not have a skeleton.",this);return}J=J.skeleton.bones;for(let U=0;U<J.length;U++)if(J[U].name===Y){Y=U;break}break;case"map":if("map"in J){J=J.map;break}if(!J.material){m0("PropertyBinding: Can not bind to material as node does not have a material.",this);return}if(!J.material.map){m0("PropertyBinding: Can not bind to material.map as node.material does not have a map.",this);return}J=J.material.map;break;default:if(J[Z]===void 0){m0("PropertyBinding: Can not bind to objectName of node undefined.",this);return}J=J[Z]}if(Y!==void 0){if(J[Y]===void 0){m0("PropertyBinding: Trying to bind to objectIndex of objectName, but is undefined.",this,J);return}J=J[Y]}}let K=J[$];if(K===void 0){let Y=Q.nodeName;m0("PropertyBinding: Trying to update property for track: "+Y+"."+$+" but it wasn't found.",J);return}let H=this.Versioning.None;if(this.targetObject=J,J.isMaterial===!0)H=this.Versioning.NeedsUpdate;else if(J.isObject3D===!0)H=this.Versioning.MatrixWorldNeedsUpdate;let X=this.BindingType.Direct;if(W!==void 0){if($==="morphTargetInfluences"){if(!J.geometry){m0("PropertyBinding: Can not bind to morphTargetInfluences because node does not have a geometry.",this);return}if(!J.geometry.morphAttributes){m0("PropertyBinding: Can not bind to morphTargetInfluences because node does not have a geometry.morphAttributes.",this);return}if(J.morphTargetDictionary[W]!==void 0)W=J.morphTargetDictionary[W]}if(K[W]===void 0){m0("PropertyBinding: Trying to update property index for track: "+this.path+" but it wasn't found.",J);return}X=this.BindingType.ArrayElement,this.resolvedProperty=K,this.propertyIndex=W}else if(K.fromArray!==void 0&&K.toArray!==void 0)X=this.BindingType.HasFromToArray,this.resolvedProperty=K;else if(Array.isArray(K))X=this.BindingType.EntireArray,this.resolvedProperty=K;else this.propertyName=$;this.getValue=this.GetterByBindingType[X],this.setValue=this.SetterByBindingTypeAndVersioning[X][H]}unbind(){this.node=null,this.getValue=this._getValue_unbound,this.setValue=this._setValue_unbound}}DJ.Composite=EN;DJ.prototype.BindingType={Direct:0,EntireArray:1,ArrayElement:2,HasFromToArray:3};DJ.prototype.Versioning={None:0,NeedsUpdate:1,MatrixWorldNeedsUpdate:2};DJ.prototype.GetterByBindingType=[DJ.prototype._getValue_direct,DJ.prototype._getValue_array,DJ.prototype._getValue_arrayElement,DJ.prototype._getValue_toArray];DJ.prototype.SetterByBindingTypeAndVersioning=[[DJ.prototype._setValue_direct,DJ.prototype._setValue_direct_setNeedsUpdate,DJ.prototype._setValue_direct_setMatrixWorldNeedsUpdate],[DJ.prototype._setValue_array,DJ.prototype._setValue_array_setNeedsUpdate,DJ.prototype._setValue_array_setMatrixWorldNeedsUpdate],[DJ.prototype._setValue_arrayElement,DJ.prototype._setValue_arrayElement_setNeedsUpdate,DJ.prototype._setValue_arrayElement_setMatrixWorldNeedsUpdate],[DJ.prototype._setValue_fromArray,DJ.prototype._setValue_fromArray_setNeedsUpdate,DJ.prototype._setValue_fromArray_setMatrixWorldNeedsUpdate]];class XY{constructor(){this.isAnimationObjectGroup=!0,this.uuid=g9(),this._objects=Array.prototype.slice.call(arguments),this.nCachedObjects_=0;let J={};this._indicesByUUID=J;for(let Z=0,$=arguments.length;Z!==$;++Z)J[arguments[Z].uuid]=Z;this._paths=[],this._parsedPaths=[],this._bindings=[],this._bindingsIndicesByPath={};let Q=this;this.stats={objects:{get total(){return Q._objects.length},get inUse(){return this.total-Q.nCachedObjects_}},get bindingsPerObject(){return Q._bindings.length}}}add(){let J=this._objects,Q=this._indicesByUUID,Z=this._paths,$=this._parsedPaths,W=this._bindings,K=W.length,H=void 0,X=J.length,Y=this.nCachedObjects_;for(let U=0,E=arguments.length;U!==E;++U){let G=arguments[U],N=G.uuid,F=Q[N];if(F===void 0){F=X++,Q[N]=F,J.push(G);for(let q=0,R=K;q!==R;++q)W[q].push(new DJ(G,Z[q],$[q]))}else if(F<Y){H=J[F];let q=--Y,R=J[q];Q[R.uuid]=F,J[F]=R,Q[N]=q,J[q]=G;for(let O=0,D=K;O!==D;++O){let V=W[O],L=V[q],B=V[F];if(V[F]=L,B===void 0)B=new DJ(G,Z[O],$[O]);V[q]=B}}else if(J[F]!==H)m0("AnimationObjectGroup: Different objects with the same UUID detected. Clean the caches or recreate your infrastructure when reloading scenes.")}this.nCachedObjects_=Y}remove(){let J=this._objects,Q=this._indicesByUUID,Z=this._bindings,$=Z.length,W=this.nCachedObjects_;for(let K=0,H=arguments.length;K!==H;++K){let X=arguments[K],Y=X.uuid,U=Q[Y];if(U!==void 0&&U>=W){let E=W++,G=J[E];Q[G.uuid]=U,J[U]=G,Q[Y]=E,J[E]=X;for(let N=0,F=$;N!==F;++N){let q=Z[N],R=q[E],O=q[U];q[U]=R,q[E]=O}}}this.nCachedObjects_=W}uncache(){let J=this._objects,Q=this._indicesByUUID,Z=this._bindings,$=Z.length,W=this.nCachedObjects_,K=J.length;for(let H=0,X=arguments.length;H!==X;++H){let Y=arguments[H],U=Y.uuid,E=Q[U];if(E!==void 0)if(delete Q[U],E<W){let G=--W,N=J[G],F=--K,q=J[F];if(E!==G)Q[N.uuid]=E;if(J[E]=N,G!==F)Q[q.uuid]=G;J[G]=q,J.pop();for(let R=0,O=$;R!==O;++R){let D=Z[R],V=D[G],L=D[F];D[E]=V,D[G]=L,D.pop()}}else{let G=--K,N=J[G];if(E!==G)Q[N.uuid]=E;J[E]=N,J.pop();for(let F=0,q=$;F!==q;++F){let R=Z[F];R[E]=R[G],R.pop()}}}this.nCachedObjects_=W}subscribe_(J,Q){let Z=this._bindingsIndicesByPath,$=Z[J],W=this._bindings;if($!==void 0)return W[$];let K=this._paths,H=this._parsedPaths,X=this._objects,Y=X.length,U=this.nCachedObjects_,E=Array(Y);$=W.length,Z[J]=$,K.push(J),H.push(Q),W.push(E);for(let G=U,N=X.length;G!==N;++G){let F=X[G];E[G]=new DJ(F,J,Q)}return E}unsubscribe_(J){let Q=this._bindingsIndicesByPath,Z=Q[J];if(Z!==void 0){let $=this._paths,W=this._parsedPaths,K=this._bindings,H=K.length-1,X=K[H],Y=$[H];Q[Y]=Z,K[Z]=X,K.pop(),W[Z]=W[H],W.pop(),$[Z]=$[H],$.pop()}}}class IK{constructor(J,Q,Z=null,$=Q.blendMode){this._mixer=J,this._clip=Q,this._localRoot=Z,this.blendMode=$;let W=Q.tracks,K=W.length,H=Array(K),X={endingStart:2400,endingEnd:2400};for(let Y=0;Y!==K;++Y){let U=W[Y].createInterpolant(null);H[Y]=U,U.settings=X}this._interpolantSettings=X,this._interpolants=H,this._propertyBindings=Array(K),this._cacheIndex=null,this._byClipCacheIndex=null,this._timeScaleInterpolant=null,this._restoreTimeScale=null,this._weightInterpolant=null,this.loop=2201,this._loopCount=-1,this._startTime=null,this.time=0,this.timeScale=1,this._effectiveTimeScale=1,this.weight=1,this._effectiveWeight=1,this.repetitions=1/0,this.paused=!1,this.enabled=!0,this.clampWhenFinished=!1,this.zeroSlopeAtStart=!0,this.zeroSlopeAtEnd=!0}play(){return this._mixer._activateAction(this),this}stop(){return this._mixer._deactivateAction(this),this.reset()}reset(){return this.paused=!1,this.enabled=!0,this.time=0,this._loopCount=-1,this._startTime=null,this.stopFading().stopWarping()}isRunning(){return this.enabled&&!this.paused&&this.timeScale!==0&&this._startTime===null&&this._mixer._isActiveAction(this)}isScheduled(){return this._mixer._isActiveAction(this)}startAt(J){return this._startTime=J,this}setLoop(J,Q){return this.loop=J,this.repetitions=Q,this}setEffectiveWeight(J){return this.weight=J,this._effectiveWeight=this.enabled?J:0,this.stopFading()}getEffectiveWeight(){return this._effectiveWeight}fadeIn(J){return this._scheduleFading(J,0,1)}fadeOut(J){return this._scheduleFading(J,1,0)}crossFadeFrom(J,Q,Z=!1){if(J.fadeOut(Q),this.fadeIn(Q),Z===!0){let $=this._clip.duration,W=J._clip.duration,K=W/$,H=$/W;J._restoreTimeScale=J.timeScale,this._restoreTimeScale=this.timeScale,J.warp(1,K,Q),this.warp(H,1,Q)}return this}crossFadeTo(J,Q,Z=!1){return J.crossFadeFrom(this,Q,Z)}stopFading(){let J=this._weightInterpolant;if(J!==null)this._weightInterpolant=null,this._mixer._takeBackControlInterpolant(J);return this}setEffectiveTimeScale(J){return this.timeScale=J,this._effectiveTimeScale=this.paused?0:J,this.stopWarping()}getEffectiveTimeScale(){return this._effectiveTimeScale}setDuration(J){return this.timeScale=this._clip.duration/J,this.stopWarping()}syncWith(J){return this.time=J.time,this.timeScale=J.timeScale,this.stopWarping()}halt(J){return this.warp(this._effectiveTimeScale,0,J)}warp(J,Q,Z){let $=this._mixer,W=$.time,K=this.timeScale,H=this._timeScaleInterpolant;if(H===null)H=$._lendControlInterpolant(),this._timeScaleInterpolant=H;let{parameterPositions:X,sampleValues:Y}=H;return X[0]=W,X[1]=W+Z,Y[0]=J/K,Y[1]=Q/K,this}stopWarping(){let J=this._timeScaleInterpolant;if(J!==null)this._timeScaleInterpolant=null,this._mixer._takeBackControlInterpolant(J);return this._restoreTimeScale=null,this}getMixer(){return this._mixer}getClip(){return this._clip}getRoot(){return this._localRoot||this._mixer._root}_update(J,Q,Z,$){if(!this.enabled){this._updateWeight(J);return}let W=this._startTime;if(W!==null){let X=(J-W)*Z;if(X<0||Z===0)Q=0;else this._startTime=null,Q=Z*X}Q*=this._updateTimeScale(J);let K=this._updateTime(Q),H=this._updateWeight(J);if(H>0){let X=this._interpolants,Y=this._propertyBindings;switch(this.blendMode){case 2501:for(let U=0,E=X.length;U!==E;++U)X[U].evaluate(K),Y[U].accumulateAdditive(H);break;case 2500:default:for(let U=0,E=X.length;U!==E;++U)X[U].evaluate(K),Y[U].accumulate($,H)}}}_updateWeight(J){let Q=0;if(this.enabled){Q=this.weight;let Z=this._weightInterpolant;if(Z!==null){let $=Z.evaluate(J)[0];if(Q*=$,J>Z.parameterPositions[1]){if(this.stopFading(),$===0)this.enabled=!1}}}return this._effectiveWeight=Q,Q}_updateTimeScale(J){let Q=0;if(!this.paused){Q=this.timeScale;let Z=this._timeScaleInterpolant;if(Z!==null){let $=Z.evaluate(J)[0];if(Q*=$,J>Z.parameterPositions[1]){if(Q===0)this.paused=!0;else{if(this._restoreTimeScale!==null)Q=this._restoreTimeScale;this.timeScale=Q}this.stopWarping()}}}return this._effectiveTimeScale=Q,Q}_updateTime(J){let Q=this._clip.duration,Z=this.loop,$=this.time+J,W=this._loopCount,K=Z===2202;if(J===0){if(W===-1)return $;return K&&(W&1)===1?Q-$:$}if(Z===2200){if(W===-1)this._loopCount=0,this._setEndings(!0,!0,!1);J:{if($>=Q)$=Q;else if($<0)$=0;else{this.time=$;break J}if(this.clampWhenFinished)this.paused=!0;else this.enabled=!1;this.time=$,this._mixer.dispatchEvent({type:"finished",action:this,direction:J<0?-1:1})}}else{if(W===-1)if(J>=0)W=0,this._setEndings(!0,this.repetitions===0,K);else this._setEndings(this.repetitions===0,!0,K);if($>=Q||$<0){let H=Math.floor($/Q);$-=Q*H,W+=Math.abs(H);let X=this.repetitions-W;if(X<=0){if(this.clampWhenFinished)this.paused=!0;else this.enabled=!1;$=J>0?Q:0,this.time=$,this._mixer.dispatchEvent({type:"finished",action:this,direction:J>0?1:-1})}else{if(X===1){let Y=J<0;this._setEndings(Y,!Y,K)}else this._setEndings(!1,!1,K);this._loopCount=W,this.time=$,this._mixer.dispatchEvent({type:"loop",action:this,loopDelta:H})}}else this._loopCount=W,this.time=$;if(K&&(W&1)===1)return Q-$}return $}_setEndings(J,Q,Z){let $=this._interpolantSettings,W=$.endingStart,K=$.endingEnd;if(Z)$.endingStart=2401,$.endingEnd=2401;else{if(J)$.endingStart=this.zeroSlopeAtStart?2401:2400;else $.endingStart=2402;if(Q)$.endingEnd=this.zeroSlopeAtEnd?2401:2400;else $.endingEnd=2402}if($.endingStart!==W||$.endingEnd!==K){let H=this._interpolants;for(let X=0,Y=H.length;X!==Y;++X)H[X]._cachedIndex=0}}_scheduleFading(J,Q,Z){let $=this._mixer,W=$.time,K=this._weightInterpolant;if(K===null)K=$._lendControlInterpolant(),this._weightInterpolant=K;let{parameterPositions:H,sampleValues:X}=K;return H[0]=W,X[0]=Q,H[1]=W+J,X[1]=Z,this}}var fq=new Float32Array(1);class YY extends T9{constructor(J){super();if(this._root=J,this._initMemoryManager(),this._accuIndex=0,this.time=0,this.timeScale=1,typeof __THREE_DEVTOOLS__<"u")__THREE_DEVTOOLS__.dispatchEvent(new CustomEvent("observe",{detail:this}))}_bindAction(J,Q){let Z=J._localRoot||this._root,$=J._clip.tracks,W=$.length,K=J._propertyBindings,H=J._interpolants,X=Z.uuid,Y=this._bindingsByRootAndName,U=Y.get(X);if(U===void 0)U=new Map,Y.set(X,U);for(let E=0;E!==W;++E){let G=$[E],N=G.name,F=U.get(N);if(F!==void 0)++F.referenceCount,K[E]=F;else{if(F=K[E],F!==void 0){if(F._cacheIndex===null)++F.referenceCount,this._addInactiveBinding(F,X,N);continue}let q=Q&&Q._propertyBindings[E].binding.parsedPath;F=new BK(DJ.create(Z,N,q),G.ValueTypeName,G.getValueSize()),++F.referenceCount,this._addInactiveBinding(F,X,N),K[E]=F}H[E].resultBuffer=F.buffer}}_activateAction(J){if(!this._isActiveAction(J)){if(J._cacheIndex===null){let Z=(J._localRoot||this._root).uuid,$=J._clip.uuid,W=this._actionsByClip.get($);this._bindAction(J,W&&W.knownActions[0]),this._addInactiveAction(J,$,Z)}let Q=J._propertyBindings;for(let Z=0,$=Q.length;Z!==$;++Z){let W=Q[Z];if(W.useCount++===0)this._lendBinding(W),W.saveOriginalState()}this._lendAction(J)}}_deactivateAction(J){if(this._isActiveAction(J)){let Q=J._propertyBindings;for(let Z=0,$=Q.length;Z!==$;++Z){let W=Q[Z];if(--W.useCount===0)W.restoreOriginalState(),this._takeBackBinding(W)}this._takeBackAction(J)}}_initMemoryManager(){this._actions=[],this._nActiveActions=0,this._actionsByClip=new Map,this._bindings=[],this._nActiveBindings=0,this._bindingsByRootAndName=new Map,this._controlInterpolants=[],this._nActiveControlInterpolants=0;let J=this;this.stats={actions:{get total(){return J._actions.length},get inUse(){return J._nActiveActions}},bindings:{get total(){return J._bindings.length},get inUse(){return J._nActiveBindings}},controlInterpolants:{get total(){return J._controlInterpolants.length},get inUse(){return J._nActiveControlInterpolants}}}}_isActiveAction(J){let Q=J._cacheIndex;return Q!==null&&Q<this._nActiveActions}_addInactiveAction(J,Q,Z){let $=this._actions,W=this._actionsByClip,K=W.get(Q);if(K===void 0)K={knownActions:[J],actionByRoot:new Map},J._byClipCacheIndex=0,W.set(Q,K);else{let H=K.knownActions;J._byClipCacheIndex=H.length,H.push(J)}J._cacheIndex=$.length,$.push(J),K.actionByRoot.set(Z,J)}_removeInactiveAction(J){let Q=this._actions,Z=Q[Q.length-1],$=J._cacheIndex;Z._cacheIndex=$,Q[$]=Z,Q.pop(),J._cacheIndex=null;let W=J._clip.uuid,K=this._actionsByClip,H=K.get(W),X=H.knownActions,Y=X[X.length-1],U=J._byClipCacheIndex;Y._byClipCacheIndex=U,X[U]=Y,X.pop(),J._byClipCacheIndex=null;let E=H.actionByRoot,G=(J._localRoot||this._root).uuid;if(E.delete(G),X.length===0)K.delete(W);this._removeInactiveBindingsForAction(J)}_removeInactiveBindingsForAction(J){let Q=J._propertyBindings;for(let Z=0,$=Q.length;Z!==$;++Z){let W=Q[Z];if(--W.referenceCount===0)this._removeInactiveBinding(W)}}_lendAction(J){let Q=this._actions,Z=J._cacheIndex,$=this._nActiveActions++,W=Q[$];J._cacheIndex=$,Q[$]=J,W._cacheIndex=Z,Q[Z]=W}_takeBackAction(J){let Q=this._actions,Z=J._cacheIndex,$=--this._nActiveActions,W=Q[$];J._cacheIndex=$,Q[$]=J,W._cacheIndex=Z,Q[Z]=W}_addInactiveBinding(J,Q,Z){let $=this._bindingsByRootAndName,W=this._bindings,K=$.get(Q);if(K===void 0)K=new Map,$.set(Q,K);K.set(Z,J),J._cacheIndex=W.length,W.push(J)}_removeInactiveBinding(J){let Q=this._bindings,Z=J.binding,$=Z.rootNode.uuid,W=Z.path,K=this._bindingsByRootAndName,H=K.get($),X=Q[Q.length-1],Y=J._cacheIndex;if(X._cacheIndex=Y,Q[Y]=X,Q.pop(),H.delete(W),H.size===0)K.delete($)}_lendBinding(J){let Q=this._bindings,Z=J._cacheIndex,$=this._nActiveBindings++,W=Q[$];J._cacheIndex=$,Q[$]=J,W._cacheIndex=Z,Q[Z]=W}_takeBackBinding(J){let Q=this._bindings,Z=J._cacheIndex,$=--this._nActiveBindings,W=Q[$];J._cacheIndex=$,Q[$]=J,W._cacheIndex=Z,Q[Z]=W}_lendControlInterpolant(){let J=this._controlInterpolants,Q=this._nActiveControlInterpolants++,Z=J[Q];if(Z===void 0)Z=new GZ(new Float32Array(2),new Float32Array(2),1,fq),Z.__cacheIndex=Q,J[Q]=Z;return Z}_takeBackControlInterpolant(J){let Q=this._controlInterpolants,Z=J.__cacheIndex,$=--this._nActiveControlInterpolants,W=Q[$];J.__cacheIndex=$,Q[$]=J,W.__cacheIndex=Z,Q[Z]=W}clipAction(J,Q,Z){let $=Q||this._root,W=$.uuid,K=typeof J==="string"?b6.findByName($,J):J,H=K!==null?K.uuid:J,X=this._actionsByClip.get(H),Y=null;if(Z===void 0)if(K!==null)Z=K.blendMode;else Z=2500;if(X!==void 0){let E=X.actionByRoot.get(W);if(E!==void 0&&E.blendMode===Z)return E;if(Y=X.knownActions[0],K===null)K=Y._clip}if(K===null)return null;let U=new IK(this,K,Q,Z);return this._bindAction(U,Y),this._addInactiveAction(U,H,W),U}existingAction(J,Q){let Z=Q||this._root,$=Z.uuid,W=typeof J==="string"?b6.findByName(Z,J):J,K=W?W.uuid:J,H=this._actionsByClip.get(K);if(H!==void 0)return H.actionByRoot.get($)||null;return null}stopAllAction(){let J=this._actions,Q=this._nActiveActions;for(let Z=Q-1;Z>=0;--Z)J[Z].stop();return this}update(J){J*=this.timeScale;let Q=this._actions,Z=this._nActiveActions,$=this.time+=J,W=Math.sign(J),K=this._accuIndex^=1;for(let Y=0;Y!==Z;++Y)Q[Y]._update($,J,W,K);let H=this._bindings,X=this._nActiveBindings;for(let Y=0;Y!==X;++Y)H[Y].apply(K);return this}setTime(J){this.time=0;for(let Q=0;Q<this._actions.length;Q++)this._actions[Q].time=0,this._actions[Q]._loopCount=-1;return this.update(J)}getRoot(){return this._root}uncacheClip(J){let Q=this._actions,Z=J.uuid,$=this._actionsByClip,W=$.get(Z);if(W!==void 0){let K=W.knownActions;for(let H=0,X=K.length;H!==X;++H){let Y=K[H];this._deactivateAction(Y);let U=Y._cacheIndex,E=Q[Q.length-1];Y._cacheIndex=null,Y._byClipCacheIndex=null,E._cacheIndex=U,Q[U]=E,Q.pop(),this._removeInactiveBindingsForAction(Y)}$.delete(Z)}}uncacheRoot(J){let Q=J.uuid,Z=this._actionsByClip;for(let K of Z.values()){let H=K.actionByRoot.get(Q);if(H!==void 0)this._deactivateAction(H),this._removeInactiveAction(H)}let $=this._bindingsByRootAndName,W=$.get(Q);if(W!==void 0)for(let K of W.values())K.restoreOriginalState(),this._removeInactiveBinding(K)}uncacheAction(J,Q){let Z=this.existingAction(J,Q);if(Z!==null)this._deactivateAction(Z),this._removeInactiveAction(Z)}}class UY extends vQ{constructor(J=1,Q=1,Z=1,$={}){super(J,Q,$);this.isRenderTarget3D=!0,this.depth=Z;for(let W=0;W<this.textures.length;W++){let K=new S7(null,J,Q,Z);K.isRenderTargetTexture=!0,K.renderTarget=this,this.textures[W]=K}this._setTextureOptions($)}}class zK{constructor(J){this.value=J}clone(){return new zK(this.value.clone===void 0?this.value:this.value.clone())}}var yq=0;class GY extends T9{constructor(){super();this.isUniformsGroup=!0,Object.defineProperty(this,"id",{value:yq++}),this.name="",this.usage=35044,this.uniforms=[]}add(J){return this.uniforms.push(J),this}remove(J){let Q=this.uniforms.indexOf(J);if(Q!==-1)this.uniforms.splice(Q,1);return this}setName(J){return this.name=J,this}setUsage(J){return this.usage=J,this}dispose(){this.dispatchEvent({type:"dispose"})}copy(J){this.name=J.name,this.usage=J.usage;let Q=J.uniforms;this.uniforms.length=0;for(let Z=0,$=Q.length;Z<$;Z++){let W=Q[Z];if(Array.isArray(W))this.uniforms.push(W.map((K)=>K.clone()));else this.uniforms.push(W.clone())}return this}clone(){return new this.constructor().copy(this)}}class NY{constructor(J,Q,Z,$,W,K=!1){this.isGLBufferAttribute=!0,this.name="",this.buffer=J,this.type=Q,this.itemSize=Z,this.elementSize=$,this.count=W,this.normalized=K,this.version=0}set needsUpdate(J){if(J===!0)this.version++}setBuffer(J){return this.buffer=J,this}setType(J,Q){return this.type=J,this.elementSize=Q,this}setItemSize(J){return this.itemSize=J,this}setCount(J){return this.count=J,this}}var I5=new u0;class RZ{constructor(J,Q,Z=0,$=1/0){this.ray=new $6(J,Q),this.near=Z,this.far=$,this.camera=null,this.layers=new j7,this.params={Mesh:{},Line:{threshold:1},LOD:{},Points:{threshold:1},Sprite:{}}}set(J,Q){this.ray.set(J,Q)}setFromCamera(J,Q){if(Q.isPerspectiveCamera)this.ray.origin.setFromMatrixPosition(Q.matrixWorld),this.ray.direction.set(J.x,J.y,0.5).unproject(Q).sub(this.ray.origin).normalize(),this.camera=Q;else if(Q.isOrthographicCamera)this.ray.origin.set(J.x,J.y,Q.projectionMatrix.elements[14]).unproject(Q),this.ray.direction.set(0,0,-1).transformDirection(Q.matrixWorld),this.camera=Q;else m0("Raycaster: Unsupported camera type: "+Q.type)}setFromXRController(J){return I5.identity().extractRotation(J.matrixWorld),this.ray.origin.setFromMatrixPosition(J.matrixWorld),this.ray.direction.set(0,0,-1).applyMatrix4(I5),this}intersectObject(J,Q=!0,Z=[]){return TH(J,this,Z,Q),Z.sort(z5),Z}intersectObjects(J,Q=!0,Z=[]){for(let $=0,W=J.length;$<W;$++)TH(J[$],this,Z,Q);return Z.sort(z5),Z}}function z5(J,Q){return J.distance-Q.distance}function TH(J,Q,Z,$){let W=!0;if(J.layers.test(Q.layers)){if(J.raycast(Q,Z)===!1)W=!1}if(W===!0&&$===!0){let K=J.children;for(let H=0,X=K.length;H<X;H++)TH(K[H],Q,Z,!0)}}class EY{constructor(J=!0){this.autoStart=J,this.startTime=0,this.oldTime=0,this.elapsedTime=0,this.running=!1,k0("Clock: This module has been deprecated. Please use THREE.Timer instead.")}start(){this.startTime=performance.now(),this.oldTime=this.startTime,this.elapsedTime=0,this.running=!0}stop(){this.getElapsedTime(),this.running=!1,this.autoStart=!1}getElapsedTime(){return this.getDelta(),this.elapsedTime}getDelta(){let J=0;if(this.autoStart&&!this.running)return this.start(),0;if(this.running){let Q=performance.now();J=(Q-this.oldTime)/1000,this.oldTime=Q,this.elapsedTime+=J}return J}}class FY{constructor(J=1,Q=0,Z=0){this.radius=J,this.phi=Q,this.theta=Z}set(J,Q,Z){return this.radius=J,this.phi=Q,this.theta=Z,this}copy(J){return this.radius=J.radius,this.phi=J.phi,this.theta=J.theta,this}makeSafe(){return this.phi=a0(this.phi,0.000001,Math.PI-0.000001),this}setFromVector3(J){return this.setFromCartesianCoords(J.x,J.y,J.z)}setFromCartesianCoords(J,Q,Z){if(this.radius=Math.sqrt(J*J+Q*Q+Z*Z),this.radius===0)this.theta=0,this.phi=0;else this.theta=Math.atan2(J,Z),this.phi=Math.acos(a0(Q/this.radius,-1,1));return this}clone(){return new this.constructor().copy(this)}}class qY{constructor(J=1,Q=0,Z=0){this.radius=J,this.theta=Q,this.y=Z}set(J,Q,Z){return this.radius=J,this.theta=Q,this.y=Z,this}copy(J){return this.radius=J.radius,this.theta=J.theta,this.y=J.y,this}setFromVector3(J){return this.setFromCartesianCoords(J.x,J.y,J.z)}setFromCartesianCoords(J,Q,Z){return this.radius=Math.sqrt(J*J+Z*Z),this.theta=Math.atan2(J,Z),this.y=Q,this}clone(){return new this.constructor().copy(this)}}class DY{static{this.prototype.isMatrix2=!0}constructor(J,Q,Z,$){if(this.elements=[1,0,0,1],J!==void 0)this.set(J,Q,Z,$)}identity(){return this.set(1,0,0,1),this}fromArray(J,Q=0){for(let Z=0;Z<4;Z++)this.elements[Z]=J[Z+Q];return this}set(J,Q,Z,$){let W=this.elements;return W[0]=J,W[2]=Q,W[1]=Z,W[3]=$,this}}var _5=new J0;class _K{constructor(J=new J0(1/0,1/0),Q=new J0(-1/0,-1/0)){this.isBox2=!0,this.min=J,this.max=Q}set(J,Q){return this.min.copy(J),this.max.copy(Q),this}setFromPoints(J){this.makeEmpty();for(let Q=0,Z=J.length;Q<Z;Q++)this.expandByPoint(J[Q]);return this}setFromCenterAndSize(J,Q){let Z=_5.copy(Q).multiplyScalar(0.5);return this.min.copy(J).sub(Z),this.max.copy(J).add(Z),this}clone(){return new this.constructor().copy(this)}copy(J){return this.min.copy(J.min),this.max.copy(J.max),this}makeEmpty(){return this.min.x=this.min.y=1/0,this.max.x=this.max.y=-1/0,this}isEmpty(){return this.max.x<this.min.x||this.max.y<this.min.y}getCenter(J){return this.isEmpty()?J.set(0,0):J.addVectors(this.min,this.max).multiplyScalar(0.5)}getSize(J){return this.isEmpty()?J.set(0,0):J.subVectors(this.max,this.min)}expandByPoint(J){return this.min.min(J),this.max.max(J),this}expandByVector(J){return this.min.sub(J),this.max.add(J),this}expandByScalar(J){return this.min.addScalar(-J),this.max.addScalar(J),this}containsPoint(J){return J.x>=this.min.x&&J.x<=this.max.x&&J.y>=this.min.y&&J.y<=this.max.y}containsBox(J){return this.min.x<=J.min.x&&J.max.x<=this.max.x&&this.min.y<=J.min.y&&J.max.y<=this.max.y}getParameter(J,Q){return Q.set((J.x-this.min.x)/(this.max.x-this.min.x),(J.y-this.min.y)/(this.max.y-this.min.y))}intersectsBox(J){return J.max.x>=this.min.x&&J.min.x<=this.max.x&&J.max.y>=this.min.y&&J.min.y<=this.max.y}clampPoint(J,Q){return Q.copy(J).clamp(this.min,this.max)}distanceToPoint(J){return this.clampPoint(J,_5).distanceTo(J)}intersect(J){if(this.min.max(J.min),this.max.min(J.max),this.isEmpty())this.makeEmpty();return this}union(J){return this.min.min(J.min),this.max.max(J.max),this}translate(J){return this.min.add(J),this.max.add(J),this}equals(J){return J.min.equals(this.min)&&J.max.equals(this.max)}}var P5=new C,_$=new C,D7=new C,O7=new C,IH=new C,bq=new C,hq=new C;class OY{constructor(J=new C,Q=new C){this.start=J,this.end=Q}set(J,Q){return this.start.copy(J),this.end.copy(Q),this}copy(J){return this.start.copy(J.start),this.end.copy(J.end),this}getCenter(J){return J.addVectors(this.start,this.end).multiplyScalar(0.5)}delta(J){return J.subVectors(this.end,this.start)}distanceSq(){return this.start.distanceToSquared(this.end)}distance(){return this.start.distanceTo(this.end)}at(J,Q){return this.delta(Q).multiplyScalar(J).add(this.start)}closestPointToPointParameter(J,Q){P5.subVectors(J,this.start),_$.subVectors(this.end,this.start);let Z=_$.dot(_$);if(Z===0)return 0;let W=_$.dot(P5)/Z;if(Q)W=a0(W,0,1);return W}closestPointToPoint(J,Q,Z){let $=this.closestPointToPointParameter(J,Q);return this.delta(Z).multiplyScalar($).add(this.start)}distanceSqToLine3(J,Q=bq,Z=hq){let W,K,H=this.start,X=J.start,Y=this.end,U=J.end;D7.subVectors(Y,H),O7.subVectors(U,X),IH.subVectors(H,X);let E=D7.dot(D7),G=O7.dot(O7),N=O7.dot(IH);if(E<=0.00000000000000010000000000000001&&G<=0.00000000000000010000000000000001)return Q.copy(H),Z.copy(X),Q.distanceToSquared(Z);if(E<=0.00000000000000010000000000000001)W=0,K=N/G,K=a0(K,0,1);else{let F=D7.dot(IH);if(G<=0.00000000000000010000000000000001)K=0,W=a0(-F/E,0,1);else{let q=D7.dot(O7),R=E*G-q*q;if(R!==0)W=a0((q*N-F*G)/R,0,1);else W=0;if(K=(q*W+N)/G,K<0)K=0,W=a0(-F/E,0,1);else if(K>1)K=1,W=a0((q-F)/E,0,1)}}return Q.copy(H).addScaledVector(D7,W),Z.copy(X).addScaledVector(O7,K),Q.distanceToSquared(Z)}applyMatrix4(J){return this.start.applyMatrix4(J),this.end.applyMatrix4(J),this}equals(J){return J.start.equals(this.start)&&J.end.equals(this.end)}clone(){return new this.constructor().copy(this)}}var A5=new C;class MY extends BJ{constructor(J,Q){super();this.light=J,this.matrixAutoUpdate=!1,this.color=Q,this.type="SpotLightHelper";let Z=new i0,$=[0,0,0,0,0,1,0,0,0,1,0,1,0,0,0,-1,0,1,0,0,0,0,1,1,0,0,0,0,-1,1];for(let K=0,H=1,X=32;K<X;K++,H++){let Y=K/X*Math.PI*2,U=H/X*Math.PI*2;$.push(Math.cos(Y),Math.sin(Y),1,Math.cos(U),Math.sin(U),1)}Z.setAttribute("position",new q0($,3));let W=new Q9({fog:!1,toneMapped:!1});this.cone=new m9(Z,W),this.add(this.cone),this.update()}dispose(){super.dispose(),this.cone.geometry.dispose(),this.cone.material.dispose()}update(){if(this.light.updateWorldMatrix(!0,!1),this.light.target.updateWorldMatrix(!0,!1),this.parent)this.parent.updateWorldMatrix(!0),this.matrix.copy(this.parent.matrixWorld).invert().multiply(this.light.matrixWorld);else this.matrix.copy(this.light.matrixWorld);this.matrixWorldNeedsUpdate=!0;let J=this.light.distance?this.light.distance:1000,Q=J*Math.tan(this.light.angle);if(this.cone.scale.set(Q,Q,J),A5.setFromMatrixPosition(this.light.target.matrixWorld),this.cone.lookAt(A5),this.color!==void 0)this.cone.material.color.set(this.color);else this.cone.material.color.copy(this.light.color)}}var o8=new C,P$=new u0,zH=new u0;class RY extends m9{constructor(J){let Q=FN(J),Z=new i0,$=[],W=[];for(let Y=0;Y<Q.length;Y++){let U=Q[Y];if(U.parent&&U.parent.isBone)$.push(0,0,0),$.push(0,0,0),W.push(0,0,0),W.push(0,0,0)}Z.setAttribute("position",new q0($,3)),Z.setAttribute("color",new q0(W,3));let K=new Q9({vertexColors:!0,depthTest:!1,depthWrite:!1,toneMapped:!1,transparent:!0});super(Z,K);this.isSkeletonHelper=!0,this.type="SkeletonHelper",this.root=J,this.bones=Q,this.matrix=J.matrixWorld,this.matrixAutoUpdate=!1;let H=new S0(255),X=new S0(65280);this.setColors(H,X)}updateMatrixWorld(J){let Q=this.bones,Z=this.geometry,$=Z.getAttribute("position");zH.copy(this.root.matrixWorld).invert();for(let W=0,K=0;W<Q.length;W++){let H=Q[W];if(H.parent&&H.parent.isBone)P$.multiplyMatrices(zH,H.matrixWorld),o8.setFromMatrixPosition(P$),$.setXYZ(K,o8.x,o8.y,o8.z),P$.multiplyMatrices(zH,H.parent.matrixWorld),o8.setFromMatrixPosition(P$),$.setXYZ(K+1,o8.x,o8.y,o8.z),K+=2}Z.getAttribute("position").needsUpdate=!0,super.updateMatrixWorld(J)}setColors(J,Q){let $=this.geometry.getAttribute("color");for(let W=0;W<$.count;W+=2)$.setXYZ(W,J.r,J.g,J.b),$.setXYZ(W+1,Q.r,Q.g,Q.b);return $.needsUpdate=!0,this}dispose(){super.dispose(),this.geometry.dispose(),this.material.dispose()}}function FN(J){let Q=[];if(J.isBone===!0)Q.push(J);for(let Z=0;Z<J.children.length;Z++)Q.push(...FN(J.children[Z]));return Q}class VY extends FJ{constructor(J,Q,Z){let $=new W6(Q,4,2),W=new S8({wireframe:!0,fog:!1,toneMapped:!1});super($,W);this.light=J,this.color=Z,this.type="PointLightHelper",this.matrix=this.light.matrixWorld,this.matrixAutoUpdate=!1,this.update()}dispose(){super.dispose(),this.geometry.dispose(),this.material.dispose()}update(){if(this.matrixWorldNeedsUpdate=!0,this.light.updateWorldMatrix(!0,!1),this.color!==void 0)this.material.color.set(this.color);else this.material.color.copy(this.light.color)}}var xq=new C,k5=new S0,C5=new S0;class LY extends BJ{constructor(J,Q,Z){super();this.light=J,this.matrix=J.matrixWorld,this.matrixAutoUpdate=!1,this.color=Z,this.type="HemisphereLightHelper";let $=new g7(Q);if($.rotateY(Math.PI*0.5),this.material=new S8({wireframe:!0,fog:!1,toneMapped:!1}),this.color===void 0)this.material.vertexColors=!0;let W=$.getAttribute("position"),K=new Float32Array(W.count*3);$.setAttribute("color",new EJ(K,3)),this.add(new FJ($,this.material)),this.update()}dispose(){super.dispose(),this.children[0].geometry.dispose(),this.children[0].material.dispose()}update(){let J=this.children[0];if(this.color!==void 0)this.material.color.set(this.color);else{let Q=J.geometry.getAttribute("color");k5.copy(this.light.color),C5.copy(this.light.groundColor);for(let Z=0,$=Q.count;Z<$;Z++){let W=Z<$/2?k5:C5;Q.setXYZ(Z,W.r,W.g,W.b)}Q.needsUpdate=!0}this.matrixWorldNeedsUpdate=!0,this.light.updateWorldMatrix(!0,!1),J.lookAt(xq.setFromMatrixPosition(this.light.matrixWorld).negate())}}class BY extends m9{constructor(J=10,Q=10,Z=4473924,$=8947848){Z=new S0(Z),$=new S0($);let W=Q/2,K=J/Q,H=J/2,X=[],Y=[];for(let G=0,N=0,F=-H;G<=Q;G++,F+=K){X.push(-H,0,F,H,0,F),X.push(F,0,-H,F,0,H);let q=G===W?Z:$;q.toArray(Y,N),N+=3,q.toArray(Y,N),N+=3,q.toArray(Y,N),N+=3,q.toArray(Y,N),N+=3}let U=new i0;U.setAttribute("position",new q0(X,3)),U.setAttribute("color",new q0(Y,3));let E=new Q9({vertexColors:!0,toneMapped:!1});super(U,E);this.type="GridHelper"}dispose(){super.dispose(),this.geometry.dispose(),this.material.dispose()}}class IY extends m9{constructor(J=10,Q=16,Z=8,$=64,W=4473924,K=8947848){W=new S0(W),K=new S0(K);let H=[],X=[];if(Q>1)for(let E=0;E<Q;E++){let G=E/Q*(Math.PI*2),N=Math.sin(G)*J,F=Math.cos(G)*J;H.push(0,0,0),H.push(N,0,F);let q=E&1?W:K;X.push(q.r,q.g,q.b),X.push(q.r,q.g,q.b)}for(let E=0;E<Z;E++){let G=E&1?W:K,N=J-J/Z*E;for(let F=0;F<$;F++){let q=F/$*(Math.PI*2),R=Math.sin(q)*N,O=Math.cos(q)*N;H.push(R,0,O),X.push(G.r,G.g,G.b),q=(F+1)/$*(Math.PI*2),R=Math.sin(q)*N,O=Math.cos(q)*N,H.push(R,0,O),X.push(G.r,G.g,G.b)}}let Y=new i0;Y.setAttribute("position",new q0(H,3)),Y.setAttribute("color",new q0(X,3));let U=new Q9({vertexColors:!0,toneMapped:!1});super(Y,U);this.type="PolarGridHelper"}dispose(){super.dispose(),this.geometry.dispose(),this.material.dispose()}}var T5=new C,A$=new C,w5=new C;class zY extends BJ{constructor(J,Q,Z){super();if(this.light=J,this.matrix=J.matrixWorld,this.matrixAutoUpdate=!1,this.color=Z,this.type="DirectionalLightHelper",Q===void 0)Q=1;let $=new i0;$.setAttribute("position",new q0([-Q,Q,0,Q,Q,0,Q,-Q,0,-Q,-Q,0,-Q,Q,0],3));let W=new Q9({fog:!1,toneMapped:!1});this.lightPlane=new F8($,W),this.add(this.lightPlane),$=new i0,$.setAttribute("position",new q0([0,0,0,0,0,1],3)),this.targetLine=new F8($,W),this.add(this.targetLine),this.update()}dispose(){super.dispose(),this.lightPlane.geometry.dispose(),this.lightPlane.material.dispose(),this.targetLine.geometry.dispose(),this.targetLine.material.dispose()}update(){if(this.matrixWorldNeedsUpdate=!0,this.light.updateWorldMatrix(!0,!1),this.light.target.updateWorldMatrix(!0,!1),T5.setFromMatrixPosition(this.light.matrixWorld),A$.setFromMatrixPosition(this.light.target.matrixWorld),w5.subVectors(A$,T5),this.lightPlane.lookAt(A$),this.color!==void 0)this.lightPlane.material.color.set(this.color),this.targetLine.material.color.set(this.color);else this.lightPlane.material.color.copy(this.light.color),this.targetLine.material.color.copy(this.light.color);this.targetLine.lookAt(A$),this.targetLine.scale.z=w5.length()}}var k$=new C,bJ=new u7;class _Y extends m9{constructor(J){let Q=new i0,Z=new Q9({color:16777215,vertexColors:!0,toneMapped:!1}),$=[],W=[],K={};H("n1","n2"),H("n2","n4"),H("n4","n3"),H("n3","n1"),H("f1","f2"),H("f2","f4"),H("f4","f3"),H("f3","f1"),H("n1","f1"),H("n2","f2"),H("n3","f3"),H("n4","f4"),H("p","n1"),H("p","n2"),H("p","n3"),H("p","n4"),H("u1","u2"),H("u2","u3"),H("u3","u1"),H("c","t"),H("p","c"),H("cn1","cn2"),H("cn3","cn4"),H("cf1","cf2"),H("cf3","cf4");function H(F,q){X(F),X(q)}function X(F){if($.push(0,0,0),W.push(0,0,0),K[F]===void 0)K[F]=[];K[F].push($.length/3-1)}Q.setAttribute("position",new q0($,3)),Q.setAttribute("color",new q0(W,3));super(Q,Z);if(this.type="CameraHelper",this.camera=J,this.camera.updateProjectionMatrix)this.camera.updateProjectionMatrix();this.matrix=J.matrixWorld,this.matrixAutoUpdate=!1,this.pointMap=K,this.update();let Y=new S0(16755200),U=new S0(16711680),E=new S0(43775),G=new S0(16777215),N=new S0(3355443);this.setColors(Y,U,E,G,N)}setColors(J,Q,Z,$,W){let H=this.geometry.getAttribute("color");return H.setXYZ(0,J.r,J.g,J.b),H.setXYZ(1,J.r,J.g,J.b),H.setXYZ(2,J.r,J.g,J.b),H.setXYZ(3,J.r,J.g,J.b),H.setXYZ(4,J.r,J.g,J.b),H.setXYZ(5,J.r,J.g,J.b),H.setXYZ(6,J.r,J.g,J.b),H.setXYZ(7,J.r,J.g,J.b),H.setXYZ(8,J.r,J.g,J.b),H.setXYZ(9,J.r,J.g,J.b),H.setXYZ(10,J.r,J.g,J.b),H.setXYZ(11,J.r,J.g,J.b),H.setXYZ(12,J.r,J.g,J.b),H.setXYZ(13,J.r,J.g,J.b),H.setXYZ(14,J.r,J.g,J.b),H.setXYZ(15,J.r,J.g,J.b),H.setXYZ(16,J.r,J.g,J.b),H.setXYZ(17,J.r,J.g,J.b),H.setXYZ(18,J.r,J.g,J.b),H.setXYZ(19,J.r,J.g,J.b),H.setXYZ(20,J.r,J.g,J.b),H.setXYZ(21,J.r,J.g,J.b),H.setXYZ(22,J.r,J.g,J.b),H.setXYZ(23,J.r,J.g,J.b),H.setXYZ(24,Q.r,Q.g,Q.b),H.setXYZ(25,Q.r,Q.g,Q.b),H.setXYZ(26,Q.r,Q.g,Q.b),H.setXYZ(27,Q.r,Q.g,Q.b),H.setXYZ(28,Q.r,Q.g,Q.b),H.setXYZ(29,Q.r,Q.g,Q.b),H.setXYZ(30,Q.r,Q.g,Q.b),H.setXYZ(31,Q.r,Q.g,Q.b),H.setXYZ(32,Z.r,Z.g,Z.b),H.setXYZ(33,Z.r,Z.g,Z.b),H.setXYZ(34,Z.r,Z.g,Z.b),H.setXYZ(35,Z.r,Z.g,Z.b),H.setXYZ(36,Z.r,Z.g,Z.b),H.setXYZ(37,Z.r,Z.g,Z.b),H.setXYZ(38,$.r,$.g,$.b),H.setXYZ(39,$.r,$.g,$.b),H.setXYZ(40,W.r,W.g,W.b),H.setXYZ(41,W.r,W.g,W.b),H.setXYZ(42,W.r,W.g,W.b),H.setXYZ(43,W.r,W.g,W.b),H.setXYZ(44,W.r,W.g,W.b),H.setXYZ(45,W.r,W.g,W.b),H.setXYZ(46,W.r,W.g,W.b),H.setXYZ(47,W.r,W.g,W.b),H.setXYZ(48,W.r,W.g,W.b),H.setXYZ(49,W.r,W.g,W.b),H.needsUpdate=!0,this}update(){let J=this.geometry,Q=this.pointMap,Z=1,$=1,W,K;if(bJ.projectionMatrixInverse.copy(this.camera.projectionMatrixInverse),this.camera.reversedDepth===!0)W=1,K=0;else if(this.camera.coordinateSystem===2000)W=-1,K=1;else if(this.camera.coordinateSystem===2001)W=0,K=1;else throw Error("THREE.CameraHelper.update(): Invalid coordinate system: "+this.camera.coordinateSystem);xJ("c",Q,J,bJ,0,0,W),xJ("t",Q,J,bJ,0,0,K),xJ("n1",Q,J,bJ,-1,-1,W),xJ("n2",Q,J,bJ,1,-1,W),xJ("n3",Q,J,bJ,-1,1,W),xJ("n4",Q,J,bJ,1,1,W),xJ("f1",Q,J,bJ,-1,-1,K),xJ("f2",Q,J,bJ,1,-1,K),xJ("f3",Q,J,bJ,-1,1,K),xJ("f4",Q,J,bJ,1,1,K),xJ("u1",Q,J,bJ,0.7,1.1,W),xJ("u2",Q,J,bJ,-0.7,1.1,W),xJ("u3",Q,J,bJ,0,2,W),xJ("cf1",Q,J,bJ,-1,0,K),xJ("cf2",Q,J,bJ,1,0,K),xJ("cf3",Q,J,bJ,0,-1,K),xJ("cf4",Q,J,bJ,0,1,K),xJ("cn1",Q,J,bJ,-1,0,W),xJ("cn2",Q,J,bJ,1,0,W),xJ("cn3",Q,J,bJ,0,-1,W),xJ("cn4",Q,J,bJ,0,1,W),J.getAttribute("position").needsUpdate=!0}dispose(){super.dispose(),this.geometry.dispose(),this.material.dispose()}}function xJ(J,Q,Z,$,W,K,H){k$.set(W,K,H).unproject($);let X=Q[J];if(X!==void 0){let Y=Z.getAttribute("position");for(let U=0,E=X.length;U<E;U++)Y.setXYZ(X[U],k$.x,k$.y,k$.z)}}var C$=new oJ;class PY extends m9{constructor(J,Q=16776960){let Z=new Uint16Array([0,1,1,2,2,3,3,0,4,5,5,6,6,7,7,4,0,4,1,5,2,6,3,7]),$=new Float32Array(24),W=new i0;W.setIndex(new EJ(Z,1)),W.setAttribute("position",new EJ($,3));super(W,new Q9({color:Q,toneMapped:!1}));this.object=J,this.type="BoxHelper",this.matrixAutoUpdate=!1,this.update()}update(){if(this.object!==void 0)C$.setFromObject(this.object);if(C$.isEmpty())return;let{min:J,max:Q}=C$,Z=this.geometry.attributes.position,$=Z.array;$[0]=Q.x,$[1]=Q.y,$[2]=Q.z,$[3]=J.x,$[4]=Q.y,$[5]=Q.z,$[6]=J.x,$[7]=J.y,$[8]=Q.z,$[9]=Q.x,$[10]=J.y,$[11]=Q.z,$[12]=Q.x,$[13]=Q.y,$[14]=J.z,$[15]=J.x,$[16]=Q.y,$[17]=J.z,$[18]=J.x,$[19]=J.y,$[20]=J.z,$[21]=Q.x,$[22]=J.y,$[23]=J.z,Z.needsUpdate=!0,this.geometry.computeBoundingSphere()}setFromObject(J){return this.object=J,this.update(),this}copy(J,Q){return super.copy(J,Q),this.object=J.object,this}dispose(){super.dispose(),this.geometry.dispose(),this.material.dispose()}}class AY extends m9{constructor(J,Q=16776960){let Z=new Uint16Array([0,1,1,2,2,3,3,0,4,5,5,6,6,7,7,4,0,4,1,5,2,6,3,7]),$=[1,1,1,-1,1,1,-1,-1,1,1,-1,1,1,1,-1,-1,1,-1,-1,-1,-1,1,-1,-1],W=new i0;W.setIndex(new EJ(Z,1)),W.setAttribute("position",new q0($,3));super(W,new Q9({color:Q,toneMapped:!1}));this.box=J,this.type="Box3Helper",this.geometry.computeBoundingSphere()}updateMatrixWorld(J){let Q=this.box;if(Q.isEmpty())return;Q.getCenter(this.position),Q.getSize(this.scale),this.scale.multiplyScalar(0.5),super.updateMatrixWorld(J)}dispose(){super.dispose(),this.geometry.dispose(),this.material.dispose()}}class kY extends F8{constructor(J,Q=1,Z=16776960){let $=Z,W=[1,-1,0,-1,1,0,-1,-1,0,1,1,0,-1,1,0,-1,-1,0,1,-1,0,1,1,0],K=new i0;K.setAttribute("position",new q0(W,3)),K.computeBoundingSphere();super(K,new Q9({color:$,toneMapped:!1}));this.type="PlaneHelper",this.plane=J,this.size=Q;let H=[1,1,0,-1,1,0,-1,-1,0,1,1,0,-1,-1,0,1,-1,0],X=new i0;X.setAttribute("position",new q0(H,3)),X.computeBoundingSphere(),this.add(new FJ(X,new S8({color:$,opacity:0.2,transparent:!0,depthWrite:!1,toneMapped:!1})))}updateMatrixWorld(J){this.position.set(0,0,0),this.scale.set(0.5*this.size,0.5*this.size,1),this.lookAt(this.plane.normal),this.translateZ(-this.plane.constant),super.updateMatrixWorld(J)}dispose(){super.dispose(),this.geometry.dispose(),this.material.dispose(),this.children[0].geometry.dispose(),this.children[0].material.dispose()}}var S5=new C,T$,_H;class CY extends BJ{constructor(J=new C(0,0,1),Q=new C(0,0,0),Z=1,$=16776960,W=Z*0.2,K=W*0.2){super();if(this.type="ArrowHelper",T$===void 0)T$=new i0,T$.setAttribute("position",new q0([0,0,0,0,1,0],3)),_H=new x7(0.5,1,5,1),_H.translate(0,-0.5,0);this.position.copy(Q),this.line=new F8(T$,new Q9({color:$,toneMapped:!1})),this.line.matrixAutoUpdate=!1,this.add(this.line),this.cone=new FJ(_H,new S8({color:$,toneMapped:!1})),this.cone.matrixAutoUpdate=!1,this.add(this.cone),this.setDirection(J),this.setLength(Z,W,K)}setDirection(J){if(J.y>0.99999)this.quaternion.set(0,0,0,1);else if(J.y<-0.99999)this.quaternion.set(1,0,0,0);else{S5.set(J.z,0,-J.x).normalize();let Q=Math.acos(J.y);this.quaternion.setFromAxisAngle(S5,Q)}}setLength(J,Q=J*0.2,Z=Q*0.2){this.line.scale.set(1,Math.max(0.0001,J-Q),1),this.line.updateMatrix(),this.cone.scale.set(Z,Q,Z),this.cone.position.y=J,this.cone.updateMatrix()}setColor(J){this.line.material.color.set(J),this.cone.material.color.set(J)}copy(J){return super.copy(J,!1),this.line.copy(J.line),this.cone.copy(J.cone),this}dispose(){super.dispose(),this.line.geometry.dispose(),this.line.material.dispose(),this.cone.geometry.dispose(),this.cone.material.dispose()}}class TY extends m9{constructor(J=1){let Q=[0,0,0,J,0,0,0,0,0,0,J,0,0,0,0,0,0,J],Z=[1,0,0,1,0.6,0,0,1,0,0.6,1,0,0,0,1,0,0.6,1],$=new i0;$.setAttribute("position",new q0(Q,3)),$.setAttribute("color",new q0(Z,3));let W=new Q9({vertexColors:!0,toneMapped:!1});super($,W);this.type="AxesHelper"}setColors(J,Q,Z){let $=new S0,W=this.geometry.attributes.color.array;return $.set(J),$.toArray(W,0),$.toArray(W,3),$.set(Q),$.toArray(W,6),$.toArray(W,9),$.set(Z),$.toArray(W,12),$.toArray(W,15),this.geometry.attributes.color.needsUpdate=!0,this}dispose(){super.dispose(),this.geometry.dispose(),this.material.dispose()}}class wY{constructor(){this.type="ShapePath",this.color=new S0,this.subPaths=[],this.currentPath=null,this.userData={}}moveTo(J,Q){return this.currentPath=new f6,this.subPaths.push(this.currentPath),this.currentPath.moveTo(J,Q),this}lineTo(J,Q){return this.currentPath.lineTo(J,Q),this}quadraticCurveTo(J,Q,Z,$){return this.currentPath.quadraticCurveTo(J,Q,Z,$),this}bezierCurveTo(J,Q,Z,$,W,K){return this.currentPath.bezierCurveTo(J,Q,Z,$,W,K),this}splineThru(J){return this.currentPath.splineThru(J),this}toShapes(){function J(X,Y){let U=!1,E=Y.length;for(let G=0,N=E-1;G<E;N=G++){let F=Y[G],q=Y[N];if(F.y>X.y!==q.y>X.y&&X.x<(q.x-F.x)*(X.y-F.y)/(q.y-F.y)+F.x)U=!U}return U}function Q(X,Y){let U=Y.getCenter(new J0);if(J(U,X))return U;let E=U.y,G=[],N=X.length;for(let F=0;F<N;F++){let q=X[F],R=X[(F+1)%N];if(q.y>E!==R.y>E){let O=q.x+(E-q.y)*(R.x-q.x)/(R.y-q.y);G.push(O)}}if(G.length>1)G.sort((F,q)=>F-q),U.x=(G[0]+G[1])/2;return U}let Z=this.userData.style&&this.userData.style.fillRule||"nonzero";if(Z!=="nonzero"&&Z!=="evenodd")k0('Fill-rule "'+Z+'" is not supported, falling back to "nonzero".'),Z="nonzero";let $=Z==="nonzero"?(X)=>X!==0:(X)=>(X&1)!==0,W=[];for(let X of this.subPaths){let Y=X.getPoints();if(Y.length<3)continue;let U=F9.area(Y);if(U===0)continue;let E=new _K;for(let G=0;G<Y.length;G++)E.expandByPoint(Y[G]);W.push({subPath:X,points:Y,boundingBox:E,interiorPoint:Q(Y,E),absArea:Math.abs(U),winding:U<0?-1:1,container:null,exclude:!1,role:null})}W.sort((X,Y)=>Y.absArea-X.absArea);for(let X=0;X<W.length;X++){let Y=W[X],U=0;for(let E=X-1;E>=0;E--){let G=W[E];if(!G.boundingBox.containsBox(Y.boundingBox))continue;if(!J(Y.interiorPoint,G.points))continue;Y.container=G.exclude?G.container:G,U=G.winding,Y.winding+=U;break}if($(Y.winding)===$(U))Y.exclude=!0}for(let X of W){if(X.exclude)continue;X.role=X.container===null||X.container.role==="hole"?"outer":"hole"}let K=[],H=new Map;for(let X of W){if(X.exclude||X.role!=="outer")continue;let Y=new v8;Y.curves=X.subPath.curves,K.push(Y),H.set(X,Y)}for(let X of W){if(X.exclude||X.role!=="hole")continue;let Y=H.get(X.container);if(!Y)continue;let U=new f6;U.curves=X.subPath.curves,Y.holes.push(U)}return K}}class SY extends T9{constructor(J,Q=null){super();this.object=J,this.domElement=Q,this.enabled=!0,this.state=-1,this.keys={},this.mouseButtons={LEFT:null,MIDDLE:null,RIGHT:null},this.touches={ONE:null,TWO:null}}connect(J){if(this.domElement!==null)this.disconnect();this.domElement=J}disconnect(){}dispose(){}update(){}}var k8=pq();function pq(){let J=new ArrayBuffer(4),Q=new Float32Array(J),Z=new Uint32Array(J),$=new Uint32Array(512),W=new Uint32Array(512);for(let Y=0;Y<256;++Y){let U=Y-127;if(U<-27)$[Y]=0,$[Y|256]=32768,W[Y]=24,W[Y|256]=24;else if(U<-14)$[Y]=1024>>-U-14,$[Y|256]=1024>>-U-14|32768,W[Y]=-U-1,W[Y|256]=-U-1;else if(U<=15)$[Y]=U+15<<10,$[Y|256]=U+15<<10|32768,W[Y]=13,W[Y|256]=13;else if(U<128)$[Y]=31744,$[Y|256]=64512,W[Y]=24,W[Y|256]=24;else $[Y]=31744,$[Y|256]=64512,W[Y]=13,W[Y|256]=13}let K=new Uint32Array(2048),H=new Uint32Array(64),X=new Uint32Array(64);for(let Y=1;Y<1024;++Y){let U=Y<<13,E=0;while((U&8388608)===0)U<<=1,E-=8388608;U&=-8388609,E+=947912704,K[Y]=U|E}for(let Y=1024;Y<2048;++Y)K[Y]=939524096+(Y-1024<<13);for(let Y=1;Y<31;++Y)H[Y]=Y<<23;H[31]=1199570944,H[32]=2147483648;for(let Y=33;Y<63;++Y)H[Y]=2147483648+(Y-32<<23);H[63]=3347054592;for(let Y=1;Y<64;++Y)if(Y!==32)X[Y]=1024;return{floatView:Q,uint32View:Z,baseTable:$,shiftTable:W,mantissaTable:K,exponentTable:H,offsetTable:X}}function gq(J){if(Math.abs(J)>65504)k0("DataUtils.toHalfFloat(): Value out of range.");J=a0(J,-65504,65504),k8.floatView[0]=J;let Q=k8.uint32View[0],Z=Q>>23&511;return k8.baseTable[Z]+((Q&8388607)>>k8.shiftTable[Z])}function mq(J){let Q=J>>10;return k8.uint32View[0]=k8.mantissaTable[k8.offsetTable[Q]+(J&1023)]+k8.exponentTable[Q],k8.floatView[0]}class n7{static toHalfFloat(J){return gq(J)}static fromHalfFloat(J){return mq(J)}}function lq(J,Q){let Z=J.image&&J.image.width?J.image.width/J.image.height:1;if(Z>Q)J.repeat.x=1,J.repeat.y=Z/Q,J.offset.x=0,J.offset.y=(1-J.repeat.y)/2;else J.repeat.x=Q/Z,J.repeat.y=1,J.offset.x=(1-J.repeat.x)/2,J.offset.y=0;return J}function dq(J,Q){let Z=J.image&&J.image.width?J.image.width/J.image.height:1;if(Z>Q)J.repeat.x=Q/Z,J.repeat.y=1,J.offset.x=(1-J.repeat.x)/2,J.offset.y=0;else J.repeat.x=1,J.repeat.y=Z/Q,J.offset.x=0,J.offset.y=(1-J.repeat.y)/2;return J}function uq(J){return J.repeat.x=1,J.repeat.y=1,J.offset.x=0,J.offset.y=0,J}function PK(J,Q,Z,$){let W=cq($);switch(Z){case 1021:return J*Q;case 1028:return J*Q/W.components*W.byteLength;case 1029:return J*Q/W.components*W.byteLength;case 1030:return J*Q*2/W.components*W.byteLength;case 1031:return J*Q*2/W.components*W.byteLength;case 1022:return J*Q*3/W.components*W.byteLength;case 1023:return J*Q*4/W.components*W.byteLength;case 1033:return J*Q*4/W.components*W.byteLength;case 33776:case 33777:return Math.floor((J+3)/4)*Math.floor((Q+3)/4)*8;case 33778:case 33779:return Math.floor((J+3)/4)*Math.floor((Q+3)/4)*16;case 35841:case 35843:return Math.max(J,16)*Math.max(Q,8)/4;case 35840:case 35842:return Math.max(J,8)*Math.max(Q,8)/2;case 36196:case 37492:case 37488:case 37489:return Math.floor((J+3)/4)*Math.floor((Q+3)/4)*8;case 37496:case 37490:case 37491:return Math.floor((J+3)/4)*Math.floor((Q+3)/4)*16;case 37808:return Math.floor((J+3)/4)*Math.floor((Q+3)/4)*16;case 37809:return Math.floor((J+4)/5)*Math.floor((Q+3)/4)*16;case 37810:return Math.floor((J+4)/5)*Math.floor((Q+4)/5)*16;case 37811:return Math.floor((J+5)/6)*Math.floor((Q+4)/5)*16;case 37812:return Math.floor((J+5)/6)*Math.floor((Q+5)/6)*16;case 37813:return Math.floor((J+7)/8)*Math.floor((Q+4)/5)*16;case 37814:return Math.floor((J+7)/8)*Math.floor((Q+5)/6)*16;case 37815:return Math.floor((J+7)/8)*Math.floor((Q+7)/8)*16;case 37816:return Math.floor((J+9)/10)*Math.floor((Q+4)/5)*16;case 37817:return Math.floor((J+9)/10)*Math.floor((Q+5)/6)*16;case 37818:return Math.floor((J+9)/10)*Math.floor((Q+7)/8)*16;case 37819:return Math.floor((J+9)/10)*Math.floor((Q+9)/10)*16;case 37820:return Math.floor((J+11)/12)*Math.floor((Q+9)/10)*16;case 37821:return Math.floor((J+11)/12)*Math.floor((Q+11)/12)*16;case 36492:case 36494:case 36495:return Math.ceil(J/4)*Math.ceil(Q/4)*16;case 36283:case 36284:return Math.ceil(J/4)*Math.ceil(Q/4)*8;case 36285:case 36286:return Math.ceil(J/4)*Math.ceil(Q/4)*16}throw Error(`Unable to determine texture byte length for ${Z} format.`)}function cq(J){switch(J){case 1009:case 1010:return{byteLength:1,components:1};case 1012:case 1011:case 1016:return{byteLength:2,components:1};case 1017:case 1018:return{byteLength:2,components:4};case 1014:case 1013:case 1015:return{byteLength:4,components:1};case 35902:case 35899:return{byteLength:4,components:3}}throw Error(`THREE.TextureUtils: Unknown texture type ${J}.`)}class jY{static contain(J,Q){return lq(J,Q)}static cover(J,Q){return dq(J,Q)}static fill(J){return uq(J)}static getByteLength(J,Q,Z,$){return PK(J,Q,Z,$)}}if(typeof __THREE_DEVTOOLS__<"u")__THREE_DEVTOOLS__.dispatchEvent(new CustomEvent("register",{detail:{revision:"188"}}));if(typeof window<"u")if(window.__THREE__)k0("WARNING: Multiple instances of Three.js being imported.");else window.__THREE__="188";function yN(){let J=null,Q=!1,Z=null,$=null;function W(K,H){$=J.requestAnimationFrame(W),Z(K,H)}return{start:function(){if(Q===!0)return;if(Z===null)return;if(J===null)return;$=J.requestAnimationFrame(W),Q=!0},stop:function(){if(J!==null)J.cancelAnimationFrame($);Q=!1},setAnimationLoop:function(K){Z=K},setContext:function(K){J=K}}}function nq(J){let Q=new WeakMap;function Z(Y,U){let{array:E,usage:G}=Y,N=E.byteLength,F=J.createBuffer();J.bindBuffer(U,F),J.bufferData(U,E,G),Y.onUploadCallback();let q;if(E instanceof Float32Array)q=J.FLOAT;else if(typeof Float16Array<"u"&&E instanceof Float16Array)q=J.HALF_FLOAT;else if(E instanceof Uint16Array)q=J.UNSIGNED_SHORT;else if(E instanceof Int16Array)q=J.SHORT;else if(E instanceof Uint32Array)q=J.UNSIGNED_INT;else if(E instanceof Int32Array)q=J.INT;else if(E instanceof Int8Array)q=J.BYTE;else if(E instanceof Uint8Array)q=J.UNSIGNED_BYTE;else if(E instanceof Uint8ClampedArray)q=J.UNSIGNED_BYTE;else throw Error("THREE.WebGLAttributes: Unsupported buffer data format: "+E);return{buffer:F,type:q,bytesPerElement:E.BYTES_PER_ELEMENT,version:Y.version,size:N}}function $(Y,U,E){let{array:G,updateRanges:N}=U;if(J.bindBuffer(E,Y),N.length===0)J.bufferSubData(E,0,G);else{N.sort(W);let F=0;for(let q=1;q<N.length;q++){let R=N[F],O=N[q];if(O.start<=R.start+R.count+1)R.count=Math.max(R.count,O.start+O.count-R.start);else++F,N[F]=O}N.length=F+1;for(let q=0,R=N.length;q<R;q++){let O=N[q];J.bufferSubData(E,O.start*G.BYTES_PER_ELEMENT,G,O.start,O.count)}U.clearUpdateRanges()}U.onUploadCallback()}function W(Y,U){return Y.start-U.start}function K(Y){if(Y.isInterleavedBufferAttribute)Y=Y.data;return Q.get(Y)}function H(Y){if(Y.isInterleavedBufferAttribute)Y=Y.data;let U=Q.get(Y);if(U)J.deleteBuffer(U.buffer),Q.delete(Y)}function X(Y,U){if(Y.isInterleavedBufferAttribute)Y=Y.data;if(Y.isGLBufferAttribute){let G=Q.get(Y);if(!G||G.version<Y.version)Q.set(Y,{buffer:Y.buffer,type:Y.type,bytesPerElement:Y.elementSize,version:Y.version});return}let E=Q.get(Y);if(E===void 0)Q.set(Y,Z(Y,U));else if(E.version<Y.version){if(E.size!==Y.array.byteLength)throw Error("THREE.WebGLAttributes: The size of the buffer attribute's array buffer does not match the original size. Resizing buffer attributes is not supported.");$(E.buffer,Y,U),E.version=Y.version}}return{get:K,remove:H,update:X}}var sq=`#ifdef USE_ALPHAHASH
	if ( diffuseColor.a < getAlphaHashThreshold( vPosition ) ) discard;
#endif`,iq=`#ifdef USE_ALPHAHASH
	const float ALPHA_HASH_SCALE = 0.05;
	float hash2D( vec2 value ) {
		return fract( 1.0e4 * sin( 17.0 * value.x + 0.1 * value.y ) * ( 0.1 + abs( sin( 13.0 * value.y + value.x ) ) ) );
	}
	float hash3D( vec3 value ) {
		return hash2D( vec2( hash2D( value.xy ), value.z ) );
	}
	float getAlphaHashThreshold( vec3 position ) {
		float maxDeriv = max(
			length( dFdx( position.xyz ) ),
			length( dFdy( position.xyz ) )
		);
		float pixScale = 1.0 / ( ALPHA_HASH_SCALE * maxDeriv );
		vec2 pixScales = vec2(
			exp2( floor( log2( pixScale ) ) ),
			exp2( ceil( log2( pixScale ) ) )
		);
		vec2 alpha = vec2(
			hash3D( floor( pixScales.x * position.xyz ) ),
			hash3D( floor( pixScales.y * position.xyz ) )
		);
		float lerpFactor = fract( log2( pixScale ) );
		float x = ( 1.0 - lerpFactor ) * alpha.x + lerpFactor * alpha.y;
		float a = min( lerpFactor, 1.0 - lerpFactor );
		vec3 cases = vec3(
			x * x / ( 2.0 * a * ( 1.0 - a ) ),
			( x - 0.5 * a ) / ( 1.0 - a ),
			1.0 - ( ( 1.0 - x ) * ( 1.0 - x ) / ( 2.0 * a * ( 1.0 - a ) ) )
		);
		float threshold = ( x < ( 1.0 - a ) )
			? ( ( x < a ) ? cases.x : cases.y )
			: cases.z;
		return clamp( threshold , 1.0e-6, 1.0 );
	}
#endif`,oq=`#ifdef USE_ALPHAMAP
	diffuseColor.a *= texture2D( alphaMap, vAlphaMapUv ).g;
#endif`,aq=`#ifdef USE_ALPHAMAP
	uniform sampler2D alphaMap;
#endif`,rq=`#ifdef USE_ALPHATEST
	#ifdef ALPHA_TO_COVERAGE
	diffuseColor.a = smoothstep( alphaTest, alphaTest + fwidth( diffuseColor.a ), diffuseColor.a );
	if ( diffuseColor.a == 0.0 ) discard;
	#else
	if ( diffuseColor.a < alphaTest ) discard;
	#endif
#endif`,tq=`#ifdef USE_ALPHATEST
	uniform float alphaTest;
#endif`,eq=`#ifdef USE_AOMAP
	float ambientOcclusion = ( texture2D( aoMap, vAoMapUv ).r - 1.0 ) * aoMapIntensity + 1.0;
	#if defined( STANDARD )
		reflectedLight.indirectDiffuse *= computeMultiBounceOcclusion( ambientOcclusion, material.diffuseContribution );
	#else
		reflectedLight.indirectDiffuse *= ambientOcclusion;
	#endif
	#if defined( USE_CLEARCOAT ) 
		clearcoatSpecularIndirect *= computeSpecularOcclusion( saturate( dot( geometryClearcoatNormal, geometryViewDir ) ), ambientOcclusion, material.clearcoatRoughness );
	#endif
	#if defined( USE_SHEEN ) 
		sheenSpecularIndirect *= ambientOcclusion;
	#endif
	#if defined( STANDARD )
		float dotNV = saturate( dot( geometryNormal, geometryViewDir ) );
		float specularOcclusion = computeSpecularOcclusion( dotNV, ambientOcclusion, material.roughness );
		reflectedLight.indirectSpecular *= computeMultiBounceOcclusion( specularOcclusion, material.specularColorBlended );
	#endif
#endif`,J1=`#ifdef USE_AOMAP
	uniform sampler2D aoMap;
	uniform float aoMapIntensity;
#endif`,Q1=`#ifdef USE_BATCHING
	#if ! defined( GL_ANGLE_multi_draw )
	#define gl_DrawID _gl_DrawID
	uniform int _gl_DrawID;
	#endif
	uniform highp sampler2D batchingTexture;
	uniform highp usampler2D batchingIdTexture;
	mat4 getBatchingMatrix( const in float i ) {
		int size = textureSize( batchingTexture, 0 ).x;
		int j = int( i ) * 4;
		int x = j % size;
		int y = j / size;
		vec4 v1 = texelFetch( batchingTexture, ivec2( x, y ), 0 );
		vec4 v2 = texelFetch( batchingTexture, ivec2( x + 1, y ), 0 );
		vec4 v3 = texelFetch( batchingTexture, ivec2( x + 2, y ), 0 );
		vec4 v4 = texelFetch( batchingTexture, ivec2( x + 3, y ), 0 );
		return mat4( v1, v2, v3, v4 );
	}
	float getIndirectIndex( const in int i ) {
		int size = textureSize( batchingIdTexture, 0 ).x;
		int x = i % size;
		int y = i / size;
		return float( texelFetch( batchingIdTexture, ivec2( x, y ), 0 ).r );
	}
#endif
#ifdef USE_BATCHING_COLOR
	uniform sampler2D batchingColorTexture;
	vec4 getBatchingColor( const in float i ) {
		int size = textureSize( batchingColorTexture, 0 ).x;
		int j = int( i );
		int x = j % size;
		int y = j / size;
		return texelFetch( batchingColorTexture, ivec2( x, y ), 0 );
	}
#endif`,Z1=`#ifdef USE_BATCHING
	mat4 batchingMatrix = getBatchingMatrix( getIndirectIndex( gl_DrawID ) );
#endif`,$1=`vec3 transformed = vec3( position );
#ifdef USE_ALPHAHASH
	vPosition = vec3( position );
#endif`,W1=`vec3 objectNormal = vec3( normal );
#ifdef USE_TANGENT
	vec3 objectTangent = vec3( tangent.xyz );
#endif`,K1=`float G_BlinnPhong_Implicit( ) {
	return 0.25;
}
float D_BlinnPhong( const in float shininess, const in float dotNH ) {
	return RECIPROCAL_PI * ( shininess * 0.5 + 1.0 ) * pow( dotNH, shininess );
}
vec3 BRDF_BlinnPhong( const in vec3 lightDir, const in vec3 viewDir, const in vec3 normal, const in vec3 specularColor, const in float shininess ) {
	vec3 halfDir = normalize( lightDir + viewDir );
	float dotNH = saturate( dot( normal, halfDir ) );
	float dotVH = saturate( dot( viewDir, halfDir ) );
	vec3 F = F_Schlick( specularColor, 1.0, dotVH );
	float G = G_BlinnPhong_Implicit( );
	float D = D_BlinnPhong( shininess, dotNH );
	return F * ( G * D );
} // validated`,H1=`#ifdef USE_IRIDESCENCE
	const mat3 XYZ_TO_REC709 = mat3(
		 3.2404542, -0.9692660,  0.0556434,
		-1.5371385,  1.8760108, -0.2040259,
		-0.4985314,  0.0415560,  1.0572252
	);
	vec3 Fresnel0ToIor( vec3 fresnel0 ) {
		vec3 sqrtF0 = sqrt( fresnel0 );
		return ( vec3( 1.0 ) + sqrtF0 ) / ( vec3( 1.0 ) - sqrtF0 );
	}
	vec3 IorToFresnel0( vec3 transmittedIor, float incidentIor ) {
		return pow2( ( transmittedIor - vec3( incidentIor ) ) / ( transmittedIor + vec3( incidentIor ) ) );
	}
	float IorToFresnel0( float transmittedIor, float incidentIor ) {
		return pow2( ( transmittedIor - incidentIor ) / ( transmittedIor + incidentIor ));
	}
	vec3 evalSensitivity( float OPD, vec3 shift ) {
		float phase = 2.0 * PI * OPD * 1.0e-9;
		vec3 val = vec3( 5.4856e-13, 4.4201e-13, 5.2481e-13 );
		vec3 pos = vec3( 1.6810e+06, 1.7953e+06, 2.2084e+06 );
		vec3 var = vec3( 4.3278e+09, 9.3046e+09, 6.6121e+09 );
		vec3 xyz = val * sqrt( 2.0 * PI * var ) * cos( pos * phase + shift ) * exp( - pow2( phase ) * var );
		xyz.x += 9.7470e-14 * sqrt( 2.0 * PI * 4.5282e+09 ) * cos( 2.2399e+06 * phase + shift[ 0 ] ) * exp( - 4.5282e+09 * pow2( phase ) );
		xyz /= 1.0685e-7;
		vec3 rgb = XYZ_TO_REC709 * xyz;
		return rgb;
	}
	vec3 evalIridescence( float outsideIOR, float eta2, float cosTheta1, float thinFilmThickness, vec3 baseF0 ) {
		vec3 I;
		float iridescenceIOR = mix( outsideIOR, eta2, smoothstep( 0.0, 0.03, thinFilmThickness ) );
		float sinTheta2Sq = pow2( outsideIOR / iridescenceIOR ) * ( 1.0 - pow2( cosTheta1 ) );
		float cosTheta2Sq = 1.0 - sinTheta2Sq;
		if ( cosTheta2Sq < 0.0 ) {
			return vec3( 1.0 );
		}
		float cosTheta2 = sqrt( cosTheta2Sq );
		float R0 = IorToFresnel0( iridescenceIOR, outsideIOR );
		float R12 = F_Schlick( R0, 1.0, cosTheta1 );
		float T121 = 1.0 - R12;
		float phi12 = 0.0;
		if ( iridescenceIOR < outsideIOR ) phi12 = PI;
		float phi21 = PI - phi12;
		vec3 baseIOR = Fresnel0ToIor( clamp( baseF0, 0.0, 0.9999 ) );		vec3 R1 = IorToFresnel0( baseIOR, iridescenceIOR );
		vec3 R23 = F_Schlick( R1, 1.0, cosTheta2 );
		vec3 phi23 = vec3( 0.0 );
		if ( baseIOR[ 0 ] < iridescenceIOR ) phi23[ 0 ] = PI;
		if ( baseIOR[ 1 ] < iridescenceIOR ) phi23[ 1 ] = PI;
		if ( baseIOR[ 2 ] < iridescenceIOR ) phi23[ 2 ] = PI;
		float OPD = 2.0 * iridescenceIOR * thinFilmThickness * cosTheta2;
		vec3 phi = vec3( phi21 ) + phi23;
		vec3 R123 = clamp( R12 * R23, 1e-5, 0.9999 );
		vec3 r123 = sqrt( R123 );
		vec3 Rs = pow2( T121 ) * R23 / ( vec3( 1.0 ) - R123 );
		vec3 C0 = R12 + Rs;
		I = C0;
		vec3 Cm = Rs - T121;
		for ( int m = 1; m <= 2; ++ m ) {
			Cm *= r123;
			vec3 Sm = 2.0 * evalSensitivity( float( m ) * OPD, float( m ) * phi );
			I += Cm * Sm;
		}
		return max( I, vec3( 0.0 ) );
	}
#endif`,X1=`#ifdef USE_BUMPMAP
	uniform sampler2D bumpMap;
	uniform float bumpScale;
	vec2 dHdxy_fwd() {
		vec2 dSTdx = dFdx( vBumpMapUv );
		vec2 dSTdy = dFdy( vBumpMapUv );
		float Hll = bumpScale * texture2D( bumpMap, vBumpMapUv ).x;
		float dBx = bumpScale * texture2D( bumpMap, vBumpMapUv + dSTdx ).x - Hll;
		float dBy = bumpScale * texture2D( bumpMap, vBumpMapUv + dSTdy ).x - Hll;
		return vec2( dBx, dBy );
	}
	vec3 perturbNormalArb( vec3 surf_pos, vec3 surf_norm, vec2 dHdxy, float faceDirection ) {
		vec3 vSigmaX = normalize( dFdx( surf_pos.xyz ) );
		vec3 vSigmaY = normalize( dFdy( surf_pos.xyz ) );
		vec3 vN = surf_norm;
		vec3 R1 = cross( vSigmaY, vN );
		vec3 R2 = cross( vN, vSigmaX );
		float fDet = dot( vSigmaX, R1 ) * faceDirection;
		vec3 vGrad = sign( fDet ) * ( dHdxy.x * R1 + dHdxy.y * R2 );
		return normalize( abs( fDet ) * surf_norm - vGrad );
	}
#endif`,Y1=`#if NUM_CLIPPING_PLANES > 0
	vec4 plane;
	#ifdef ALPHA_TO_COVERAGE
		float distanceToPlane, distanceGradient;
		float clipOpacity = 1.0;
		#pragma unroll_loop_start
		for ( int i = 0; i < UNION_CLIPPING_PLANES; i ++ ) {
			plane = clippingPlanes[ i ];
			distanceToPlane = - dot( vClipPosition, plane.xyz ) + plane.w;
			distanceGradient = fwidth( distanceToPlane ) / 2.0;
			clipOpacity *= smoothstep( - distanceGradient, distanceGradient, distanceToPlane );
			if ( clipOpacity == 0.0 ) discard;
		}
		#pragma unroll_loop_end
		#if UNION_CLIPPING_PLANES < NUM_CLIPPING_PLANES
			float unionClipOpacity = 1.0;
			#pragma unroll_loop_start
			for ( int i = UNION_CLIPPING_PLANES; i < NUM_CLIPPING_PLANES; i ++ ) {
				plane = clippingPlanes[ i ];
				distanceToPlane = - dot( vClipPosition, plane.xyz ) + plane.w;
				distanceGradient = fwidth( distanceToPlane ) / 2.0;
				unionClipOpacity *= 1.0 - smoothstep( - distanceGradient, distanceGradient, distanceToPlane );
			}
			#pragma unroll_loop_end
			clipOpacity *= 1.0 - unionClipOpacity;
		#endif
		diffuseColor.a *= clipOpacity;
		if ( diffuseColor.a == 0.0 ) discard;
	#else
		#pragma unroll_loop_start
		for ( int i = 0; i < UNION_CLIPPING_PLANES; i ++ ) {
			plane = clippingPlanes[ i ];
			if ( dot( vClipPosition, plane.xyz ) > plane.w ) discard;
		}
		#pragma unroll_loop_end
		#if UNION_CLIPPING_PLANES < NUM_CLIPPING_PLANES
			bool clipped = true;
			#pragma unroll_loop_start
			for ( int i = UNION_CLIPPING_PLANES; i < NUM_CLIPPING_PLANES; i ++ ) {
				plane = clippingPlanes[ i ];
				clipped = ( dot( vClipPosition, plane.xyz ) > plane.w ) && clipped;
			}
			#pragma unroll_loop_end
			if ( clipped ) discard;
		#endif
	#endif
#endif`,U1=`#if NUM_CLIPPING_PLANES > 0
	varying vec3 vClipPosition;
	uniform vec4 clippingPlanes[ NUM_CLIPPING_PLANES ];
#endif`,G1=`#if NUM_CLIPPING_PLANES > 0
	varying vec3 vClipPosition;
#endif`,N1=`#if NUM_CLIPPING_PLANES > 0
	vClipPosition = - mvPosition.xyz;
#endif`,E1=`#if defined( USE_COLOR ) || defined( USE_COLOR_ALPHA )
	diffuseColor *= vColor;
#endif`,F1=`#if defined( USE_COLOR ) || defined( USE_COLOR_ALPHA )
	varying vec4 vColor;
#endif`,q1=`#if defined( USE_COLOR ) || defined( USE_COLOR_ALPHA ) || defined( USE_INSTANCING_COLOR ) || defined( USE_BATCHING_COLOR )
	varying vec4 vColor;
#endif`,D1=`#if defined( USE_COLOR ) || defined( USE_COLOR_ALPHA ) || defined( USE_INSTANCING_COLOR ) || defined( USE_BATCHING_COLOR )
	vColor = vec4( 1.0 );
#endif
#ifdef USE_COLOR_ALPHA
	vColor *= color;
#elif defined( USE_COLOR )
	vColor.rgb *= color;
#endif
#ifdef USE_INSTANCING_COLOR
	vColor.rgb *= instanceColor.rgb;
#endif
#ifdef USE_BATCHING_COLOR
	vColor *= getBatchingColor( getIndirectIndex( gl_DrawID ) );
#endif`,O1=`#define PI 3.141592653589793
#define PI2 6.283185307179586
#define PI_HALF 1.5707963267948966
#define RECIPROCAL_PI 0.3183098861837907
#define RECIPROCAL_PI2 0.15915494309189535
#define EPSILON 1e-6
#ifndef saturate
#define saturate( a ) clamp( a, 0.0, 1.0 )
#endif
#define whiteComplement( a ) ( 1.0 - saturate( a ) )
float pow2( const in float x ) { return x*x; }
vec3 pow2( const in vec3 x ) { return x*x; }
float pow3( const in float x ) { return x*x*x; }
float pow4( const in float x ) { float x2 = x*x; return x2*x2; }
float max3( const in vec3 v ) { return max( max( v.x, v.y ), v.z ); }
float average( const in vec3 v ) { return dot( v, vec3( 0.3333333 ) ); }
highp float rand( const in vec2 uv ) {
	const highp float a = 12.9898, b = 78.233, c = 43758.5453;
	highp float dt = dot( uv.xy, vec2( a,b ) ), sn = mod( dt, PI );
	return fract( sin( sn ) * c );
}
#ifdef HIGH_PRECISION
	float precisionSafeLength( vec3 v ) { return length( v ); }
#else
	float precisionSafeLength( vec3 v ) {
		float maxComponent = max3( abs( v ) );
		return length( v / maxComponent ) * maxComponent;
	}
#endif
struct IncidentLight {
	vec3 color;
	vec3 direction;
	bool visible;
};
struct ReflectedLight {
	vec3 directDiffuse;
	vec3 directSpecular;
	vec3 indirectDiffuse;
	vec3 indirectSpecular;
};
#ifdef USE_ALPHAHASH
	varying vec3 vPosition;
#endif
vec3 transformDirection( in vec3 dir, in mat4 matrix ) {
	return normalize( ( matrix * vec4( dir, 0.0 ) ).xyz );
}
#define inverseTransformDirection transformDirectionByInverseViewMatrix
vec3 transformNormalByInverseViewMatrix( in vec3 normal, in mat4 viewMatrix ) {
	return normalize( ( vec4( normal, 0.0 ) * viewMatrix ).xyz );
}
vec3 transformDirectionByInverseViewMatrix( in vec3 dir, in mat4 viewMatrix ) {
	return normalize( ( vec4( dir, 0.0 ) * viewMatrix ).xyz );
}
bool isPerspectiveMatrix( mat4 m ) {
	return m[ 2 ][ 3 ] == - 1.0;
}
vec2 equirectUv( in vec3 dir ) {
	float u = atan( dir.z, dir.x ) * RECIPROCAL_PI2 + 0.5;
	float v = asin( clamp( dir.y, - 1.0, 1.0 ) ) * RECIPROCAL_PI + 0.5;
	return vec2( u, v );
}
vec3 BRDF_Lambert( const in vec3 diffuseColor ) {
	return RECIPROCAL_PI * diffuseColor;
}
vec3 F_Schlick( const in vec3 f0, const in float f90, const in float dotVH ) {
	float fresnel = exp2( ( - 5.55473 * dotVH - 6.98316 ) * dotVH );
	return f0 * ( 1.0 - fresnel ) + ( f90 * fresnel );
}
float F_Schlick( const in float f0, const in float f90, const in float dotVH ) {
	float fresnel = exp2( ( - 5.55473 * dotVH - 6.98316 ) * dotVH );
	return f0 * ( 1.0 - fresnel ) + ( f90 * fresnel );
} // validated`,M1=`vec3 transformedNormal = objectNormal;
#ifdef USE_TANGENT
	vec3 transformedTangent = objectTangent;
#endif
#ifdef USE_BATCHING
	mat3 bm = mat3( batchingMatrix );
	transformedNormal /= vec3( dot( bm[ 0 ], bm[ 0 ] ), dot( bm[ 1 ], bm[ 1 ] ), dot( bm[ 2 ], bm[ 2 ] ) );
	transformedNormal = bm * transformedNormal;
	#ifdef USE_TANGENT
		transformedTangent = bm * transformedTangent;
	#endif
#endif
#ifdef USE_INSTANCING
	mat3 im = mat3( instanceMatrix );
	transformedNormal /= vec3( dot( im[ 0 ], im[ 0 ] ), dot( im[ 1 ], im[ 1 ] ), dot( im[ 2 ], im[ 2 ] ) );
	transformedNormal = im * transformedNormal;
	#ifdef USE_TANGENT
		transformedTangent = im * transformedTangent;
	#endif
#endif
transformedNormal = normalMatrix * transformedNormal;
#ifdef FLIP_SIDED
	transformedNormal = - transformedNormal;
#endif
#ifdef USE_TANGENT
	transformedTangent = ( modelViewMatrix * vec4( transformedTangent, 0.0 ) ).xyz;
#endif`,R1=`#ifdef USE_DISPLACEMENTMAP
	uniform sampler2D displacementMap;
	uniform float displacementScale;
	uniform float displacementBias;
#endif`,V1=`#ifdef USE_DISPLACEMENTMAP
	transformed += normalize( objectNormal ) * ( texture2D( displacementMap, vDisplacementMapUv ).x * displacementScale + displacementBias );
#endif`,L1=`#ifdef USE_EMISSIVEMAP
	vec4 emissiveColor = texture2D( emissiveMap, vEmissiveMapUv );
	#ifdef DECODE_VIDEO_TEXTURE_EMISSIVE
		emissiveColor = sRGBTransferEOTF( emissiveColor );
	#endif
	totalEmissiveRadiance *= emissiveColor.rgb;
#endif`,B1=`#ifdef USE_EMISSIVEMAP
	uniform sampler2D emissiveMap;
#endif`,I1="gl_FragColor = linearToOutputTexel( gl_FragColor );",z1=`vec4 LinearTransferOETF( in vec4 value ) {
	return value;
}
vec4 sRGBTransferEOTF( in vec4 value ) {
	return vec4( mix( pow( value.rgb * 0.9478672986 + vec3( 0.0521327014 ), vec3( 2.4 ) ), value.rgb * 0.0773993808, vec3( lessThanEqual( value.rgb, vec3( 0.04045 ) ) ) ), value.a );
}
vec4 sRGBTransferOETF( in vec4 value ) {
	return vec4( mix( pow( value.rgb, vec3( 0.41666 ) ) * 1.055 - vec3( 0.055 ), value.rgb * 12.92, vec3( lessThanEqual( value.rgb, vec3( 0.0031308 ) ) ) ), value.a );
}`,_1=`#ifdef USE_ENVMAP
	#ifdef ENV_WORLDPOS
		vec3 cameraToFrag;
		if ( isOrthographic ) {
			cameraToFrag = normalize( vec3( - viewMatrix[ 0 ][ 2 ], - viewMatrix[ 1 ][ 2 ], - viewMatrix[ 2 ][ 2 ] ) );
		} else {
			cameraToFrag = normalize( vWorldPosition - cameraPosition );
		}
		vec3 worldNormal = transformNormalByInverseViewMatrix( normal, viewMatrix );
		#ifdef ENVMAP_MODE_REFLECTION
			vec3 reflectVec = reflect( cameraToFrag, worldNormal );
		#else
			vec3 reflectVec = refract( cameraToFrag, worldNormal, refractionRatio );
		#endif
	#else
		vec3 reflectVec = vReflect;
	#endif
	#ifdef ENVMAP_TYPE_CUBE
		vec4 envColor = textureCube( envMap, envMapRotation * reflectVec );
		#ifdef ENVMAP_BLENDING_MULTIPLY
			outgoingLight = mix( outgoingLight, outgoingLight * envColor.xyz, specularStrength * reflectivity );
		#elif defined( ENVMAP_BLENDING_MIX )
			outgoingLight = mix( outgoingLight, envColor.xyz, specularStrength * reflectivity );
		#elif defined( ENVMAP_BLENDING_ADD )
			outgoingLight += envColor.xyz * specularStrength * reflectivity;
		#endif
	#endif
#endif`,P1=`#ifdef USE_ENVMAP
	uniform float envMapIntensity;
	uniform mat3 envMapRotation;
	uniform samplerCube envMap;
	#ifdef ENVMAP_TYPE_PMREM
		float roughnessToMip( const in float roughness ) {
			float r = clamp( roughness, 0.0, 1.0 );
			return ENVMAP_MAX_LOD * r * ( 2.0 - r );
		}
	#endif
#endif`,A1=`#ifdef USE_ENVMAP
	uniform float reflectivity;
	#if defined( USE_BUMPMAP ) || defined( USE_NORMALMAP ) || defined( PHONG ) || defined( LAMBERT )
		#define ENV_WORLDPOS
	#endif
	#ifdef ENV_WORLDPOS
		varying vec3 vWorldPosition;
		uniform float refractionRatio;
	#else
		varying vec3 vReflect;
	#endif
#endif`,k1=`#ifdef USE_ENVMAP
	#if defined( USE_BUMPMAP ) || defined( USE_NORMALMAP ) || defined( PHONG ) || defined( LAMBERT )
		#define ENV_WORLDPOS
	#endif
	#ifdef ENV_WORLDPOS
		
		varying vec3 vWorldPosition;
	#else
		varying vec3 vReflect;
		uniform float refractionRatio;
	#endif
#endif`,C1=`#ifdef USE_ENVMAP
	#ifdef ENV_WORLDPOS
		vWorldPosition = worldPosition.xyz;
	#else
		vec3 cameraToVertex;
		if ( isOrthographic ) {
			cameraToVertex = normalize( vec3( - viewMatrix[ 0 ][ 2 ], - viewMatrix[ 1 ][ 2 ], - viewMatrix[ 2 ][ 2 ] ) );
		} else {
			cameraToVertex = normalize( worldPosition.xyz - cameraPosition );
		}
		vec3 worldNormal = transformNormalByInverseViewMatrix( transformedNormal, viewMatrix );
		#ifdef ENVMAP_MODE_REFLECTION
			vReflect = reflect( cameraToVertex, worldNormal );
		#else
			vReflect = refract( cameraToVertex, worldNormal, refractionRatio );
		#endif
	#endif
#endif`,T1=`#ifdef USE_FOG
	vFogDepth = - mvPosition.z;
#endif`,w1=`#ifdef USE_FOG
	varying float vFogDepth;
#endif`,S1=`#ifdef USE_FOG
	#ifdef FOG_EXP2
		float fogFactor = 1.0 - exp( - fogDensity * fogDensity * vFogDepth * vFogDepth );
	#else
		float fogFactor = smoothstep( fogNear, fogFar, vFogDepth );
	#endif
	gl_FragColor.rgb = mix( gl_FragColor.rgb, fogColor, fogFactor );
#endif`,j1=`#ifdef USE_FOG
	uniform vec3 fogColor;
	varying float vFogDepth;
	#ifdef FOG_EXP2
		uniform float fogDensity;
	#else
		uniform float fogNear;
		uniform float fogFar;
	#endif
#endif`,v1=`#ifdef USE_GRADIENTMAP
	uniform sampler2D gradientMap;
#endif
vec3 getGradientIrradiance( vec3 normal, vec3 lightDirection ) {
	float dotNL = dot( normal, lightDirection );
	vec2 coord = vec2( dotNL * 0.5 + 0.5, 0.0 );
	#ifdef USE_GRADIENTMAP
		return vec3( textureLod( gradientMap, coord, 0.0 ).r );
	#else
		vec2 fw = fwidth( coord ) * 0.5;
		return mix( vec3( 0.7 ), vec3( 1.0 ), smoothstep( 0.7 - fw.x, 0.7 + fw.x, coord.x ) );
	#endif
}`,f1=`#ifdef USE_LIGHTMAP
	uniform sampler2D lightMap;
	uniform float lightMapIntensity;
#endif`,y1=`LambertMaterial material;
material.diffuseColor = diffuseColor.rgb;
material.specularStrength = specularStrength;`,b1=`varying vec3 vViewPosition;
struct LambertMaterial {
	vec3 diffuseColor;
	float specularStrength;
};
void RE_Direct_Lambert( const in IncidentLight directLight, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in LambertMaterial material, inout ReflectedLight reflectedLight ) {
	float dotNL = saturate( dot( geometryNormal, directLight.direction ) );
	vec3 irradiance = dotNL * directLight.color;
	reflectedLight.directDiffuse += irradiance * BRDF_Lambert( material.diffuseColor );
}
void RE_IndirectDiffuse_Lambert( const in vec3 irradiance, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in LambertMaterial material, inout ReflectedLight reflectedLight ) {
	reflectedLight.indirectDiffuse += irradiance * BRDF_Lambert( material.diffuseColor );
}
#define RE_Direct				RE_Direct_Lambert
#define RE_IndirectDiffuse		RE_IndirectDiffuse_Lambert`,h1=`uniform bool receiveShadow;
uniform vec3 ambientLightColor;
vec3 getAmbientLightIrradiance( const in vec3 ambientLightColor ) {
	vec3 irradiance = ambientLightColor;
	return irradiance;
}
float getDistanceAttenuation( const in float lightDistance, const in float cutoffDistance, const in float decayExponent ) {
	float distanceFalloff = 1.0 / max( pow( lightDistance, decayExponent ), 0.01 );
	if ( cutoffDistance > 0.0 ) {
		distanceFalloff *= pow2( saturate( 1.0 - pow4( lightDistance / cutoffDistance ) ) );
	}
	return distanceFalloff;
}
float getSpotAttenuation( const in float coneCosine, const in float penumbraCosine, const in float angleCosine ) {
	return smoothstep( coneCosine, penumbraCosine, angleCosine );
}
#if NUM_SUN_LIGHTS > 0
	struct SunLight {
		vec3 direction;
		vec3 color;
	};
	uniform SunLight sunLights[ NUM_SUN_LIGHTS ];
	void getSunLightInfo( const in SunLight sunLight, out IncidentLight light ) {
		light.color = sunLight.color;
		light.direction = sunLight.direction;
		light.visible = true;
	}
#endif
#if NUM_DIR_LIGHTS > 0
	struct DirectionalLight {
		vec3 direction;
		vec3 color;
	};
	uniform DirectionalLight directionalLights[ NUM_DIR_LIGHTS ];
	void getDirectionalLightInfo( const in DirectionalLight directionalLight, out IncidentLight light ) {
		light.color = directionalLight.color;
		light.direction = directionalLight.direction;
		light.visible = true;
	}
#endif
#if NUM_POINT_LIGHTS > 0
	struct PointLight {
		vec3 position;
		vec3 color;
		float distance;
		float decay;
	};
	uniform PointLight pointLights[ NUM_POINT_LIGHTS ];
	void getPointLightInfo( const in PointLight pointLight, const in vec3 geometryPosition, out IncidentLight light ) {
		vec3 lVector = pointLight.position - geometryPosition;
		light.direction = normalize( lVector );
		float lightDistance = length( lVector );
		light.color = pointLight.color;
		light.color *= getDistanceAttenuation( lightDistance, pointLight.distance, pointLight.decay );
		light.visible = ( light.color != vec3( 0.0 ) );
	}
#endif
#if NUM_SPOT_LIGHTS > 0
	struct SpotLight {
		vec3 position;
		vec3 direction;
		vec3 color;
		float distance;
		float decay;
		float coneCos;
		float penumbraCos;
	};
	uniform SpotLight spotLights[ NUM_SPOT_LIGHTS ];
	void getSpotLightInfo( const in SpotLight spotLight, const in vec3 geometryPosition, out IncidentLight light ) {
		vec3 lVector = spotLight.position - geometryPosition;
		light.direction = normalize( lVector );
		float angleCos = dot( light.direction, spotLight.direction );
		float spotAttenuation = getSpotAttenuation( spotLight.coneCos, spotLight.penumbraCos, angleCos );
		if ( spotAttenuation > 0.0 ) {
			float lightDistance = length( lVector );
			light.color = spotLight.color * spotAttenuation;
			light.color *= getDistanceAttenuation( lightDistance, spotLight.distance, spotLight.decay );
			light.visible = ( light.color != vec3( 0.0 ) );
		} else {
			light.color = vec3( 0.0 );
			light.visible = false;
		}
	}
#endif
#if NUM_RECT_AREA_LIGHTS > 0
	struct RectAreaLight {
		vec3 color;
		vec3 position;
		vec3 halfWidth;
		vec3 halfHeight;
	};
	uniform sampler2D ltc_1;	uniform sampler2D ltc_2;
	uniform RectAreaLight rectAreaLights[ NUM_RECT_AREA_LIGHTS ];
#endif
#if NUM_HEMI_LIGHTS > 0
	struct HemisphereLight {
		vec3 direction;
		vec3 skyColor;
		vec3 groundColor;
	};
	uniform HemisphereLight hemisphereLights[ NUM_HEMI_LIGHTS ];
	vec3 getHemisphereLightIrradiance( const in HemisphereLight hemiLight, const in vec3 normal ) {
		float dotNL = dot( normal, hemiLight.direction );
		float hemiDiffuseWeight = 0.5 * dotNL + 0.5;
		vec3 irradiance = mix( hemiLight.groundColor, hemiLight.skyColor, hemiDiffuseWeight );
		return irradiance;
	}
	vec3 getHemisphereLightRadiance( const in HemisphereLight hemiLight, const in vec3 radianceVec, const in float roughness ) {
		float alpha = pow2( roughness );
		float t = 2.0 * alpha / ( 1.0 + alpha );
		float dotRL = dot( radianceVec, hemiLight.direction );
		float pixelHalfWidth = 0.5 * length( vec2( dFdx( dotRL ), dFdy( dotRL ) ) );
		float lobeWidth2 = pow2( t ) * ( 1.0 - pow2( dotRL ) );
		float upper = sqrt( pow2( dotRL + pixelHalfWidth ) + lobeWidth2 );
		float lower = sqrt( pow2( dotRL - pixelHalfWidth ) + lobeWidth2 );
		float hemiSpecularWeight = saturate( dotRL / max( upper + lower, 2e-4 ) + 0.5 );
		return mix( hemiLight.groundColor, hemiLight.skyColor, hemiSpecularWeight ) * RECIPROCAL_PI;
	}
#endif
vec3 getIndirectLightRadiance( const in vec3 lookupVec, const in vec3 lookupNormal, const in float roughness ) {
	vec3 radiance = getAmbientLightIrradiance( ambientLightColor ) * RECIPROCAL_PI;
	#if ( NUM_HEMI_LIGHTS > 0 )
		vec3 radianceVec = normalize( mix( lookupVec, lookupNormal, pow4( roughness ) ) );
		#pragma unroll_loop_start
		for ( int i = 0; i < NUM_HEMI_LIGHTS; i ++ ) {
			radiance += getHemisphereLightRadiance( hemisphereLights[ i ], radianceVec, roughness );
		}
		#pragma unroll_loop_end
	#endif
	return radiance;
}
#include <lightprobes_pars_fragment>`,x1=`#ifdef USE_ANISOTROPY
	vec3 getAnisotropyBentNormal( const in vec3 viewDir, const in vec3 normal, const in float roughness, const in vec3 bitangent, const in float anisotropy ) {
		vec3 bentNormal = cross( bitangent, viewDir );
		bentNormal = normalize( cross( bentNormal, bitangent ) );
		return normalize( mix( bentNormal, normal, pow2( pow2( 1.0 - anisotropy * ( 1.0 - roughness ) ) ) ) );
	}
#endif
#ifdef USE_ENVMAP
	vec3 getIBLIrradiance( const in vec3 normal ) {
		#ifdef ENVMAP_TYPE_PMREM
			vec3 worldNormal = transformNormalByInverseViewMatrix( normal, viewMatrix );
			vec4 envMapColor = textureLod( envMap, envMapRotation * worldNormal, ENVMAP_MAX_LOD );
			return PI * envMapColor.rgb * envMapIntensity;
		#else
			return vec3( 0.0 );
		#endif
	}
	vec3 getIBLRadiance( const in vec3 viewDir, const in vec3 normal, const in float roughness ) {
		#ifdef ENVMAP_TYPE_PMREM
			vec3 reflectVec = reflect( - viewDir, normal );
			reflectVec = normalize( mix( reflectVec, normal, pow4( roughness ) ) );
			reflectVec = transformDirectionByInverseViewMatrix( reflectVec, viewMatrix );
			vec4 envMapColor = textureLod( envMap, envMapRotation * reflectVec, roughnessToMip( roughness ) );
			return envMapColor.rgb * envMapIntensity;
		#else
			return vec3( 0.0 );
		#endif
	}
	#ifdef USE_RETROREFLECTION
		vec3 getIBLRetroRadiance( const in vec3 viewDir, const in vec3 normal, const in float roughness ) {
			#ifdef ENVMAP_TYPE_PMREM
				vec3 retroVec = normalize( mix( viewDir, normal, pow4( roughness ) ) );
				retroVec = transformDirectionByInverseViewMatrix( retroVec, viewMatrix );
				vec4 envMapColor = textureLod( envMap, envMapRotation * retroVec, roughnessToMip( roughness ) );
				return envMapColor.rgb * envMapIntensity;
			#else
				return vec3( 0.0 );
			#endif
		}
	#endif
	#ifdef USE_ANISOTROPY
		vec3 getIBLAnisotropyRadiance( const in vec3 viewDir, const in vec3 normal, const in float roughness, const in vec3 bitangent, const in float anisotropy ) {
			#ifdef ENVMAP_TYPE_PMREM
				return getIBLRadiance( viewDir, getAnisotropyBentNormal( viewDir, normal, roughness, bitangent, anisotropy ), roughness );
			#else
				return vec3( 0.0 );
			#endif
		}
		#ifdef USE_RETROREFLECTION
			vec3 getIBLAnisotropyRetroRadiance( const in vec3 viewDir, const in vec3 normal, const in float roughness, const in vec3 bitangent, const in float anisotropy ) {
				#ifdef ENVMAP_TYPE_PMREM
					return getIBLRetroRadiance( viewDir, getAnisotropyBentNormal( viewDir, normal, roughness, bitangent, anisotropy ), roughness );
				#else
					return vec3( 0.0 );
				#endif
			}
		#endif
	#endif
#endif`,p1=`ToonMaterial material;
material.diffuseColor = diffuseColor.rgb;`,g1=`varying vec3 vViewPosition;
struct ToonMaterial {
	vec3 diffuseColor;
};
void RE_Direct_Toon( const in IncidentLight directLight, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in ToonMaterial material, inout ReflectedLight reflectedLight ) {
	vec3 irradiance = getGradientIrradiance( geometryNormal, directLight.direction ) * directLight.color;
	reflectedLight.directDiffuse += irradiance * BRDF_Lambert( material.diffuseColor );
}
void RE_IndirectDiffuse_Toon( const in vec3 irradiance, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in ToonMaterial material, inout ReflectedLight reflectedLight ) {
	reflectedLight.indirectDiffuse += irradiance * BRDF_Lambert( material.diffuseColor );
}
#define RE_Direct				RE_Direct_Toon
#define RE_IndirectDiffuse		RE_IndirectDiffuse_Toon`,m1=`BlinnPhongMaterial material;
material.diffuseColor = diffuseColor.rgb;
material.specularColor = specular;
material.specularShininess = shininess;
material.specularStrength = specularStrength;`,l1=`varying vec3 vViewPosition;
struct BlinnPhongMaterial {
	vec3 diffuseColor;
	vec3 specularColor;
	float specularShininess;
	float specularStrength;
};
void RE_Direct_BlinnPhong( const in IncidentLight directLight, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in BlinnPhongMaterial material, inout ReflectedLight reflectedLight ) {
	float dotNL = saturate( dot( geometryNormal, directLight.direction ) );
	vec3 irradiance = dotNL * directLight.color;
	reflectedLight.directDiffuse += irradiance * BRDF_Lambert( material.diffuseColor );
	reflectedLight.directSpecular += irradiance * BRDF_BlinnPhong( directLight.direction, geometryViewDir, geometryNormal, material.specularColor, material.specularShininess ) * material.specularStrength;
}
void RE_IndirectDiffuse_BlinnPhong( const in vec3 irradiance, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in BlinnPhongMaterial material, inout ReflectedLight reflectedLight ) {
	reflectedLight.indirectDiffuse += irradiance * BRDF_Lambert( material.diffuseColor );
}
#define RE_Direct				RE_Direct_BlinnPhong
#define RE_IndirectDiffuse		RE_IndirectDiffuse_BlinnPhong`,d1=`PhysicalMaterial material;
material.diffuseColor = diffuseColor.rgb;
material.diffuseContribution = diffuseColor.rgb * ( 1.0 - metalnessFactor );
material.metalness = metalnessFactor;
vec3 dxy = max( abs( dFdx( nonPerturbedNormal ) ), abs( dFdy( nonPerturbedNormal ) ) );
float geometryRoughness = max( max( dxy.x, dxy.y ), dxy.z );
material.roughness = max( roughnessFactor, 0.045 );
material.roughness += geometryRoughness;
material.roughness = min( material.roughness, 1.0 );
#ifdef USE_DIFFUSE_ROUGHNESS
	float diffuseRoughnessFactor = diffuseRoughness;
	#ifdef USE_DIFFUSE_ROUGHNESSMAP
		diffuseRoughnessFactor *= texture2D( diffuseRoughnessMap, vDiffuseRoughnessMapUv ).r;
	#endif
	material.diffuseRoughness = saturate( diffuseRoughnessFactor );
#endif
#ifdef IOR
	material.ior = ior;
	#ifdef USE_SPECULAR
		float specularIntensityFactor = specularIntensity;
		vec3 specularColorFactor = specularColor;
		#ifdef USE_SPECULAR_COLORMAP
			specularColorFactor *= texture2D( specularColorMap, vSpecularColorMapUv ).rgb;
		#endif
		#ifdef USE_SPECULAR_INTENSITYMAP
			specularIntensityFactor *= texture2D( specularIntensityMap, vSpecularIntensityMapUv ).a;
		#endif
		material.specularF90 = mix( specularIntensityFactor, 1.0, metalnessFactor );
	#else
		float specularIntensityFactor = 1.0;
		vec3 specularColorFactor = vec3( 1.0 );
		material.specularF90 = 1.0;
	#endif
	material.specularColor = min( pow2( ( material.ior - 1.0 ) / ( material.ior + 1.0 ) ) * specularColorFactor, vec3( 1.0 ) ) * specularIntensityFactor;
	material.specularColorBlended = mix( material.specularColor, diffuseColor.rgb, metalnessFactor );
#else
	material.specularColor = vec3( 0.04 );
	material.specularColorBlended = mix( material.specularColor, diffuseColor.rgb, metalnessFactor );
	material.specularF90 = 1.0;
#endif
#ifdef USE_CLEARCOAT
	material.clearcoat = clearcoat;
	material.clearcoatRoughness = clearcoatRoughness;
	material.clearcoatF0 = vec3( 0.04 );
	material.clearcoatF90 = 1.0;
	#ifdef USE_CLEARCOATMAP
		material.clearcoat *= texture2D( clearcoatMap, vClearcoatMapUv ).x;
	#endif
	#ifdef USE_CLEARCOAT_ROUGHNESSMAP
		material.clearcoatRoughness *= texture2D( clearcoatRoughnessMap, vClearcoatRoughnessMapUv ).y;
	#endif
	material.clearcoat = saturate( material.clearcoat );	material.clearcoatRoughness = max( material.clearcoatRoughness, 0.045 );
	material.clearcoatRoughness += geometryRoughness;
	material.clearcoatRoughness = min( material.clearcoatRoughness, 1.0 );
#endif
#ifdef USE_DISPERSION
	material.dispersion = dispersion;
#endif
#ifdef USE_RETROREFLECTION
	material.retroreflectivity = retroreflectivity;
#endif
#ifdef USE_IRIDESCENCE
	material.iridescence = iridescence;
	material.iridescenceIOR = iridescenceIOR;
	#ifdef USE_IRIDESCENCEMAP
		material.iridescence *= texture2D( iridescenceMap, vIridescenceMapUv ).r;
	#endif
	#ifdef USE_IRIDESCENCE_THICKNESSMAP
		material.iridescenceThickness = (iridescenceThicknessMaximum - iridescenceThicknessMinimum) * texture2D( iridescenceThicknessMap, vIridescenceThicknessMapUv ).g + iridescenceThicknessMinimum;
	#else
		material.iridescenceThickness = iridescenceThicknessMaximum;
	#endif
#endif
#ifdef USE_SHEEN
	material.sheenColor = sheenColor;
	#ifdef USE_SHEEN_COLORMAP
		material.sheenColor *= texture2D( sheenColorMap, vSheenColorMapUv ).rgb;
	#endif
	material.sheenRoughness = clamp( sheenRoughness, 0.0001, 1.0 );
	#ifdef USE_SHEEN_ROUGHNESSMAP
		material.sheenRoughness *= texture2D( sheenRoughnessMap, vSheenRoughnessMapUv ).a;
	#endif
#endif
#ifdef USE_ANISOTROPY
	#ifdef USE_ANISOTROPYMAP
		mat2 anisotropyMat = mat2( anisotropyVector.x, anisotropyVector.y, - anisotropyVector.y, anisotropyVector.x );
		vec3 anisotropyPolar = texture2D( anisotropyMap, vAnisotropyMapUv ).rgb;
		vec2 anisotropyV = anisotropyMat * normalize( 2.0 * anisotropyPolar.rg - vec2( 1.0 ) ) * anisotropyPolar.b;
	#else
		vec2 anisotropyV = anisotropyVector;
	#endif
	material.anisotropy = length( anisotropyV );
	if( material.anisotropy == 0.0 ) {
		anisotropyV = vec2( 1.0, 0.0 );
	} else {
		anisotropyV /= material.anisotropy;
		material.anisotropy = saturate( material.anisotropy );
	}
	material.alphaT = mix( pow2( material.roughness ), 1.0, pow2( material.anisotropy ) );
	material.anisotropyT = tbn[ 0 ] * anisotropyV.x + tbn[ 1 ] * anisotropyV.y;
	material.anisotropyB = tbn[ 1 ] * anisotropyV.x - tbn[ 0 ] * anisotropyV.y;
#endif`,u1=`uniform sampler2D dfgLUT;
struct PhysicalMaterial {
	vec3 diffuseColor;
	vec3 diffuseContribution;
	vec3 specularColor;
	vec3 specularColorBlended;
	float roughness;
	float metalness;
	float specularF90;
	float dispersion;
	vec2 dfg;
	vec3 multiScatteringCompensation;
	#ifdef USE_DIFFUSE_ROUGHNESS
		float diffuseRoughness;
	#endif
	#ifdef USE_RETROREFLECTION
		float retroreflectivity;
	#endif
	#ifdef USE_CLEARCOAT
		float clearcoat;
		float clearcoatRoughness;
		vec3 clearcoatF0;
		float clearcoatF90;
	#endif
	#ifdef USE_IRIDESCENCE
		float iridescence;
		float iridescenceIOR;
		float iridescenceThickness;
		vec3 iridescenceFresnel;
		vec3 iridescenceF0Dielectric;
		vec3 iridescenceF0Metallic;
	#endif
	#ifdef USE_SHEEN
		vec3 sheenColor;
		float sheenRoughness;
	#endif
	#ifdef IOR
		float ior;
	#endif
	#ifdef USE_TRANSMISSION
		float transmission;
		float transmissionAlpha;
		float thickness;
		float attenuationDistance;
		vec3 attenuationColor;
	#endif
	#ifdef USE_ANISOTROPY
		float anisotropy;
		float alphaT;
		vec3 anisotropyT;
		vec3 anisotropyB;
	#endif
};
vec3 clearcoatSpecularDirect = vec3( 0.0 );
vec3 clearcoatSpecularIndirect = vec3( 0.0 );
vec3 sheenSpecularDirect = vec3( 0.0 );
vec3 sheenSpecularIndirect = vec3(0.0 );
vec3 Schlick_to_F0( const in vec3 f, const in float f90, const in float dotVH ) {
    float x = clamp( 1.0 - dotVH, 0.0, 1.0 );
    float x2 = x * x;
    float x5 = clamp( x * x2 * x2, 0.0, 0.9999 );
    return ( f - vec3( f90 ) * x5 ) / ( 1.0 - x5 );
}
#ifdef USE_DIFFUSE_ROUGHNESS
	const float EON_EPSILON = 1e-7;
	float FON_DirectionalAlbedo( const in float mu, const in float roughness, const in float A ) {
		float muComp = 1.0 - mu;
		float gOverPi = muComp * ( 0.0571085289 + muComp * ( 0.491881867 + muComp * ( - 0.332181442 + muComp * 0.0714429953 ) ) );
		return A * ( 1.0 + roughness * gOverPi );
	}
	vec3 BRDF_EON( const in vec3 lightDir, const in vec3 viewDir, const in vec3 normal, const in vec3 diffuseColor, const in float roughness ) {
		vec3 rho = saturate( diffuseColor );
		if ( roughness <= EON_EPSILON ) return BRDF_Lambert( rho );
		float dotNL = saturate( dot( normal, lightDir ) );
		float dotNV = saturate( dot( normal, viewDir ) );
		float s = dot( lightDir, viewDir ) - dotNL * dotNV;
		float sOverT = ( s > 0.0 ) ? s / max( max( dotNL, dotNV ), EON_EPSILON ) : s;
		float A = 1.0 / ( 1.0 + ( 0.5 - 2.0 / ( 3.0 * PI ) ) * roughness );
		vec3 singleScatter = rho * RECIPROCAL_PI * A * ( 1.0 + roughness * sOverT );
		float averageAlbedo = A * ( 1.0 + ( 2.0 / 3.0 - 28.0 / ( 15.0 * PI ) ) * roughness );
		float albedoV = FON_DirectionalAlbedo( dotNV, roughness, A );
		float albedoL = FON_DirectionalAlbedo( dotNL, roughness, A );
		vec3 rhoMultiScatter = rho * rho * averageAlbedo / max( vec3( EON_EPSILON ), vec3( 1.0 ) - rho * ( 1.0 - averageAlbedo ) );
		vec3 multiScatter = rhoMultiScatter * RECIPROCAL_PI
			* max( EON_EPSILON, 1.0 - albedoV )
			* max( EON_EPSILON, 1.0 - albedoL )
			/ max( EON_EPSILON, 1.0 - averageAlbedo );
		return singleScatter + multiScatter;
	}
	vec3 EON_DirectionalAlbedo( const in vec3 diffuseColor, const in float roughness, const in float dotNV ) {
		vec3 rho = saturate( diffuseColor );
		if ( roughness <= EON_EPSILON ) return rho;
		float A = 1.0 / ( 1.0 + ( 0.5 - 2.0 / ( 3.0 * PI ) ) * roughness );
		float directionalAlbedo = FON_DirectionalAlbedo( dotNV, roughness, A );
		float averageAlbedo = A * ( 1.0 + ( 2.0 / 3.0 - 28.0 / ( 15.0 * PI ) ) * roughness );
		vec3 rhoMultiScatter = rho * rho * averageAlbedo / max( vec3( EON_EPSILON ), vec3( 1.0 ) - rho * ( 1.0 - averageAlbedo ) );
		return rho * directionalAlbedo + rhoMultiScatter * ( 1.0 - directionalAlbedo );
	}
#endif
float V_GGX_SmithCorrelated( const in float alpha, const in float dotNL, const in float dotNV ) {
	float a2 = pow2( alpha );
	float gv = dotNL * sqrt( a2 + ( 1.0 - a2 ) * pow2( dotNV ) );
	float gl = dotNV * sqrt( a2 + ( 1.0 - a2 ) * pow2( dotNL ) );
	return 0.5 / max( gv + gl, EPSILON );
}
float D_GGX( const in float alpha, const in float dotNH ) {
	float a2 = pow2( alpha );
	float denom = pow2( dotNH ) * ( a2 - 1.0 ) + 1.0;
	return RECIPROCAL_PI * a2 / pow2( denom );
}
#ifdef USE_ANISOTROPY
	float V_GGX_SmithCorrelated_Anisotropic( const in float alphaT, const in float alphaB, const in float dotTV, const in float dotBV, const in float dotTL, const in float dotBL, const in float dotNV, const in float dotNL ) {
		float gv = dotNL * length( vec3( alphaT * dotTV, alphaB * dotBV, dotNV ) );
		float gl = dotNV * length( vec3( alphaT * dotTL, alphaB * dotBL, dotNL ) );
		return 0.5 / max( gv + gl, EPSILON );
	}
	float D_GGX_Anisotropic( const in float alphaT, const in float alphaB, const in float dotNH, const in float dotTH, const in float dotBH ) {
		float a2 = alphaT * alphaB;
		highp vec3 v = vec3( alphaB * dotTH, alphaT * dotBH, a2 * dotNH );
		highp float v2 = dot( v, v );
		float w2 = a2 / v2;
		return RECIPROCAL_PI * a2 * pow2 ( w2 );
	}
#endif
#ifdef USE_CLEARCOAT
	vec3 BRDF_GGX_Clearcoat( const in vec3 lightDir, const in vec3 viewDir, const in vec3 normal, const in PhysicalMaterial material) {
		vec3 f0 = material.clearcoatF0;
		float f90 = material.clearcoatF90;
		float roughness = max( material.clearcoatRoughness, 0.045 );
		float alpha = pow2( roughness );
		vec3 halfDir = normalize( lightDir + viewDir );
		float dotNL = saturate( dot( normal, lightDir ) );
		float dotNV = saturate( dot( normal, viewDir ) );
		float dotNH = saturate( dot( normal, halfDir ) );
		float dotVH = saturate( dot( viewDir, halfDir ) );
		vec3 F = F_Schlick( f0, f90, dotVH );
		float V = V_GGX_SmithCorrelated( alpha, dotNL, dotNV );
		float D = D_GGX( alpha, dotNH );
		return F * ( V * D );
	}
#endif
vec3 BRDF_GGX( const in vec3 lightDir, const in vec3 viewDir, const in vec3 normal, const in PhysicalMaterial material ) {
	vec3 f0 = material.specularColorBlended;
	float f90 = material.specularF90;
	float roughness = max( material.roughness, 0.045 );
	float alpha = pow2( roughness );
	vec3 halfDir = normalize( lightDir + viewDir );
	float dotNL = saturate( dot( normal, lightDir ) );
	float dotNV = saturate( dot( normal, viewDir ) );
	float dotNH = saturate( dot( normal, halfDir ) );
	float dotVH = saturate( dot( viewDir, halfDir ) );
	vec3 F = F_Schlick( f0, f90, dotVH );
	#ifdef USE_IRIDESCENCE
		F = mix( F, material.iridescenceFresnel, material.iridescence );
	#endif
	#ifdef USE_ANISOTROPY
		float dotTL = dot( material.anisotropyT, lightDir );
		float dotTV = dot( material.anisotropyT, viewDir );
		float dotTH = dot( material.anisotropyT, halfDir );
		float dotBL = dot( material.anisotropyB, lightDir );
		float dotBV = dot( material.anisotropyB, viewDir );
		float dotBH = dot( material.anisotropyB, halfDir );
		float alphaT = max( material.alphaT, alpha );
		float V = V_GGX_SmithCorrelated_Anisotropic( alphaT, alpha, dotTV, dotBV, dotTL, dotBL, dotNV, dotNL );
		float D = D_GGX_Anisotropic( alphaT, alpha, dotNH, dotTH, dotBH );
	#else
		float V = V_GGX_SmithCorrelated( alpha, dotNL, dotNV );
		float D = D_GGX( alpha, dotNH );
	#endif
	return F * ( V * D );
}
vec2 LTC_Uv( const in vec3 N, const in vec3 V, const in float roughness ) {
	const float LUT_SIZE = 64.0;
	const float LUT_SCALE = ( LUT_SIZE - 1.0 ) / LUT_SIZE;
	const float LUT_BIAS = 0.5 / LUT_SIZE;
	float dotNV = saturate( dot( N, V ) );
	vec2 uv = vec2( roughness, sqrt( 1.0 - dotNV ) );
	uv = uv * LUT_SCALE + LUT_BIAS;
	return uv;
}
float LTC_ClippedSphereFormFactor( const in vec3 f ) {
	float l = length( f );
	return max( ( l * l + f.z ) / ( l + 1.0 ), 0.0 );
}
vec3 LTC_EdgeVectorFormFactor( const in vec3 v1, const in vec3 v2 ) {
	float x = dot( v1, v2 );
	float y = abs( x );
	float a = 0.8543985 + ( 0.4965155 + 0.0145206 * y ) * y;
	float b = 3.4175940 + ( 4.1616724 + y ) * y;
	float v = a / b;
	float theta_sintheta = ( x > 0.0 ) ? v : 0.5 * inversesqrt( max( 1.0 - x * x, 1e-7 ) ) - v;
	return cross( v1, v2 ) * theta_sintheta;
}
vec3 LTC_Evaluate( const in vec3 N, const in vec3 V, const in vec3 P, const in mat3 mInv, const in vec3 rectCoords[ 4 ] ) {
	vec3 v1 = rectCoords[ 1 ] - rectCoords[ 0 ];
	vec3 v2 = rectCoords[ 3 ] - rectCoords[ 0 ];
	vec3 lightNormal = cross( v1, v2 );
	if( dot( lightNormal, P - rectCoords[ 0 ] ) < 0.0 ) return vec3( 0.0 );
	vec3 T1, T2;
	T1 = normalize( V - N * dot( V, N ) );
	T2 = - cross( N, T1 );
	mat3 mat = mInv * transpose( mat3( T1, T2, N ) );
	vec3 coords[ 4 ];
	coords[ 0 ] = mat * ( rectCoords[ 0 ] - P );
	coords[ 1 ] = mat * ( rectCoords[ 1 ] - P );
	coords[ 2 ] = mat * ( rectCoords[ 2 ] - P );
	coords[ 3 ] = mat * ( rectCoords[ 3 ] - P );
	coords[ 0 ] = normalize( coords[ 0 ] );
	coords[ 1 ] = normalize( coords[ 1 ] );
	coords[ 2 ] = normalize( coords[ 2 ] );
	coords[ 3 ] = normalize( coords[ 3 ] );
	vec3 vectorFormFactor = vec3( 0.0 );
	vectorFormFactor += LTC_EdgeVectorFormFactor( coords[ 0 ], coords[ 1 ] );
	vectorFormFactor += LTC_EdgeVectorFormFactor( coords[ 1 ], coords[ 2 ] );
	vectorFormFactor += LTC_EdgeVectorFormFactor( coords[ 2 ], coords[ 3 ] );
	vectorFormFactor += LTC_EdgeVectorFormFactor( coords[ 3 ], coords[ 0 ] );
	float result = LTC_ClippedSphereFormFactor( vectorFormFactor );
	return vec3( result );
}
#if defined( USE_SHEEN )
float D_Charlie( float roughness, float dotNH ) {
	float alpha = pow2( roughness );
	float invAlpha = 1.0 / alpha;
	float cos2h = dotNH * dotNH;
	float sin2h = max( 1.0 - cos2h, 0.0078125 );
	return ( 2.0 + invAlpha ) * pow( sin2h, invAlpha * 0.5 ) / ( 2.0 * PI );
}
float V_Neubelt( float dotNV, float dotNL ) {
	return saturate( 1.0 / ( 4.0 * ( dotNL + dotNV - dotNL * dotNV ) ) );
}
vec3 BRDF_Sheen( const in vec3 lightDir, const in vec3 viewDir, const in vec3 normal, vec3 sheenColor, const in float sheenRoughness ) {
	vec3 halfDir = normalize( lightDir + viewDir );
	float dotNL = saturate( dot( normal, lightDir ) );
	float dotNV = saturate( dot( normal, viewDir ) );
	float dotNH = saturate( dot( normal, halfDir ) );
	float D = D_Charlie( sheenRoughness, dotNH );
	float V = V_Neubelt( dotNV, dotNL );
	return sheenColor * ( D * V );
}
#endif
float IBLSheenBRDF( const in vec3 normal, const in vec3 viewDir, const in float roughness ) {
	float dotNV = saturate( dot( normal, viewDir ) );
	float r2 = roughness * roughness;
	float rInv = 1.0 / ( roughness + 0.1 );
	float a = -1.9362 + 1.0678 * roughness + 0.4573 * r2 - 0.8469 * rInv;
	float b = -0.6014 + 0.5538 * roughness - 0.4670 * r2 - 0.1255 * rInv;
	float DG = exp( a * dotNV + b );
	return saturate( DG );
}
vec3 EnvironmentBRDF( const in vec3 normal, const in vec3 viewDir, const in vec3 specularColor, const in float specularF90, const in float roughness ) {
	float dotNV = saturate( dot( normal, viewDir ) );
	vec2 fab = textureLod( dfgLUT, vec2( roughness, dotNV ), 0.0 ).rg;
	return specularColor * fab.x + specularF90 * fab.y;
}
#ifdef USE_IRIDESCENCE
void computeMultiscatteringIridescence( const in vec2 fab, const in vec3 specularColor, const in float specularF90, const in float iridescence, const in vec3 iridescenceF0, inout vec3 singleScatter, inout vec3 multiScatter ) {
#else
void computeMultiscattering( const in vec2 fab, const in vec3 specularColor, const in float specularF90, inout vec3 singleScatter, inout vec3 multiScatter ) {
#endif
	#ifdef USE_IRIDESCENCE
		vec3 Fr = mix( specularColor, iridescenceF0, iridescence );
	#else
		vec3 Fr = specularColor;
	#endif
	vec3 FssEss = Fr * fab.x + specularF90 * fab.y;
	float Ess = fab.x + fab.y;
	float Ems = 1.0 - Ess;
	vec3 Favg = Fr + ( 1.0 - Fr ) * 0.047619;	vec3 Fms = FssEss * Favg / ( 1.0 - Ems * Favg );
	singleScatter += FssEss;
	multiScatter += Fms * Ems;
}
#if NUM_RECT_AREA_LIGHTS > 0
	void RE_Direct_RectArea_Physical( const in RectAreaLight rectAreaLight, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in PhysicalMaterial material, inout ReflectedLight reflectedLight ) {
		vec3 normal = geometryNormal;
		vec3 viewDir = geometryViewDir;
		vec3 position = geometryPosition;
		vec3 lightPos = rectAreaLight.position;
		vec3 halfWidth = rectAreaLight.halfWidth;
		vec3 halfHeight = rectAreaLight.halfHeight;
		vec3 lightColor = rectAreaLight.color;
		float roughness = material.roughness;
		vec3 rectCoords[ 4 ];
		rectCoords[ 0 ] = lightPos + halfWidth - halfHeight;		rectCoords[ 1 ] = lightPos - halfWidth - halfHeight;
		rectCoords[ 2 ] = lightPos - halfWidth + halfHeight;
		rectCoords[ 3 ] = lightPos + halfWidth + halfHeight;
		vec2 uv = LTC_Uv( normal, viewDir, roughness );
		vec4 t1 = textureLod( ltc_1, uv, 0.0 );
		vec4 t2 = textureLod( ltc_2, uv, 0.0 );
		mat3 mInv = mat3(
			vec3( t1.x, 0, t1.y ),
			vec3(    0, 1,    0 ),
			vec3( t1.z, 0, t1.w )
		);
		vec3 fresnel = ( material.specularColorBlended * t2.x + ( material.specularF90 - material.specularColorBlended ) * t2.y );
		reflectedLight.directSpecular += lightColor * fresnel * LTC_Evaluate( normal, viewDir, position, mInv, rectCoords );
		reflectedLight.directDiffuse += lightColor * material.diffuseContribution * LTC_Evaluate( normal, viewDir, position, mat3( 1.0 ), rectCoords );
		#ifdef USE_CLEARCOAT
			vec3 Ncc = geometryClearcoatNormal;
			vec2 uvClearcoat = LTC_Uv( Ncc, viewDir, material.clearcoatRoughness );
			vec4 t1Clearcoat = textureLod( ltc_1, uvClearcoat, 0.0 );
			vec4 t2Clearcoat = textureLod( ltc_2, uvClearcoat, 0.0 );
			mat3 mInvClearcoat = mat3(
				vec3( t1Clearcoat.x, 0, t1Clearcoat.y ),
				vec3(             0, 1,             0 ),
				vec3( t1Clearcoat.z, 0, t1Clearcoat.w )
			);
			vec3 fresnelClearcoat = material.clearcoatF0 * t2Clearcoat.x + ( material.clearcoatF90 - material.clearcoatF0 ) * t2Clearcoat.y;
			clearcoatSpecularDirect += lightColor * fresnelClearcoat * LTC_Evaluate( Ncc, viewDir, position, mInvClearcoat, rectCoords );
		#endif
	}
#endif
void RE_Direct_Physical( const in IncidentLight directLight, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in PhysicalMaterial material, inout ReflectedLight reflectedLight ) {
	float dotNL = saturate( dot( geometryNormal, directLight.direction ) );
	vec3 irradiance = dotNL * directLight.color;
	#ifdef USE_CLEARCOAT
		float dotNLcc = saturate( dot( geometryClearcoatNormal, directLight.direction ) );
		vec3 ccIrradiance = dotNLcc * directLight.color;
		clearcoatSpecularDirect += ccIrradiance * BRDF_GGX_Clearcoat( directLight.direction, geometryViewDir, geometryClearcoatNormal, material );
	#endif
	#ifdef USE_SHEEN
 
 		sheenSpecularDirect += irradiance * BRDF_Sheen( directLight.direction, geometryViewDir, geometryNormal, material.sheenColor, material.sheenRoughness );
 
 		float sheenAlbedoV = IBLSheenBRDF( geometryNormal, geometryViewDir, material.sheenRoughness );
 		float sheenAlbedoL = IBLSheenBRDF( geometryNormal, directLight.direction, material.sheenRoughness );
 
 		float sheenEnergyComp = 1.0 - max3( material.sheenColor ) * max( sheenAlbedoV, sheenAlbedoL );
 
 		irradiance *= sheenEnergyComp;
 
 	#endif
	vec3 specularBRDF = BRDF_GGX( directLight.direction, geometryViewDir, geometryNormal, material );
	#ifdef USE_RETROREFLECTION
		vec3 retroViewDir = reflect( - geometryViewDir, geometryNormal );
		vec3 retroSpecularBRDF = BRDF_GGX( directLight.direction, retroViewDir, geometryNormal, material );
		specularBRDF = mix( specularBRDF, retroSpecularBRDF, saturate( material.retroreflectivity ) );
	#endif
	reflectedLight.directSpecular += irradiance * specularBRDF * material.multiScatteringCompensation;
	vec3 halfDir = normalize( directLight.direction + geometryViewDir );
	float dotVH = saturate( dot( geometryViewDir, halfDir ) );
	vec3 F = F_Schlick( material.specularColor, material.specularF90, dotVH );
	#ifdef USE_RETROREFLECTION
		vec3 retroHalfDir = normalize( directLight.direction + retroViewDir );
		float dotRetroVH = saturate( dot( retroViewDir, retroHalfDir ) );
		vec3 retroF = F_Schlick( material.specularColor, material.specularF90, dotRetroVH );
		F = mix( F, retroF, saturate( material.retroreflectivity ) );
	#endif
	#ifdef USE_DIFFUSE_ROUGHNESS
		vec3 diffuseBRDF = BRDF_EON( directLight.direction, geometryViewDir, geometryNormal, material.diffuseColor, material.diffuseRoughness ) * ( 1.0 - material.metalness );
	#else
		vec3 diffuseBRDF = BRDF_Lambert( material.diffuseContribution );
	#endif
	reflectedLight.directDiffuse += irradiance * diffuseBRDF * ( 1.0 - F );
}
void RE_IndirectDiffuse_Physical( const in vec3 irradiance, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in PhysicalMaterial material, inout ReflectedLight reflectedLight ) {
	vec3 singleScattering = vec3( 0.0 );
	vec3 multiScattering = vec3( 0.0 );
	#ifdef USE_IRIDESCENCE
		computeMultiscatteringIridescence( material.dfg, material.specularColor, material.specularF90, material.iridescence, material.iridescenceF0Dielectric, singleScattering, multiScattering );
	#else
		computeMultiscattering( material.dfg, material.specularColor, material.specularF90, singleScattering, multiScattering );
	#endif
	#ifdef USE_DIFFUSE_ROUGHNESS
		float dotNV = saturate( dot( geometryNormal, geometryViewDir ) );
		vec3 diffuseAlbedo = EON_DirectionalAlbedo( material.diffuseColor, material.diffuseRoughness, dotNV ) * ( 1.0 - material.metalness );
		vec3 diffuse = irradiance * RECIPROCAL_PI * diffuseAlbedo * ( 1.0 - singleScattering - multiScattering );
	#else
		vec3 diffuse = irradiance * BRDF_Lambert( material.diffuseContribution ) * ( 1.0 - singleScattering - multiScattering );
	#endif
	#ifdef USE_SHEEN
		float sheenAlbedo = IBLSheenBRDF( geometryNormal, geometryViewDir, material.sheenRoughness );
		sheenSpecularIndirect += irradiance * material.sheenColor * sheenAlbedo * RECIPROCAL_PI;
		float sheenEnergyComp = 1.0 - max3( material.sheenColor ) * sheenAlbedo;
		diffuse *= sheenEnergyComp;
	#endif
	reflectedLight.indirectDiffuse += diffuse;
}
void RE_IndirectSpecular_Physical( const in vec3 radiance, const in vec3 clearcoatRadiance, const in vec3 geometryPosition, const in vec3 geometryNormal, const in vec3 geometryViewDir, const in vec3 geometryClearcoatNormal, const in PhysicalMaterial material, inout ReflectedLight reflectedLight) {
	#ifdef USE_CLEARCOAT
		clearcoatSpecularIndirect += clearcoatRadiance * EnvironmentBRDF( geometryClearcoatNormal, geometryViewDir, material.clearcoatF0, material.clearcoatF90, material.clearcoatRoughness );
	#endif
	vec3 singleScatteringDielectric = vec3( 0.0 );
	vec3 multiScatteringDielectric = vec3( 0.0 );
	vec3 singleScatteringMetallic = vec3( 0.0 );
	vec3 multiScatteringMetallic = vec3( 0.0 );
	#ifdef USE_IRIDESCENCE
		computeMultiscatteringIridescence( material.dfg, material.specularColor, material.specularF90, material.iridescence, material.iridescenceF0Dielectric, singleScatteringDielectric, multiScatteringDielectric );
		computeMultiscatteringIridescence( material.dfg, material.diffuseColor, material.specularF90, material.iridescence, material.iridescenceF0Metallic, singleScatteringMetallic, multiScatteringMetallic );
	#else
		computeMultiscattering( material.dfg, material.specularColor, material.specularF90, singleScatteringDielectric, multiScatteringDielectric );
		computeMultiscattering( material.dfg, material.diffuseColor, material.specularF90, singleScatteringMetallic, multiScatteringMetallic );
	#endif
	vec3 singleScattering = mix( singleScatteringDielectric, singleScatteringMetallic, material.metalness );
	vec3 multiScattering = mix( multiScatteringDielectric, multiScatteringMetallic, material.metalness );
	vec3 indirectSpecular = radiance * ( singleScattering + multiScattering );
	#ifdef USE_SHEEN
		float sheenAlbedo = IBLSheenBRDF( geometryNormal, geometryViewDir, material.sheenRoughness );
		float sheenEnergyComp = 1.0 - max3( material.sheenColor ) * sheenAlbedo;
		indirectSpecular *= sheenEnergyComp;
	#endif
	reflectedLight.indirectSpecular += indirectSpecular;
}
#define RE_Direct				RE_Direct_Physical
#define RE_Direct_RectArea		RE_Direct_RectArea_Physical
#define RE_IndirectDiffuse		RE_IndirectDiffuse_Physical
#define RE_IndirectSpecular		RE_IndirectSpecular_Physical
float computeSpecularOcclusion( const in float dotNV, const in float ambientOcclusion, const in float roughness ) {
	return saturate( pow( dotNV + ambientOcclusion, exp2( - 16.0 * roughness - 1.0 ) ) - 1.0 + ambientOcclusion );
}
vec3 computeMultiBounceOcclusion( const in float visibility, const in vec3 albedo ) {
	vec3 a = 2.0404 * albedo - 0.3324;
	vec3 b = - 4.7951 * albedo + 0.6417;
	vec3 c = 2.7552 * albedo + 0.6903;
	return max( vec3( visibility ), ( ( visibility * a + b ) * visibility + c ) * visibility );
}`,c1=`
vec3 geometryPosition = - vViewPosition;
vec3 geometryNormal = normal;
vec3 geometryViewDir = ( isOrthographic ) ? vec3( 0, 0, 1 ) : normalize( vViewPosition );
vec3 geometryClearcoatNormal = vec3( 0.0 );
#ifdef USE_CLEARCOAT
	geometryClearcoatNormal = clearcoatNormal;
#endif
#ifdef USE_IRIDESCENCE
	float dotNVi = saturate( dot( normal, geometryViewDir ) );
	if ( material.iridescenceThickness == 0.0 ) {
		material.iridescence = 0.0;
	} else {
		material.iridescence = saturate( material.iridescence );
	}
	if ( material.iridescence > 0.0 ) {
		vec3 iridescenceFresnelDielectric = evalIridescence( 1.0, material.iridescenceIOR, dotNVi, material.iridescenceThickness, material.specularColor );
		vec3 iridescenceFresnelMetallic = evalIridescence( 1.0, material.iridescenceIOR, dotNVi, material.iridescenceThickness, material.diffuseColor );
		material.iridescenceFresnel = mix( iridescenceFresnelDielectric, iridescenceFresnelMetallic, material.metalness );
		material.iridescenceF0Dielectric = Schlick_to_F0( iridescenceFresnelDielectric, 1.0, dotNVi );
		material.iridescenceF0Metallic = Schlick_to_F0( iridescenceFresnelMetallic, 1.0, dotNVi );
	}
#endif
#ifdef STANDARD
	float dotNVms = saturate( dot( geometryNormal, geometryViewDir ) );
	material.dfg = textureLod( dfgLUT, vec2( material.roughness, dotNVms ), 0.0 ).rg;
	#if ( NUM_SUN_LIGHTS > 0 || NUM_DIR_LIGHTS > 0 || NUM_POINT_LIGHTS > 0 || NUM_SPOT_LIGHTS > 0 )
		float EssMs = material.dfg.x + material.dfg.y;
		material.multiScatteringCompensation = 1.0 + material.specularColorBlended * ( 1.0 / EssMs - 1.0 );
	#endif
#endif
IncidentLight directLight;
#if ( NUM_POINT_LIGHTS > 0 ) && defined( RE_Direct )
	PointLight pointLight;
	#if defined( USE_SHADOWMAP ) && NUM_POINT_LIGHT_SHADOWS > 0
	PointLightShadow pointLightShadow;
	#endif
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_POINT_LIGHTS; i ++ ) {
		pointLight = pointLights[ i ];
		getPointLightInfo( pointLight, geometryPosition, directLight );
		#if defined( USE_SHADOWMAP ) && ( UNROLLED_LOOP_INDEX < NUM_POINT_LIGHT_SHADOWS ) && ( defined( SHADOWMAP_TYPE_PCF ) || defined( SHADOWMAP_TYPE_BASIC ) )
		pointLightShadow = pointLightShadows[ i ];
		directLight.color *= ( directLight.visible && receiveShadow ) ? getPointShadow( pointShadowMap[ i ], pointLightShadow.shadowMapSize, pointLightShadow.shadowIntensity, pointLightShadow.shadowBias, pointLightShadow.shadowRadius, vPointShadowCoord[ i ], pointLightShadow.shadowCameraNear, pointLightShadow.shadowCameraFar ) : 1.0;
		#endif
		RE_Direct( directLight, geometryPosition, geometryNormal, geometryViewDir, geometryClearcoatNormal, material, reflectedLight );
	}
	#pragma unroll_loop_end
#endif
#if ( NUM_SPOT_LIGHTS > 0 ) && defined( RE_Direct )
	SpotLight spotLight;
	vec4 spotColor;
	vec3 spotLightCoord;
	bool inSpotLightMap;
	#if defined( USE_SHADOWMAP ) && NUM_SPOT_LIGHT_SHADOWS > 0
	SpotLightShadow spotLightShadow;
	#endif
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_SPOT_LIGHTS; i ++ ) {
		spotLight = spotLights[ i ];
		getSpotLightInfo( spotLight, geometryPosition, directLight );
		#if ( UNROLLED_LOOP_INDEX < NUM_SPOT_LIGHT_SHADOWS_WITH_MAPS )
		#define SPOT_LIGHT_MAP_INDEX UNROLLED_LOOP_INDEX
		#elif ( UNROLLED_LOOP_INDEX < NUM_SPOT_LIGHT_SHADOWS )
		#define SPOT_LIGHT_MAP_INDEX NUM_SPOT_LIGHT_MAPS
		#else
		#define SPOT_LIGHT_MAP_INDEX ( UNROLLED_LOOP_INDEX - NUM_SPOT_LIGHT_SHADOWS + NUM_SPOT_LIGHT_SHADOWS_WITH_MAPS )
		#endif
		#if ( SPOT_LIGHT_MAP_INDEX < NUM_SPOT_LIGHT_MAPS )
			spotLightCoord = vSpotLightCoord[ i ].xyz / vSpotLightCoord[ i ].w;
			inSpotLightMap = all( lessThan( abs( spotLightCoord * 2. - 1. ), vec3( 1.0 ) ) );
			spotColor = texture2D( spotLightMap[ SPOT_LIGHT_MAP_INDEX ], spotLightCoord.xy );
			directLight.color = inSpotLightMap ? directLight.color * spotColor.rgb : directLight.color;
		#endif
		#undef SPOT_LIGHT_MAP_INDEX
		#if defined( USE_SHADOWMAP ) && ( UNROLLED_LOOP_INDEX < NUM_SPOT_LIGHT_SHADOWS )
		spotLightShadow = spotLightShadows[ i ];
		directLight.color *= ( directLight.visible && receiveShadow ) ? getShadow( spotShadowMap[ i ], spotLightShadow.shadowMapSize, spotLightShadow.shadowIntensity, spotLightShadow.shadowBias, spotLightShadow.shadowRadius, vSpotLightCoord[ i ] ) : 1.0;
		#endif
		RE_Direct( directLight, geometryPosition, geometryNormal, geometryViewDir, geometryClearcoatNormal, material, reflectedLight );
	}
	#pragma unroll_loop_end
#endif
#if ( NUM_SUN_LIGHTS > 0 ) && defined( RE_Direct )
	SunLight sunLight;
	#if defined( USE_SHADOWMAP ) && NUM_SUN_LIGHT_SHADOWS > 0
	SunLightShadow sunLightShadow;
	#endif
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_SUN_LIGHTS; i ++ ) {
		sunLight = sunLights[ i ];
		getSunLightInfo( sunLight, directLight );
		#if defined( USE_SHADOWMAP ) && ( UNROLLED_LOOP_INDEX < NUM_SUN_LIGHT_SHADOWS )
		sunLightShadow = sunLightShadows[ i ];
		directLight.color *= ( directLight.visible && receiveShadow ) ? getSunShadow( sunShadowMap[ i ], sunLightShadow, UNROLLED_LOOP_INDEX ) : 1.0;
		#endif
		RE_Direct( directLight, geometryPosition, geometryNormal, geometryViewDir, geometryClearcoatNormal, material, reflectedLight );
	}
	#pragma unroll_loop_end
#endif
#if ( NUM_DIR_LIGHTS > 0 ) && defined( RE_Direct )
	DirectionalLight directionalLight;
	#if defined( USE_SHADOWMAP ) && NUM_DIR_LIGHT_SHADOWS > 0
	DirectionalLightShadow directionalLightShadow;
	#endif
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_DIR_LIGHTS; i ++ ) {
		directionalLight = directionalLights[ i ];
		getDirectionalLightInfo( directionalLight, directLight );
		#if defined( USE_SHADOWMAP ) && ( UNROLLED_LOOP_INDEX < NUM_DIR_LIGHT_SHADOWS )
		directionalLightShadow = directionalLightShadows[ i ];
		directLight.color *= ( directLight.visible && receiveShadow ) ? getShadow( directionalShadowMap[ i ], directionalLightShadow.shadowMapSize, directionalLightShadow.shadowIntensity, directionalLightShadow.shadowBias, directionalLightShadow.shadowRadius, vDirectionalShadowCoord[ i ] ) : 1.0;
		#endif
		RE_Direct( directLight, geometryPosition, geometryNormal, geometryViewDir, geometryClearcoatNormal, material, reflectedLight );
	}
	#pragma unroll_loop_end
#endif
#if ( NUM_RECT_AREA_LIGHTS > 0 ) && defined( RE_Direct_RectArea )
	RectAreaLight rectAreaLight;
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_RECT_AREA_LIGHTS; i ++ ) {
		rectAreaLight = rectAreaLights[ i ];
		RE_Direct_RectArea( rectAreaLight, geometryPosition, geometryNormal, geometryViewDir, geometryClearcoatNormal, material, reflectedLight );
	}
	#pragma unroll_loop_end
#endif
#if defined( RE_IndirectDiffuse )
	vec3 irradiance = getAmbientLightIrradiance( ambientLightColor );
	#if ( NUM_HEMI_LIGHTS > 0 )
		#pragma unroll_loop_start
		for ( int i = 0; i < NUM_HEMI_LIGHTS; i ++ ) {
			irradiance += getHemisphereLightIrradiance( hemisphereLights[ i ], geometryNormal );
		}
		#pragma unroll_loop_end
	#endif
	#if NUM_LIGHT_PROBE_GRIDS > 0
		vec3 probeWorldPos = ( ( vec4( geometryPosition, 1.0 ) - viewMatrix[ 3 ] ) * viewMatrix ).xyz;
		vec3 probeWorldNormal = transformNormalByInverseViewMatrix( geometryNormal, viewMatrix );
		int probeGrid = - 1;
		#pragma unroll_loop_start
		for ( int i = 0; i < NUM_LIGHT_PROBE_GRIDS; i ++ ) {
			if ( isInsideLightProbeGrid( probeWorldPos, probeWorldNormal, probesMin[ i ], probesMax[ i ], probesResolution[ i ] ) ) probeGrid = UNROLLED_LOOP_INDEX;
		}
		#pragma unroll_loop_end
		#pragma unroll_loop_start
		for ( int i = 0; i < NUM_LIGHT_PROBE_GRIDS; i ++ ) {
			if ( probeGrid == UNROLLED_LOOP_INDEX ) irradiance += getLightProbeGridIrradiance( probesSH[ i ], probesMin[ i ], probesMax[ i ], probesResolution[ i ], probeWorldPos, probeWorldNormal ) * probesIntensity[ i ];
		}
		#pragma unroll_loop_end
	#endif
#endif
#if defined( RE_IndirectSpecular )
	#ifdef USE_ANISOTROPY
		vec3 radianceNormal = getAnisotropyBentNormal( geometryViewDir, geometryNormal, material.roughness, material.anisotropyB, material.anisotropy );
	#else
		vec3 radianceNormal = geometryNormal;
	#endif
	vec3 radiance = getIndirectLightRadiance( reflect( - geometryViewDir, radianceNormal ), radianceNormal, material.roughness );
	#ifdef USE_RETROREFLECTION
		radiance = mix( radiance, getIndirectLightRadiance( geometryViewDir, radianceNormal, material.roughness ), saturate( material.retroreflectivity ) );
	#endif
	vec3 clearcoatRadiance = vec3( 0.0 );
	#ifdef USE_CLEARCOAT
		clearcoatRadiance += getIndirectLightRadiance( reflect( - geometryViewDir, geometryClearcoatNormal ), geometryClearcoatNormal, material.clearcoatRoughness );
	#endif
#endif`,n1=`#if defined( RE_IndirectDiffuse )
	#ifdef USE_LIGHTMAP
		vec4 lightMapTexel = texture2D( lightMap, vLightMapUv );
		vec3 lightMapIrradiance = lightMapTexel.rgb * lightMapIntensity;
		irradiance += lightMapIrradiance;
	#endif
	#if defined( USE_ENVMAP ) && defined( ENVMAP_TYPE_PMREM )
		#if defined( STANDARD ) || defined( LAMBERT ) || defined( PHONG )
			irradiance += getIBLIrradiance( geometryNormal );
		#endif
	#endif
#endif
#if defined( USE_ENVMAP ) && defined( RE_IndirectSpecular )
	#ifdef USE_ANISOTROPY
		vec3 iblRadiance = getIBLAnisotropyRadiance( geometryViewDir, geometryNormal, material.roughness, material.anisotropyB, material.anisotropy );
	#else
		vec3 iblRadiance = getIBLRadiance( geometryViewDir, geometryNormal, material.roughness );
	#endif
	#ifdef USE_RETROREFLECTION
		#ifdef USE_ANISOTROPY
			vec3 retroIBLRadiance = getIBLAnisotropyRetroRadiance( geometryViewDir, geometryNormal, material.roughness, material.anisotropyB, material.anisotropy );
		#else
			vec3 retroIBLRadiance = getIBLRetroRadiance( geometryViewDir, geometryNormal, material.roughness );
		#endif
		iblRadiance = mix( iblRadiance, retroIBLRadiance, saturate( material.retroreflectivity ) );
	#endif
	radiance += iblRadiance;
	#ifdef USE_CLEARCOAT
		clearcoatRadiance += getIBLRadiance( geometryViewDir, geometryClearcoatNormal, material.clearcoatRoughness );
	#endif
#endif`,s1=`#if defined( RE_IndirectDiffuse )
	RE_IndirectDiffuse( irradiance, geometryPosition, geometryNormal, geometryViewDir, geometryClearcoatNormal, material, reflectedLight );
#endif
#if defined( RE_IndirectSpecular )
	RE_IndirectSpecular( radiance, clearcoatRadiance, geometryPosition, geometryNormal, geometryViewDir, geometryClearcoatNormal, material, reflectedLight );
#endif`,i1=`#if NUM_LIGHT_PROBE_GRIDS > 0
uniform highp sampler3D probesSH[ NUM_LIGHT_PROBE_GRIDS ];
uniform vec3 probesMin[ NUM_LIGHT_PROBE_GRIDS ];
uniform vec3 probesMax[ NUM_LIGHT_PROBE_GRIDS ];
uniform vec3 probesResolution[ NUM_LIGHT_PROBE_GRIDS ];
uniform float probesIntensity[ NUM_LIGHT_PROBE_GRIDS ];
bool isInsideLightProbeGrid( vec3 worldPos, vec3 worldNormal, vec3 probesMin, vec3 probesMax, vec3 probesResolution ) {
	vec3 spacing = ( probesMax - probesMin ) / probesResolution;
	vec3 samplePos = worldPos + worldNormal * spacing * 0.5 * step( 1.5, probesResolution );
	vec3 margin = spacing * 0.01;
	return all( greaterThanEqual( samplePos, probesMin - margin ) ) && all( lessThanEqual( samplePos, probesMax + margin ) );
}
vec3 getLightProbeGridIrradiance( highp sampler3D probesSH, vec3 probesMin, vec3 probesMax, vec3 probesResolution, vec3 worldPos, vec3 worldNormal ) {
	vec3 res = probesResolution;
	vec3 gridRange = probesMax - probesMin;
	vec3 probeSpacing = gridRange / res;
	vec3 samplePos = worldPos + worldNormal * probeSpacing * 0.5;
	vec3 uvw = clamp( ( samplePos - probesMin ) / gridRange, 0.5 / res, 1.0 - 0.5 / res );
	float nz          = res.z;
	float paddedSlices = nz + 2.0;
	float atlasDepth  = 7.0 * paddedSlices;
	float uvZBase     = uvw.z * nz + 1.0;
	vec4 s0 = textureLod( probesSH, vec3( uvw.xy, ( uvZBase                       ) / atlasDepth ), 0.0 );
	vec4 s1 = textureLod( probesSH, vec3( uvw.xy, ( uvZBase +       paddedSlices   ) / atlasDepth ), 0.0 );
	vec4 s2 = textureLod( probesSH, vec3( uvw.xy, ( uvZBase + 2.0 * paddedSlices   ) / atlasDepth ), 0.0 );
	vec4 s3 = textureLod( probesSH, vec3( uvw.xy, ( uvZBase + 3.0 * paddedSlices   ) / atlasDepth ), 0.0 );
	vec4 s4 = textureLod( probesSH, vec3( uvw.xy, ( uvZBase + 4.0 * paddedSlices   ) / atlasDepth ), 0.0 );
	vec4 s5 = textureLod( probesSH, vec3( uvw.xy, ( uvZBase + 5.0 * paddedSlices   ) / atlasDepth ), 0.0 );
	vec4 s6 = textureLod( probesSH, vec3( uvw.xy, ( uvZBase + 6.0 * paddedSlices   ) / atlasDepth ), 0.0 );
	vec3 c0 = s0.xyz;
	vec3 c1 = vec3( s0.w, s1.xy );
	vec3 c2 = vec3( s1.zw, s2.x );
	vec3 c3 = s2.yzw;
	vec3 c4 = s3.xyz;
	vec3 c5 = vec3( s3.w, s4.xy );
	vec3 c6 = vec3( s4.zw, s5.x );
	vec3 c7 = s5.yzw;
	vec3 c8 = s6.xyz;
	float x = worldNormal.x, y = worldNormal.y, z = worldNormal.z;
	vec3 result = c0 * 0.886227;
	result += c1 * 2.0 * 0.511664 * y;
	result += c2 * 2.0 * 0.511664 * z;
	result += c3 * 2.0 * 0.511664 * x;
	result += c4 * 2.0 * 0.429043 * x * y;
	result += c5 * 2.0 * 0.429043 * y * z;
	result += c6 * ( 0.743125 * z * z - 0.247708 );
	result += c7 * 2.0 * 0.429043 * x * z;
	result += c8 * 0.429043 * ( x * x - y * y );
	return max( result, vec3( 0.0 ) );
}
#endif`,o1=`#if defined( USE_LOGARITHMIC_DEPTH_BUFFER )
	gl_FragDepth = vIsPerspective == 0.0 ? gl_FragCoord.z : log2( vFragDepth ) * logDepthBufFC * 0.5;
#endif`,a1=`#if defined( USE_LOGARITHMIC_DEPTH_BUFFER )
	uniform float logDepthBufFC;
	varying float vFragDepth;
	varying float vIsPerspective;
#endif`,r1=`#ifdef USE_LOGARITHMIC_DEPTH_BUFFER
	varying float vFragDepth;
	varying float vIsPerspective;
#endif`,t1=`#ifdef USE_LOGARITHMIC_DEPTH_BUFFER
	vFragDepth = 1.0 + gl_Position.w;
	vIsPerspective = float( isPerspectiveMatrix( projectionMatrix ) );
#endif`,e1=`#ifdef USE_MAP
	vec4 sampledDiffuseColor = texture2D( map, vMapUv );
	#ifdef DECODE_VIDEO_TEXTURE
		sampledDiffuseColor = sRGBTransferEOTF( sampledDiffuseColor );
	#endif
	diffuseColor *= sampledDiffuseColor;
#endif`,JD=`#ifdef USE_MAP
	uniform sampler2D map;
#endif`,QD=`#if defined( USE_MAP ) || defined( USE_ALPHAMAP )
	#if defined( USE_POINTS_UV )
		vec2 uv = vUv;
	#else
		vec2 uv = ( uvTransform * vec3( gl_PointCoord.x, 1.0 - gl_PointCoord.y, 1 ) ).xy;
	#endif
#endif
#ifdef USE_MAP
	diffuseColor *= texture2D( map, uv );
#endif
#ifdef USE_ALPHAMAP
	diffuseColor.a *= texture2D( alphaMap, uv ).g;
#endif`,ZD=`#if defined( USE_POINTS_UV )
	varying vec2 vUv;
#else
	#if defined( USE_MAP ) || defined( USE_ALPHAMAP )
		uniform mat3 uvTransform;
	#endif
#endif
#ifdef USE_MAP
	uniform sampler2D map;
#endif
#ifdef USE_ALPHAMAP
	uniform sampler2D alphaMap;
#endif`,$D=`float metalnessFactor = metalness;
#ifdef USE_METALNESSMAP
	vec4 texelMetalness = texture2D( metalnessMap, vMetalnessMapUv );
	metalnessFactor *= texelMetalness.b;
#endif`,WD=`#ifdef USE_METALNESSMAP
	uniform sampler2D metalnessMap;
#endif`,KD=`#ifdef USE_INSTANCING_MORPH
	float morphTargetInfluences[ MORPHTARGETS_COUNT ];
	float morphTargetBaseInfluence = texelFetch( morphTexture, ivec2( 0, gl_InstanceID ), 0 ).r;
	for ( int i = 0; i < MORPHTARGETS_COUNT; i ++ ) {
		morphTargetInfluences[i] =  texelFetch( morphTexture, ivec2( i + 1, gl_InstanceID ), 0 ).r;
	}
#endif`,HD=`#if defined( USE_MORPHCOLORS )
	#if defined( USE_COLOR_ALPHA )
		vColor *= morphTargetBaseInfluence;
	#elif defined( USE_COLOR )
		vColor.rgb *= morphTargetBaseInfluence;
	#endif
	for ( int i = 0; i < MORPHTARGETS_COUNT; i ++ ) {
		#if defined( USE_COLOR_ALPHA )
			if ( morphTargetInfluences[ i ] != 0.0 ) vColor += getMorph( gl_VertexID, i, 2 ) * morphTargetInfluences[ i ];
		#elif defined( USE_COLOR )
			if ( morphTargetInfluences[ i ] != 0.0 ) vColor.rgb += getMorph( gl_VertexID, i, 2 ).rgb * morphTargetInfluences[ i ];
		#endif
	}
#endif`,XD=`#ifdef USE_MORPHNORMALS
	objectNormal *= morphTargetBaseInfluence;
	for ( int i = 0; i < MORPHTARGETS_COUNT; i ++ ) {
		if ( morphTargetInfluences[ i ] != 0.0 ) objectNormal += getMorph( gl_VertexID, i, 1 ).xyz * morphTargetInfluences[ i ];
	}
#endif`,YD=`#ifdef USE_MORPHTARGETS
	#ifndef USE_INSTANCING_MORPH
		uniform float morphTargetBaseInfluence;
		uniform float morphTargetInfluences[ MORPHTARGETS_COUNT ];
	#endif
	uniform sampler2DArray morphTargetsTexture;
	uniform ivec2 morphTargetsTextureSize;
	vec4 getMorph( const in int vertexIndex, const in int morphTargetIndex, const in int offset ) {
		int texelIndex = vertexIndex * MORPHTARGETS_TEXTURE_STRIDE + offset;
		int y = texelIndex / morphTargetsTextureSize.x;
		int x = texelIndex - y * morphTargetsTextureSize.x;
		ivec3 morphUV = ivec3( x, y, morphTargetIndex );
		return texelFetch( morphTargetsTexture, morphUV, 0 );
	}
#endif`,UD=`#ifdef USE_MORPHTARGETS
	transformed *= morphTargetBaseInfluence;
	for ( int i = 0; i < MORPHTARGETS_COUNT; i ++ ) {
		if ( morphTargetInfluences[ i ] != 0.0 ) transformed += getMorph( gl_VertexID, i, 0 ).xyz * morphTargetInfluences[ i ];
	}
#endif`,GD=`float faceDirection = gl_FrontFacing ? 1.0 : - 1.0;
#ifdef FLAT_SHADED
	vec3 fdx = dFdx( vViewPosition );
	vec3 fdy = dFdy( vViewPosition );
	vec3 normal = normalize( cross( fdx, fdy ) );
#else
	vec3 normal = normalize( vNormal );
	#ifdef DOUBLE_SIDED
		normal *= faceDirection;
	#endif
#endif
#if defined( USE_NORMALMAP_TANGENTSPACE ) || defined( USE_CLEARCOAT_NORMALMAP ) || defined( USE_ANISOTROPY )
	#ifdef USE_TANGENT
		mat3 tbn = mat3( normalize( vTangent ), normalize( vBitangent ), normal );
	#else
		mat3 tbn = getTangentFrame( - vViewPosition, normal,
		#if defined( USE_NORMALMAP )
			vNormalMapUv
		#elif defined( USE_CLEARCOAT_NORMALMAP )
			vClearcoatNormalMapUv
		#else
			vUv
		#endif
		);
	#endif
	#ifdef DOUBLE_SIDED
		tbn[0] *= faceDirection;
		tbn[1] *= faceDirection;
	#endif
#endif
#ifdef USE_CLEARCOAT_NORMALMAP
	#ifdef USE_TANGENT
		mat3 tbn2 = mat3( normalize( vTangent ), normalize( vBitangent ), normal );
	#else
		mat3 tbn2 = getTangentFrame( - vViewPosition, normal, vClearcoatNormalMapUv );
	#endif
	#ifdef DOUBLE_SIDED
		tbn2[0] *= faceDirection;
		tbn2[1] *= faceDirection;
	#endif
#endif
vec3 nonPerturbedNormal = normal;`,ND=`#ifdef USE_NORMALMAP_OBJECTSPACE
	normal = texture2D( normalMap, vNormalMapUv ).xyz * 2.0 - 1.0;
	#ifdef FLIP_SIDED
		normal = - normal;
	#endif
	#ifdef DOUBLE_SIDED
		normal = normal * faceDirection;
	#endif
	normal = normalize( normalMatrix * normal );
#elif defined( USE_NORMALMAP_TANGENTSPACE )
	vec3 mapN = texture2D( normalMap, vNormalMapUv ).xyz * 2.0 - 1.0;
	#if defined( USE_PACKED_NORMALMAP )
		mapN = vec3( mapN.xy, sqrt( saturate( 1.0 - dot( mapN.xy, mapN.xy ) ) ) );
	#endif
	mapN.xy *= normalScale;
	normal = normalize( tbn * mapN );
#elif defined( USE_BUMPMAP )
	normal = perturbNormalArb( - vViewPosition, normal, dHdxy_fwd(), faceDirection );
#endif`,ED=`#ifndef FLAT_SHADED
	varying vec3 vNormal;
	#ifdef USE_TANGENT
		varying vec3 vTangent;
		varying vec3 vBitangent;
	#endif
#endif`,FD=`#ifndef FLAT_SHADED
	varying vec3 vNormal;
	#ifdef USE_TANGENT
		varying vec3 vTangent;
		varying vec3 vBitangent;
	#endif
#endif`,qD=`#ifndef FLAT_SHADED
	vNormal = normalize( transformedNormal );
	#ifdef USE_TANGENT
		vTangent = normalize( transformedTangent );
		vBitangent = normalize( cross( vNormal, vTangent ) * tangent.w );
		#ifdef FLIP_SIDED
			vBitangent = - vBitangent;
		#endif
	#endif
#endif`,DD=`#ifdef USE_NORMALMAP
	uniform sampler2D normalMap;
	uniform vec2 normalScale;
#endif
#ifdef USE_NORMALMAP_OBJECTSPACE
	uniform mat3 normalMatrix;
#endif
#if ! defined ( USE_TANGENT ) && ( defined ( USE_NORMALMAP_TANGENTSPACE ) || defined ( USE_CLEARCOAT_NORMALMAP ) || defined( USE_ANISOTROPY ) )
	mat3 getTangentFrame( vec3 eye_pos, vec3 surf_norm, vec2 uv ) {
		vec3 q0 = dFdx( eye_pos.xyz );
		vec3 q1 = dFdy( eye_pos.xyz );
		vec2 st0 = dFdx( uv.st );
		vec2 st1 = dFdy( uv.st );
		vec3 N = surf_norm;
		vec3 q1perp = cross( q1, N );
		vec3 q0perp = cross( N, q0 );
		vec3 T = q1perp * st0.x + q0perp * st1.x;
		vec3 B = q1perp * st0.y + q0perp * st1.y;
		float det = max( dot( T, T ), dot( B, B ) );
		float scale = ( det == 0.0 ) ? 0.0 : inversesqrt( det );
		return mat3( T * scale, B * scale, N );
	}
#endif`,OD=`#ifdef USE_CLEARCOAT
	vec3 clearcoatNormal = nonPerturbedNormal;
#endif`,MD=`#ifdef USE_CLEARCOAT_NORMALMAP
	vec3 clearcoatMapN = texture2D( clearcoatNormalMap, vClearcoatNormalMapUv ).xyz * 2.0 - 1.0;
	clearcoatMapN.xy *= clearcoatNormalScale;
	clearcoatNormal = normalize( tbn2 * clearcoatMapN );
#endif`,RD=`#ifdef USE_CLEARCOATMAP
	uniform sampler2D clearcoatMap;
#endif
#ifdef USE_CLEARCOAT_NORMALMAP
	uniform sampler2D clearcoatNormalMap;
	uniform vec2 clearcoatNormalScale;
#endif
#ifdef USE_CLEARCOAT_ROUGHNESSMAP
	uniform sampler2D clearcoatRoughnessMap;
#endif`,VD=`#ifdef USE_IRIDESCENCEMAP
	uniform sampler2D iridescenceMap;
#endif
#ifdef USE_IRIDESCENCE_THICKNESSMAP
	uniform sampler2D iridescenceThicknessMap;
#endif`,LD=`#ifdef OPAQUE
diffuseColor.a = 1.0;
#endif
#ifdef USE_TRANSMISSION
diffuseColor.a *= material.transmissionAlpha;
#endif
gl_FragColor = vec4( outgoingLight, diffuseColor.a );`,BD=`vec3 packNormalToRGB( const in vec3 normal ) {
	return normalize( normal ) * 0.5 + 0.5;
}
vec3 unpackRGBToNormal( const in vec3 rgb ) {
	return 2.0 * rgb.xyz - 1.0;
}
const float PackUpscale = 256. / 255.;const float UnpackDownscale = 255. / 256.;const float ShiftRight8 = 1. / 256.;
const float Inv255 = 1. / 255.;
const vec4 PackFactors = vec4( 1.0, 256.0, 256.0 * 256.0, 256.0 * 256.0 * 256.0 );
const vec2 UnpackFactors2 = vec2( UnpackDownscale, 1.0 / PackFactors.g );
const vec3 UnpackFactors3 = vec3( UnpackDownscale / PackFactors.rg, 1.0 / PackFactors.b );
const vec4 UnpackFactors4 = vec4( UnpackDownscale / PackFactors.rgb, 1.0 / PackFactors.a );
vec4 packDepthToRGBA( const in float v ) {
	if( v <= 0.0 )
		return vec4( 0., 0., 0., 0. );
	if( v >= 1.0 )
		return vec4( 1., 1., 1., 1. );
	float vuf;
	float af = modf( v * PackFactors.a, vuf );
	float bf = modf( vuf * ShiftRight8, vuf );
	float gf = modf( vuf * ShiftRight8, vuf );
	return vec4( vuf * Inv255, gf * PackUpscale, bf * PackUpscale, af );
}
vec3 packDepthToRGB( const in float v ) {
	if( v <= 0.0 )
		return vec3( 0., 0., 0. );
	if( v >= 1.0 )
		return vec3( 1., 1., 1. );
	float vuf;
	float bf = modf( v * PackFactors.b, vuf );
	float gf = modf( vuf * ShiftRight8, vuf );
	return vec3( vuf * Inv255, gf * PackUpscale, bf );
}
vec2 packDepthToRG( const in float v ) {
	if( v <= 0.0 )
		return vec2( 0., 0. );
	if( v >= 1.0 )
		return vec2( 1., 1. );
	float vuf;
	float gf = modf( v * 256., vuf );
	return vec2( vuf * Inv255, gf );
}
float unpackRGBAToDepth( const in vec4 v ) {
	return dot( v, UnpackFactors4 );
}
float unpackRGBToDepth( const in vec3 v ) {
	return dot( v, UnpackFactors3 );
}
float unpackRGToDepth( const in vec2 v ) {
	return v.r * UnpackFactors2.r + v.g * UnpackFactors2.g;
}
vec4 pack2HalfToRGBA( const in vec2 v ) {
	vec4 r = vec4( v.x, fract( v.x * 255.0 ), v.y, fract( v.y * 255.0 ) );
	return vec4( r.x - r.y / 255.0, r.y, r.z - r.w / 255.0, r.w );
}
vec2 unpackRGBATo2Half( const in vec4 v ) {
	return vec2( v.x + ( v.y / 255.0 ), v.z + ( v.w / 255.0 ) );
}
float viewZToOrthographicDepth( const in float viewZ, const in float near, const in float far ) {
	return ( viewZ + near ) / ( near - far );
}
float orthographicDepthToViewZ( const in float depth, const in float near, const in float far ) {
	#ifdef USE_REVERSED_DEPTH_BUFFER
	
		return depth * ( far - near ) - far;
	#else
		return depth * ( near - far ) - near;
	#endif
}
float viewZToPerspectiveDepth( const in float viewZ, const in float near, const in float far ) {
	return ( ( near + viewZ ) * far ) / ( ( far - near ) * viewZ );
}
float perspectiveDepthToViewZ( const in float depth, const in float near, const in float far ) {
	
	#ifdef USE_REVERSED_DEPTH_BUFFER
		return ( near * far ) / ( ( near - far ) * depth - near );
	#else
		return ( near * far ) / ( ( far - near ) * depth - far );
	#endif
}`,ID=`#ifdef PREMULTIPLIED_ALPHA
	gl_FragColor.rgb *= gl_FragColor.a;
#endif`,zD=`vec4 mvPosition = vec4( transformed, 1.0 );
#ifdef USE_BATCHING
	mvPosition = batchingMatrix * mvPosition;
#endif
#ifdef USE_INSTANCING
	mvPosition = instanceMatrix * mvPosition;
#endif
mvPosition = modelViewMatrix * mvPosition;
gl_Position = projectionMatrix * mvPosition;`,_D=`#ifdef DITHERING
	gl_FragColor.rgb = dithering( gl_FragColor.rgb );
#endif`,PD=`#ifdef DITHERING
	vec3 dithering( vec3 color ) {
		float grid_position = rand( gl_FragCoord.xy );
		vec3 dither_shift_RGB = vec3( 0.25 / 255.0, -0.25 / 255.0, 0.25 / 255.0 );
		dither_shift_RGB = mix( 2.0 * dither_shift_RGB, -2.0 * dither_shift_RGB, grid_position );
		return color + dither_shift_RGB;
	}
#endif`,AD=`float roughnessFactor = roughness;
#ifdef USE_ROUGHNESSMAP
	vec4 texelRoughness = texture2D( roughnessMap, vRoughnessMapUv );
	roughnessFactor *= texelRoughness.g;
#endif`,kD=`#ifdef USE_ROUGHNESSMAP
	uniform sampler2D roughnessMap;
#endif`,CD=`#if NUM_SPOT_LIGHT_COORDS > 0
	varying vec4 vSpotLightCoord[ NUM_SPOT_LIGHT_COORDS ];
#endif
#if NUM_SPOT_LIGHT_MAPS > 0
	uniform sampler2D spotLightMap[ NUM_SPOT_LIGHT_MAPS ];
#endif
#ifdef USE_SHADOWMAP
	#if NUM_SUN_LIGHT_SHADOWS > 0
		#define SUN_LIGHT_CASCADES 2
		#if defined( SHADOWMAP_TYPE_PCF )
			uniform sampler2DShadow sunShadowMap[ NUM_SUN_LIGHT_SHADOWS ];
		#else
			uniform sampler2D sunShadowMap[ NUM_SUN_LIGHT_SHADOWS ];
		#endif
		uniform mat4 sunShadowMatrix[ NUM_SUN_LIGHT_SHADOWS * SUN_LIGHT_CASCADES ];
		uniform vec4 sunShadowCascade[ NUM_SUN_LIGHT_SHADOWS * SUN_LIGHT_CASCADES ];
		varying vec4 vSunShadowWorldPosition;
		varying vec3 vSunShadowWorldNormal;
		struct SunLightShadow {
			float shadowIntensity;
			float shadowBias;
			float shadowNormalBias;
			float shadowRadius;
			vec2 shadowMapSize;
		};
		uniform SunLightShadow sunLightShadows[ NUM_SUN_LIGHT_SHADOWS ];
	#endif
	#if NUM_DIR_LIGHT_SHADOWS > 0
		#if defined( SHADOWMAP_TYPE_PCF )
			uniform sampler2DShadow directionalShadowMap[ NUM_DIR_LIGHT_SHADOWS ];
		#else
			uniform sampler2D directionalShadowMap[ NUM_DIR_LIGHT_SHADOWS ];
		#endif
		varying vec4 vDirectionalShadowCoord[ NUM_DIR_LIGHT_SHADOWS ];
		struct DirectionalLightShadow {
			float shadowIntensity;
			float shadowBias;
			float shadowNormalBias;
			float shadowRadius;
			vec2 shadowMapSize;
		};
		uniform DirectionalLightShadow directionalLightShadows[ NUM_DIR_LIGHT_SHADOWS ];
	#endif
	#if NUM_SPOT_LIGHT_SHADOWS > 0
		#if defined( SHADOWMAP_TYPE_PCF )
			uniform sampler2DShadow spotShadowMap[ NUM_SPOT_LIGHT_SHADOWS ];
		#else
			uniform sampler2D spotShadowMap[ NUM_SPOT_LIGHT_SHADOWS ];
		#endif
		struct SpotLightShadow {
			float shadowIntensity;
			float shadowBias;
			float shadowNormalBias;
			float shadowRadius;
			vec2 shadowMapSize;
		};
		uniform SpotLightShadow spotLightShadows[ NUM_SPOT_LIGHT_SHADOWS ];
	#endif
	#if NUM_POINT_LIGHT_SHADOWS > 0
		#if defined( SHADOWMAP_TYPE_PCF )
			uniform samplerCubeShadow pointShadowMap[ NUM_POINT_LIGHT_SHADOWS ];
		#elif defined( SHADOWMAP_TYPE_BASIC )
			uniform samplerCube pointShadowMap[ NUM_POINT_LIGHT_SHADOWS ];
		#endif
		varying vec4 vPointShadowCoord[ NUM_POINT_LIGHT_SHADOWS ];
		struct PointLightShadow {
			float shadowIntensity;
			float shadowBias;
			float shadowNormalBias;
			float shadowRadius;
			vec2 shadowMapSize;
			float shadowCameraNear;
			float shadowCameraFar;
		};
		uniform PointLightShadow pointLightShadows[ NUM_POINT_LIGHT_SHADOWS ];
	#endif
	#if defined( SHADOWMAP_TYPE_PCF )
		float interleavedGradientNoise( vec2 position ) {
			return fract( 52.9829189 * fract( dot( position, vec2( 0.06711056, 0.00583715 ) ) ) );
		}
		vec2 vogelDiskSample( int sampleIndex, int samplesCount, float phi ) {
			const float goldenAngle = 2.399963229728653;
			float r = sqrt( ( float( sampleIndex ) + 0.5 ) / float( samplesCount ) );
			float theta = float( sampleIndex ) * goldenAngle + phi;
			return vec2( cos( theta ), sin( theta ) ) * r;
		}
	#endif
	#if defined( SHADOWMAP_TYPE_PCF )
		float getShadow( sampler2DShadow shadowMap, vec2 shadowMapSize, float shadowIntensity, float shadowBias, float shadowRadius, vec4 shadowCoord ) {
			float shadow = 1.0;
			shadowCoord.xyz /= shadowCoord.w;
			#ifdef USE_REVERSED_DEPTH_BUFFER
				shadowCoord.z -= shadowBias;
			#else
				shadowCoord.z += shadowBias;
			#endif
			bool inFrustum = shadowCoord.x >= 0.0 && shadowCoord.x <= 1.0 && shadowCoord.y >= 0.0 && shadowCoord.y <= 1.0;
			bool frustumTest = inFrustum && shadowCoord.z <= 1.0;
			if ( frustumTest ) {
				vec2 texelSize = vec2( 1.0 ) / shadowMapSize;
				vec2 radius = shadowRadius * texelSize;
				float phi = interleavedGradientNoise( gl_FragCoord.xy ) * PI2;
				shadow = (
					texture( shadowMap, vec3( shadowCoord.xy + vogelDiskSample( 0, 5, phi ) * radius, shadowCoord.z ) ) +
					texture( shadowMap, vec3( shadowCoord.xy + vogelDiskSample( 1, 5, phi ) * radius, shadowCoord.z ) ) +
					texture( shadowMap, vec3( shadowCoord.xy + vogelDiskSample( 2, 5, phi ) * radius, shadowCoord.z ) ) +
					texture( shadowMap, vec3( shadowCoord.xy + vogelDiskSample( 3, 5, phi ) * radius, shadowCoord.z ) ) +
					texture( shadowMap, vec3( shadowCoord.xy + vogelDiskSample( 4, 5, phi ) * radius, shadowCoord.z ) )
				) * 0.2;
			}
			return mix( 1.0, shadow, shadowIntensity );
		}
	#elif defined( SHADOWMAP_TYPE_VSM )
		float getShadow( sampler2D shadowMap, vec2 shadowMapSize, float shadowIntensity, float shadowBias, float shadowRadius, vec4 shadowCoord ) {
			float shadow = 1.0;
			shadowCoord.xyz /= shadowCoord.w;
			#ifdef USE_REVERSED_DEPTH_BUFFER
				shadowCoord.z -= shadowBias;
			#else
				shadowCoord.z += shadowBias;
			#endif
			bool inFrustum = shadowCoord.x >= 0.0 && shadowCoord.x <= 1.0 && shadowCoord.y >= 0.0 && shadowCoord.y <= 1.0;
			bool frustumTest = inFrustum && shadowCoord.z <= 1.0;
			if ( frustumTest ) {
				vec2 distribution = textureLod( shadowMap, shadowCoord.xy, 0.0 ).rg;
				float mean = distribution.x;
				float variance = distribution.y * distribution.y;
				#ifdef USE_REVERSED_DEPTH_BUFFER
					float hard_shadow = step( mean, shadowCoord.z );
				#else
					float hard_shadow = step( shadowCoord.z, mean );
				#endif
				
				if ( hard_shadow == 1.0 ) {
					shadow = 1.0;
				} else {
					variance = max( variance, 0.0000001 );
					float d = shadowCoord.z - mean;
					float p_max = variance / ( variance + d * d );
					p_max = clamp( ( p_max - 0.3 ) / 0.65, 0.0, 1.0 );
					shadow = max( hard_shadow, p_max );
				}
			}
			return mix( 1.0, shadow, shadowIntensity );
		}
	#else
		float getShadow( sampler2D shadowMap, vec2 shadowMapSize, float shadowIntensity, float shadowBias, float shadowRadius, vec4 shadowCoord ) {
			float shadow = 1.0;
			shadowCoord.xyz /= shadowCoord.w;
			#ifdef USE_REVERSED_DEPTH_BUFFER
				shadowCoord.z -= shadowBias;
			#else
				shadowCoord.z += shadowBias;
			#endif
			bool inFrustum = shadowCoord.x >= 0.0 && shadowCoord.x <= 1.0 && shadowCoord.y >= 0.0 && shadowCoord.y <= 1.0;
			bool frustumTest = inFrustum && shadowCoord.z <= 1.0;
			if ( frustumTest ) {
				float depth = textureLod( shadowMap, shadowCoord.xy, 0.0 ).r;
				#ifdef USE_REVERSED_DEPTH_BUFFER
					shadow = step( depth, shadowCoord.z );
				#else
					shadow = step( shadowCoord.z, depth );
				#endif
			}
			return mix( 1.0, shadow, shadowIntensity );
		}
	#endif
	#if NUM_SUN_LIGHT_SHADOWS > 0
		float getSunShadow(
			#if defined( SHADOWMAP_TYPE_PCF )
				sampler2DShadow shadowMap,
			#else
				sampler2D shadowMap,
			#endif
			SunLightShadow sunLightShadow,
			int shadowIndex
		) {
			vec4 shadowWorldPosition = vec4( vSunShadowWorldPosition.xyz + vSunShadowWorldNormal * sunLightShadow.shadowNormalBias, 1.0 );
			float viewDepth = vSunShadowWorldPosition.w;
			int cascadeOffset = shadowIndex * SUN_LIGHT_CASCADES;
			float shadow = 1.0;
			for ( int i = SUN_LIGHT_CASCADES - 1; i >= 0; i -- ) {
				vec4 cascade = sunShadowCascade[ cascadeOffset + i ];
				if ( viewDepth >= cascade.x && viewDepth < cascade.y ) {
					float cascadeShadow = getShadow(
						shadowMap,
						sunLightShadow.shadowMapSize,
						sunLightShadow.shadowIntensity,
						sunLightShadow.shadowBias,
						sunLightShadow.shadowRadius,
						sunShadowMatrix[ cascadeOffset + i ] * shadowWorldPosition
					);
					shadow = mix( cascadeShadow, shadow, smoothstep( cascade.z, cascade.y, viewDepth ) );
				}
			}
			return shadow;
		}
	#endif
	#if NUM_POINT_LIGHT_SHADOWS > 0
	#if defined( SHADOWMAP_TYPE_PCF )
	float getPointShadow( samplerCubeShadow shadowMap, vec2 shadowMapSize, float shadowIntensity, float shadowBias, float shadowRadius, vec4 shadowCoord, float shadowCameraNear, float shadowCameraFar ) {
		float shadow = 1.0;
		vec3 lightToPosition = shadowCoord.xyz;
		vec3 bd3D = normalize( lightToPosition );
		vec3 absVec = abs( lightToPosition );
		float viewSpaceZ = max( max( absVec.x, absVec.y ), absVec.z );
		if ( viewSpaceZ - shadowCameraFar <= 0.0 && viewSpaceZ - shadowCameraNear >= 0.0 ) {
			float lightDistance = length( lightToPosition );
			float depthRange = shadowCameraFar - shadowCameraNear;
			#ifdef USE_REVERSED_DEPTH_BUFFER
				float depthA = - shadowCameraNear / depthRange - shadowBias;
				float depthB = shadowCameraNear * shadowCameraFar / ( depthRange * lightDistance );
			#else
				float depthA = shadowCameraFar / depthRange + shadowBias;
				float depthB = - shadowCameraNear * shadowCameraFar / ( depthRange * lightDistance );
			#endif
			float texelSize = shadowRadius / shadowMapSize.x;
			vec3 absDir = abs( bd3D );
			vec3 tangent = absDir.x > absDir.z ? vec3( 0.0, 1.0, 0.0 ) : vec3( 1.0, 0.0, 0.0 );
			tangent = normalize( cross( bd3D, tangent ) );
			vec3 bitangent = cross( bd3D, tangent );
			float phi = interleavedGradientNoise( gl_FragCoord.xy ) * PI2;
			shadow = 0.0;
			for ( int i = 0; i < 5; i ++ ) {
				vec2 offset = vogelDiskSample( i, 5, phi );
				vec3 direction = bd3D + ( tangent * offset.x + bitangent * offset.y ) * texelSize;
				vec3 absDirection = abs( direction );
				float dp = depthA + depthB / max( max( absDirection.x, absDirection.y ), absDirection.z );
				shadow += texture( shadowMap, vec4( direction, dp ) );
			}
			shadow *= 0.2;
		}
		return mix( 1.0, shadow, shadowIntensity );
	}
	#elif defined( SHADOWMAP_TYPE_BASIC )
	float getPointShadow( samplerCube shadowMap, vec2 shadowMapSize, float shadowIntensity, float shadowBias, float shadowRadius, vec4 shadowCoord, float shadowCameraNear, float shadowCameraFar ) {
		float shadow = 1.0;
		vec3 lightToPosition = shadowCoord.xyz;
		vec3 absVec = abs( lightToPosition );
		float viewSpaceZ = max( max( absVec.x, absVec.y ), absVec.z );
		if ( viewSpaceZ - shadowCameraFar <= 0.0 && viewSpaceZ - shadowCameraNear >= 0.0 ) {
			float dp = ( shadowCameraFar * ( viewSpaceZ - shadowCameraNear ) ) / ( viewSpaceZ * ( shadowCameraFar - shadowCameraNear ) );
			dp += shadowBias;
			vec3 bd3D = normalize( lightToPosition );
			float depth = textureLod( shadowMap, bd3D, 0.0 ).r;
			#ifdef USE_REVERSED_DEPTH_BUFFER
				depth = 1.0 - depth;
			#endif
			shadow = step( dp, depth );
		}
		return mix( 1.0, shadow, shadowIntensity );
	}
	#endif
	#endif
#endif`,TD=`#if NUM_SPOT_LIGHT_COORDS > 0
	uniform mat4 spotLightMatrix[ NUM_SPOT_LIGHT_COORDS ];
	varying vec4 vSpotLightCoord[ NUM_SPOT_LIGHT_COORDS ];
#endif
#ifdef USE_SHADOWMAP
	#if NUM_SUN_LIGHT_SHADOWS > 0
		varying vec4 vSunShadowWorldPosition;
		varying vec3 vSunShadowWorldNormal;
	#endif
	#if NUM_DIR_LIGHT_SHADOWS > 0
		uniform mat4 directionalShadowMatrix[ NUM_DIR_LIGHT_SHADOWS ];
		varying vec4 vDirectionalShadowCoord[ NUM_DIR_LIGHT_SHADOWS ];
		struct DirectionalLightShadow {
			float shadowIntensity;
			float shadowBias;
			float shadowNormalBias;
			float shadowRadius;
			vec2 shadowMapSize;
		};
		uniform DirectionalLightShadow directionalLightShadows[ NUM_DIR_LIGHT_SHADOWS ];
	#endif
	#if NUM_SPOT_LIGHT_SHADOWS > 0
		struct SpotLightShadow {
			float shadowIntensity;
			float shadowBias;
			float shadowNormalBias;
			float shadowRadius;
			vec2 shadowMapSize;
		};
		uniform SpotLightShadow spotLightShadows[ NUM_SPOT_LIGHT_SHADOWS ];
	#endif
	#if NUM_POINT_LIGHT_SHADOWS > 0
		uniform mat4 pointShadowMatrix[ NUM_POINT_LIGHT_SHADOWS ];
		varying vec4 vPointShadowCoord[ NUM_POINT_LIGHT_SHADOWS ];
		struct PointLightShadow {
			float shadowIntensity;
			float shadowBias;
			float shadowNormalBias;
			float shadowRadius;
			vec2 shadowMapSize;
			float shadowCameraNear;
			float shadowCameraFar;
		};
		uniform PointLightShadow pointLightShadows[ NUM_POINT_LIGHT_SHADOWS ];
	#endif
#endif`,wD=`#if ( defined( USE_SHADOWMAP ) && ( NUM_DIR_LIGHT_SHADOWS > 0 || NUM_SUN_LIGHT_SHADOWS > 0 || NUM_POINT_LIGHT_SHADOWS > 0 ) ) || ( NUM_SPOT_LIGHT_COORDS > 0 )
	#ifdef HAS_NORMAL
		vec3 shadowWorldNormal = transformNormalByInverseViewMatrix( transformedNormal, viewMatrix );
	#else
		vec3 shadowWorldNormal = vec3( 0.0 );
	#endif
	vec4 shadowWorldPosition;
#endif
#if defined( USE_SHADOWMAP )
	#if NUM_SUN_LIGHT_SHADOWS > 0
		vSunShadowWorldPosition = vec4( worldPosition.xyz, - mvPosition.z );
		vSunShadowWorldNormal = shadowWorldNormal;
	#endif
	#if NUM_DIR_LIGHT_SHADOWS > 0
		#pragma unroll_loop_start
		for ( int i = 0; i < NUM_DIR_LIGHT_SHADOWS; i ++ ) {
			shadowWorldPosition = worldPosition + vec4( shadowWorldNormal * directionalLightShadows[ i ].shadowNormalBias, 0 );
			vDirectionalShadowCoord[ i ] = directionalShadowMatrix[ i ] * shadowWorldPosition;
		}
		#pragma unroll_loop_end
	#endif
	#if NUM_POINT_LIGHT_SHADOWS > 0
		#pragma unroll_loop_start
		for ( int i = 0; i < NUM_POINT_LIGHT_SHADOWS; i ++ ) {
			shadowWorldPosition = worldPosition + vec4( shadowWorldNormal * pointLightShadows[ i ].shadowNormalBias, 0 );
			vPointShadowCoord[ i ] = pointShadowMatrix[ i ] * shadowWorldPosition;
		}
		#pragma unroll_loop_end
	#endif
#endif
#if NUM_SPOT_LIGHT_COORDS > 0
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_SPOT_LIGHT_COORDS; i ++ ) {
		shadowWorldPosition = worldPosition;
		#if ( defined( USE_SHADOWMAP ) && UNROLLED_LOOP_INDEX < NUM_SPOT_LIGHT_SHADOWS )
			shadowWorldPosition.xyz += shadowWorldNormal * spotLightShadows[ i ].shadowNormalBias;
		#endif
		vSpotLightCoord[ i ] = spotLightMatrix[ i ] * shadowWorldPosition;
	}
	#pragma unroll_loop_end
#endif`,SD=`float getShadowMask() {
	float shadow = 1.0;
	#ifdef USE_SHADOWMAP
	#if NUM_SUN_LIGHT_SHADOWS > 0
	SunLightShadow sunLight;
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_SUN_LIGHT_SHADOWS; i ++ ) {
		sunLight = sunLightShadows[ i ];
		shadow *= receiveShadow ? getSunShadow( sunShadowMap[ i ], sunLight, UNROLLED_LOOP_INDEX ) : 1.0;
	}
	#pragma unroll_loop_end
	#endif
	#if NUM_DIR_LIGHT_SHADOWS > 0
	DirectionalLightShadow directionalLight;
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_DIR_LIGHT_SHADOWS; i ++ ) {
		directionalLight = directionalLightShadows[ i ];
		shadow *= receiveShadow ? getShadow( directionalShadowMap[ i ], directionalLight.shadowMapSize, directionalLight.shadowIntensity, directionalLight.shadowBias, directionalLight.shadowRadius, vDirectionalShadowCoord[ i ] ) : 1.0;
	}
	#pragma unroll_loop_end
	#endif
	#if NUM_SPOT_LIGHT_SHADOWS > 0
	SpotLightShadow spotLight;
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_SPOT_LIGHT_SHADOWS; i ++ ) {
		spotLight = spotLightShadows[ i ];
		shadow *= receiveShadow ? getShadow( spotShadowMap[ i ], spotLight.shadowMapSize, spotLight.shadowIntensity, spotLight.shadowBias, spotLight.shadowRadius, vSpotLightCoord[ i ] ) : 1.0;
	}
	#pragma unroll_loop_end
	#endif
	#if NUM_POINT_LIGHT_SHADOWS > 0 && ( defined( SHADOWMAP_TYPE_PCF ) || defined( SHADOWMAP_TYPE_BASIC ) )
	PointLightShadow pointLight;
	#pragma unroll_loop_start
	for ( int i = 0; i < NUM_POINT_LIGHT_SHADOWS; i ++ ) {
		pointLight = pointLightShadows[ i ];
		shadow *= receiveShadow ? getPointShadow( pointShadowMap[ i ], pointLight.shadowMapSize, pointLight.shadowIntensity, pointLight.shadowBias, pointLight.shadowRadius, vPointShadowCoord[ i ], pointLight.shadowCameraNear, pointLight.shadowCameraFar ) : 1.0;
	}
	#pragma unroll_loop_end
	#endif
	#endif
	return shadow;
}`,jD=`#ifdef USE_SKINNING
	mat4 boneMatX = getBoneMatrix( skinIndex.x );
	mat4 boneMatY = getBoneMatrix( skinIndex.y );
	mat4 boneMatZ = getBoneMatrix( skinIndex.z );
	mat4 boneMatW = getBoneMatrix( skinIndex.w );
#endif`,vD=`#ifdef USE_SKINNING
	uniform mat4 bindMatrix;
	uniform mat4 bindMatrixInverse;
	uniform highp sampler2D boneTexture;
	mat4 getBoneMatrix( const in float i ) {
		int size = textureSize( boneTexture, 0 ).x;
		int j = int( i ) * 4;
		int x = j % size;
		int y = j / size;
		vec4 v1 = texelFetch( boneTexture, ivec2( x, y ), 0 );
		vec4 v2 = texelFetch( boneTexture, ivec2( x + 1, y ), 0 );
		vec4 v3 = texelFetch( boneTexture, ivec2( x + 2, y ), 0 );
		vec4 v4 = texelFetch( boneTexture, ivec2( x + 3, y ), 0 );
		return mat4( v1, v2, v3, v4 );
	}
#endif`,fD=`#ifdef USE_SKINNING
	vec4 skinVertex = bindMatrix * vec4( transformed, 1.0 );
	vec4 skinned = vec4( 0.0 );
	skinned += boneMatX * skinVertex * skinWeight.x;
	skinned += boneMatY * skinVertex * skinWeight.y;
	skinned += boneMatZ * skinVertex * skinWeight.z;
	skinned += boneMatW * skinVertex * skinWeight.w;
	transformed = ( bindMatrixInverse * skinned ).xyz;
#endif`,yD=`#ifdef USE_SKINNING
	mat4 skinMatrix = mat4( 0.0 );
	skinMatrix += skinWeight.x * boneMatX;
	skinMatrix += skinWeight.y * boneMatY;
	skinMatrix += skinWeight.z * boneMatZ;
	skinMatrix += skinWeight.w * boneMatW;
	skinMatrix = bindMatrixInverse * skinMatrix * bindMatrix;
	objectNormal = vec4( skinMatrix * vec4( objectNormal, 0.0 ) ).xyz;
	#ifdef USE_TANGENT
		objectTangent = vec4( skinMatrix * vec4( objectTangent, 0.0 ) ).xyz;
	#endif
#endif`,bD=`float specularStrength;
#ifdef USE_SPECULARMAP
	vec4 texelSpecular = texture2D( specularMap, vSpecularMapUv );
	specularStrength = texelSpecular.r;
#else
	specularStrength = 1.0;
#endif`,hD=`#ifdef USE_SPECULARMAP
	uniform sampler2D specularMap;
#endif`,xD=`#if defined( TONE_MAPPING )
	gl_FragColor.rgb = toneMapping( gl_FragColor.rgb );
#endif`,pD=`#ifndef saturate
#define saturate( a ) clamp( a, 0.0, 1.0 )
#endif
uniform float toneMappingExposure;
vec3 LinearToneMapping( vec3 color ) {
	return saturate( toneMappingExposure * color );
}
vec3 ReinhardToneMapping( vec3 color ) {
	color *= toneMappingExposure;
	return saturate( color / ( vec3( 1.0 ) + color ) );
}
vec3 CineonToneMapping( vec3 color ) {
	color *= toneMappingExposure;
	color = max( vec3( 0.0 ), color - 0.004 );
	return pow( ( color * ( 6.2 * color + 0.5 ) ) / ( color * ( 6.2 * color + 1.7 ) + 0.06 ), vec3( 2.2 ) );
}
vec3 RRTAndODTFit( vec3 v ) {
	vec3 a = v * ( v + 0.0245786 ) - 0.000090537;
	vec3 b = v * ( 0.983729 * v + 0.4329510 ) + 0.238081;
	return a / b;
}
vec3 ACESFilmicToneMapping( vec3 color ) {
	const mat3 ACESInputMat = mat3(
		vec3( 0.59719, 0.07600, 0.02840 ),		vec3( 0.35458, 0.90834, 0.13383 ),
		vec3( 0.04823, 0.01566, 0.83777 )
	);
	const mat3 ACESOutputMat = mat3(
		vec3(  1.60475, -0.10208, -0.00327 ),		vec3( -0.53108,  1.10813, -0.07276 ),
		vec3( -0.07367, -0.00605,  1.07602 )
	);
	color *= toneMappingExposure / 0.6;
	color = ACESInputMat * color;
	color = RRTAndODTFit( color );
	color = ACESOutputMat * color;
	return saturate( color );
}
const mat3 LINEAR_REC2020_TO_LINEAR_SRGB = mat3(
	vec3( 1.6605, - 0.1246, - 0.0182 ),
	vec3( - 0.5876, 1.1329, - 0.1006 ),
	vec3( - 0.0728, - 0.0083, 1.1187 )
);
const mat3 LINEAR_SRGB_TO_LINEAR_REC2020 = mat3(
	vec3( 0.6274, 0.0691, 0.0164 ),
	vec3( 0.3293, 0.9195, 0.0880 ),
	vec3( 0.0433, 0.0113, 0.8956 )
);
vec3 agxDefaultContrastApprox( vec3 x ) {
	vec3 x2 = x * x;
	vec3 x4 = x2 * x2;
	return + 15.5 * x4 * x2
		- 40.14 * x4 * x
		+ 31.96 * x4
		- 6.868 * x2 * x
		+ 0.4298 * x2
		+ 0.1191 * x
		- 0.00232;
}
vec3 AgXToneMapping( vec3 color ) {
	const mat3 AgXInsetMatrix = mat3(
		vec3( 0.856627153315983, 0.137318972929847, 0.11189821299995 ),
		vec3( 0.0951212405381588, 0.761241990602591, 0.0767994186031903 ),
		vec3( 0.0482516061458583, 0.101439036467562, 0.811302368396859 )
	);
	const mat3 AgXOutsetMatrix = mat3(
		vec3( 1.1271005818144368, - 0.1413297634984383, - 0.14132976349843826 ),
		vec3( - 0.11060664309660323, 1.157823702216272, - 0.11060664309660294 ),
		vec3( - 0.016493938717834573, - 0.016493938717834257, 1.2519364065950405 )
	);
	const float AgxMinEv = - 12.47393;	const float AgxMaxEv = 4.026069;
	color *= toneMappingExposure;
	color = LINEAR_SRGB_TO_LINEAR_REC2020 * color;
	color = AgXInsetMatrix * color;
	color = max( color, 1e-10 );	color = log2( color );
	color = ( color - AgxMinEv ) / ( AgxMaxEv - AgxMinEv );
	color = clamp( color, 0.0, 1.0 );
	color = agxDefaultContrastApprox( color );
	color = AgXOutsetMatrix * color;
	color = pow( max( vec3( 0.0 ), color ), vec3( 2.2 ) );
	color = LINEAR_REC2020_TO_LINEAR_SRGB * color;
	color = clamp( color, 0.0, 1.0 );
	return color;
}
vec3 NeutralToneMapping( vec3 color ) {
	const float StartCompression = 0.8 - 0.04;
	const float Desaturation = 0.15;
	color *= toneMappingExposure;
	float x = min( color.r, min( color.g, color.b ) );
	float offset = x < 0.08 ? x - 6.25 * x * x : 0.04;
	color -= offset;
	float peak = max( color.r, max( color.g, color.b ) );
	if ( peak < StartCompression ) return color;
	float d = 1. - StartCompression;
	float newPeak = 1. - d * d / ( peak + d - StartCompression );
	color *= newPeak / peak;
	float g = 1. - 1. / ( Desaturation * ( peak - newPeak ) + 1. );
	return mix( color, vec3( newPeak ), g );
}
vec3 CustomToneMapping( vec3 color ) { return color; }`,gD=`#ifdef USE_TRANSMISSION
	material.transmission = transmission;
	material.transmissionAlpha = 1.0;
	material.thickness = thickness;
	material.attenuationDistance = attenuationDistance;
	material.attenuationColor = attenuationColor;
	#ifdef USE_TRANSMISSIONMAP
		material.transmission *= texture2D( transmissionMap, vTransmissionMapUv ).r;
	#endif
	#ifdef USE_THICKNESSMAP
		material.thickness *= texture2D( thicknessMap, vThicknessMapUv ).g;
	#endif
	vec3 pos = vWorldPosition;
	vec3 v = normalize( cameraPosition - pos );
	vec3 n = transformNormalByInverseViewMatrix( normal, viewMatrix );
	vec4 transmitted = getIBLVolumeRefraction(
		n, v, material.roughness, material.diffuseContribution, material.specularColorBlended, material.specularF90,
		pos, modelMatrix, viewMatrix, projectionMatrix, material.dispersion, material.ior, material.thickness,
		material.attenuationColor, material.attenuationDistance );
	material.transmissionAlpha = mix( material.transmissionAlpha, transmitted.a, material.transmission );
	totalDiffuse = mix( totalDiffuse, transmitted.rgb, material.transmission );
#endif`,mD=`#ifdef USE_TRANSMISSION
	uniform float transmission;
	uniform float thickness;
	uniform float attenuationDistance;
	uniform vec3 attenuationColor;
	#ifdef USE_TRANSMISSIONMAP
		uniform sampler2D transmissionMap;
	#endif
	#ifdef USE_THICKNESSMAP
		uniform sampler2D thicknessMap;
	#endif
	uniform vec2 transmissionSamplerSize;
	uniform sampler2D transmissionSamplerMap;
	uniform mat4 modelMatrix;
	uniform mat4 projectionMatrix;
	varying vec3 vWorldPosition;
	float w0( float a ) {
		return ( 1.0 / 6.0 ) * ( a * ( a * ( - a + 3.0 ) - 3.0 ) + 1.0 );
	}
	float w1( float a ) {
		return ( 1.0 / 6.0 ) * ( a *  a * ( 3.0 * a - 6.0 ) + 4.0 );
	}
	float w2( float a ){
		return ( 1.0 / 6.0 ) * ( a * ( a * ( - 3.0 * a + 3.0 ) + 3.0 ) + 1.0 );
	}
	float w3( float a ) {
		return ( 1.0 / 6.0 ) * ( a * a * a );
	}
	float g0( float a ) {
		return w0( a ) + w1( a );
	}
	float g1( float a ) {
		return w2( a ) + w3( a );
	}
	float h0( float a ) {
		return - 1.0 + w1( a ) / ( w0( a ) + w1( a ) );
	}
	float h1( float a ) {
		return 1.0 + w3( a ) / ( w2( a ) + w3( a ) );
	}
	vec4 bicubic( sampler2D tex, vec2 uv, vec4 texelSize, float lod ) {
		uv = uv * texelSize.zw + 0.5;
		vec2 iuv = floor( uv );
		vec2 fuv = fract( uv );
		float g0x = g0( fuv.x );
		float g1x = g1( fuv.x );
		float h0x = h0( fuv.x );
		float h1x = h1( fuv.x );
		float h0y = h0( fuv.y );
		float h1y = h1( fuv.y );
		vec2 p0 = ( vec2( iuv.x + h0x, iuv.y + h0y ) - 0.5 ) * texelSize.xy;
		vec2 p1 = ( vec2( iuv.x + h1x, iuv.y + h0y ) - 0.5 ) * texelSize.xy;
		vec2 p2 = ( vec2( iuv.x + h0x, iuv.y + h1y ) - 0.5 ) * texelSize.xy;
		vec2 p3 = ( vec2( iuv.x + h1x, iuv.y + h1y ) - 0.5 ) * texelSize.xy;
		return g0( fuv.y ) * ( g0x * textureLod( tex, p0, lod ) + g1x * textureLod( tex, p1, lod ) ) +
			g1( fuv.y ) * ( g0x * textureLod( tex, p2, lod ) + g1x * textureLod( tex, p3, lod ) );
	}
	vec4 textureBicubic( sampler2D sampler, vec2 uv, float lod ) {
		vec2 fLodSize = vec2( textureSize( sampler, int( lod ) ) );
		vec2 cLodSize = vec2( textureSize( sampler, int( lod + 1.0 ) ) );
		vec2 fLodSizeInv = 1.0 / fLodSize;
		vec2 cLodSizeInv = 1.0 / cLodSize;
		vec4 fSample = bicubic( sampler, uv, vec4( fLodSizeInv, fLodSize ), floor( lod ) );
		vec4 cSample = bicubic( sampler, uv, vec4( cLodSizeInv, cLodSize ), ceil( lod ) );
		return mix( fSample, cSample, fract( lod ) );
	}
	vec3 getVolumeTransmissionRay( const in vec3 n, const in vec3 v, const in float thickness, const in float ior, const in mat4 modelMatrix ) {
		vec3 refractionVector = refract( - v, normalize( n ), 1.0 / ior );
		vec3 modelScale;
		modelScale.x = length( vec3( modelMatrix[ 0 ].xyz ) );
		modelScale.y = length( vec3( modelMatrix[ 1 ].xyz ) );
		modelScale.z = length( vec3( modelMatrix[ 2 ].xyz ) );
		return normalize( refractionVector ) * thickness * modelScale;
	}
	float applyIorToRoughness( const in float roughness, const in float ior ) {
		return roughness * clamp( ior * 2.0 - 2.0, 0.0, 1.0 );
	}
	vec4 getTransmissionSample( const in vec2 fragCoord, const in float roughness, const in float ior ) {
		float lod = log2( transmissionSamplerSize.x ) * applyIorToRoughness( roughness, ior );
		return textureBicubic( transmissionSamplerMap, fragCoord.xy, lod );
	}
	vec3 volumeAttenuation( const in float transmissionDistance, const in vec3 attenuationColor, const in float attenuationDistance ) {
		if ( isinf( attenuationDistance ) ) {
			return vec3( 1.0 );
		} else {
			vec3 attenuationCoefficient = -log( attenuationColor ) / attenuationDistance;
			vec3 transmittance = exp( - attenuationCoefficient * transmissionDistance );			return transmittance;
		}
	}
	vec4 getIBLVolumeRefraction( const in vec3 n, const in vec3 v, const in float roughness, const in vec3 diffuseColor,
		const in vec3 specularColor, const in float specularF90, const in vec3 position, const in mat4 modelMatrix,
		const in mat4 viewMatrix, const in mat4 projMatrix, const in float dispersion, const in float ior, const in float thickness,
		const in vec3 attenuationColor, const in float attenuationDistance ) {
		vec4 transmittedLight;
		vec3 transmittance;
		#ifdef USE_DISPERSION
			float halfSpread = ( ior - 1.0 ) * 0.025 * dispersion;
			vec3 iors = vec3( ior - halfSpread, ior, ior + halfSpread );
			for ( int i = 0; i < 3; i ++ ) {
				vec3 transmissionRay = getVolumeTransmissionRay( n, v, thickness, iors[ i ], modelMatrix );
				vec3 refractedRayExit = position + transmissionRay;
				vec4 ndcPos = projMatrix * viewMatrix * vec4( refractedRayExit, 1.0 );
				vec2 refractionCoords = ndcPos.xy / ndcPos.w;
				refractionCoords += 1.0;
				refractionCoords /= 2.0;
				vec4 transmissionSample = getTransmissionSample( refractionCoords, roughness, iors[ i ] );
				transmittedLight[ i ] = transmissionSample[ i ];
				transmittedLight.a += transmissionSample.a;
				transmittance[ i ] = diffuseColor[ i ] * volumeAttenuation( length( transmissionRay ), attenuationColor, attenuationDistance )[ i ];
			}
			transmittedLight.a /= 3.0;
		#else
			vec3 transmissionRay = getVolumeTransmissionRay( n, v, thickness, ior, modelMatrix );
			vec3 refractedRayExit = position + transmissionRay;
			vec4 ndcPos = projMatrix * viewMatrix * vec4( refractedRayExit, 1.0 );
			vec2 refractionCoords = ndcPos.xy / ndcPos.w;
			refractionCoords += 1.0;
			refractionCoords /= 2.0;
			transmittedLight = getTransmissionSample( refractionCoords, roughness, ior );
			transmittance = diffuseColor * volumeAttenuation( length( transmissionRay ), attenuationColor, attenuationDistance );
		#endif
		vec3 attenuatedColor = transmittance * transmittedLight.rgb;
		vec3 F = EnvironmentBRDF( n, v, specularColor, specularF90, roughness );
		float transmittanceFactor = ( transmittance.r + transmittance.g + transmittance.b ) / 3.0;
		return vec4( ( 1.0 - F ) * attenuatedColor, 1.0 - ( 1.0 - transmittedLight.a ) * transmittanceFactor );
	}
#endif`,lD=`#if defined( USE_UV ) || defined( USE_ANISOTROPY )
	varying vec2 vUv;
#endif
#ifdef USE_MAP
	varying vec2 vMapUv;
#endif
#ifdef USE_ALPHAMAP
	varying vec2 vAlphaMapUv;
#endif
#ifdef USE_LIGHTMAP
	varying vec2 vLightMapUv;
#endif
#ifdef USE_AOMAP
	varying vec2 vAoMapUv;
#endif
#ifdef USE_BUMPMAP
	varying vec2 vBumpMapUv;
#endif
#ifdef USE_NORMALMAP
	varying vec2 vNormalMapUv;
#endif
#ifdef USE_EMISSIVEMAP
	varying vec2 vEmissiveMapUv;
#endif
#ifdef USE_METALNESSMAP
	varying vec2 vMetalnessMapUv;
#endif
#ifdef USE_ROUGHNESSMAP
	varying vec2 vRoughnessMapUv;
#endif
#ifdef USE_DIFFUSE_ROUGHNESSMAP
	varying vec2 vDiffuseRoughnessMapUv;
#endif
#ifdef USE_ANISOTROPYMAP
	varying vec2 vAnisotropyMapUv;
#endif
#ifdef USE_CLEARCOATMAP
	varying vec2 vClearcoatMapUv;
#endif
#ifdef USE_CLEARCOAT_NORMALMAP
	varying vec2 vClearcoatNormalMapUv;
#endif
#ifdef USE_CLEARCOAT_ROUGHNESSMAP
	varying vec2 vClearcoatRoughnessMapUv;
#endif
#ifdef USE_IRIDESCENCEMAP
	varying vec2 vIridescenceMapUv;
#endif
#ifdef USE_IRIDESCENCE_THICKNESSMAP
	varying vec2 vIridescenceThicknessMapUv;
#endif
#ifdef USE_SHEEN_COLORMAP
	varying vec2 vSheenColorMapUv;
#endif
#ifdef USE_SHEEN_ROUGHNESSMAP
	varying vec2 vSheenRoughnessMapUv;
#endif
#ifdef USE_SPECULARMAP
	varying vec2 vSpecularMapUv;
#endif
#ifdef USE_SPECULAR_COLORMAP
	varying vec2 vSpecularColorMapUv;
#endif
#ifdef USE_SPECULAR_INTENSITYMAP
	varying vec2 vSpecularIntensityMapUv;
#endif
#ifdef USE_TRANSMISSIONMAP
	uniform mat3 transmissionMapTransform;
	varying vec2 vTransmissionMapUv;
#endif
#ifdef USE_THICKNESSMAP
	uniform mat3 thicknessMapTransform;
	varying vec2 vThicknessMapUv;
#endif`,dD=`#if defined( USE_UV ) || defined( USE_ANISOTROPY )
	varying vec2 vUv;
#endif
#ifdef USE_MAP
	uniform mat3 mapTransform;
	varying vec2 vMapUv;
#endif
#ifdef USE_ALPHAMAP
	uniform mat3 alphaMapTransform;
	varying vec2 vAlphaMapUv;
#endif
#ifdef USE_LIGHTMAP
	uniform mat3 lightMapTransform;
	varying vec2 vLightMapUv;
#endif
#ifdef USE_AOMAP
	uniform mat3 aoMapTransform;
	varying vec2 vAoMapUv;
#endif
#ifdef USE_BUMPMAP
	uniform mat3 bumpMapTransform;
	varying vec2 vBumpMapUv;
#endif
#ifdef USE_NORMALMAP
	uniform mat3 normalMapTransform;
	varying vec2 vNormalMapUv;
#endif
#ifdef USE_DISPLACEMENTMAP
	uniform mat3 displacementMapTransform;
	varying vec2 vDisplacementMapUv;
#endif
#ifdef USE_EMISSIVEMAP
	uniform mat3 emissiveMapTransform;
	varying vec2 vEmissiveMapUv;
#endif
#ifdef USE_METALNESSMAP
	uniform mat3 metalnessMapTransform;
	varying vec2 vMetalnessMapUv;
#endif
#ifdef USE_ROUGHNESSMAP
	uniform mat3 roughnessMapTransform;
	varying vec2 vRoughnessMapUv;
#endif
#ifdef USE_DIFFUSE_ROUGHNESSMAP
	uniform mat3 diffuseRoughnessMapTransform;
	varying vec2 vDiffuseRoughnessMapUv;
#endif
#ifdef USE_ANISOTROPYMAP
	uniform mat3 anisotropyMapTransform;
	varying vec2 vAnisotropyMapUv;
#endif
#ifdef USE_CLEARCOATMAP
	uniform mat3 clearcoatMapTransform;
	varying vec2 vClearcoatMapUv;
#endif
#ifdef USE_CLEARCOAT_NORMALMAP
	uniform mat3 clearcoatNormalMapTransform;
	varying vec2 vClearcoatNormalMapUv;
#endif
#ifdef USE_CLEARCOAT_ROUGHNESSMAP
	uniform mat3 clearcoatRoughnessMapTransform;
	varying vec2 vClearcoatRoughnessMapUv;
#endif
#ifdef USE_SHEEN_COLORMAP
	uniform mat3 sheenColorMapTransform;
	varying vec2 vSheenColorMapUv;
#endif
#ifdef USE_SHEEN_ROUGHNESSMAP
	uniform mat3 sheenRoughnessMapTransform;
	varying vec2 vSheenRoughnessMapUv;
#endif
#ifdef USE_IRIDESCENCEMAP
	uniform mat3 iridescenceMapTransform;
	varying vec2 vIridescenceMapUv;
#endif
#ifdef USE_IRIDESCENCE_THICKNESSMAP
	uniform mat3 iridescenceThicknessMapTransform;
	varying vec2 vIridescenceThicknessMapUv;
#endif
#ifdef USE_SPECULARMAP
	uniform mat3 specularMapTransform;
	varying vec2 vSpecularMapUv;
#endif
#ifdef USE_SPECULAR_COLORMAP
	uniform mat3 specularColorMapTransform;
	varying vec2 vSpecularColorMapUv;
#endif
#ifdef USE_SPECULAR_INTENSITYMAP
	uniform mat3 specularIntensityMapTransform;
	varying vec2 vSpecularIntensityMapUv;
#endif
#ifdef USE_TRANSMISSIONMAP
	uniform mat3 transmissionMapTransform;
	varying vec2 vTransmissionMapUv;
#endif
#ifdef USE_THICKNESSMAP
	uniform mat3 thicknessMapTransform;
	varying vec2 vThicknessMapUv;
#endif`,uD=`#if defined( USE_UV ) || defined( USE_ANISOTROPY )
	vUv = vec3( uv, 1 ).xy;
#endif
#ifdef USE_MAP
	vMapUv = ( mapTransform * vec3( MAP_UV, 1 ) ).xy;
#endif
#ifdef USE_ALPHAMAP
	vAlphaMapUv = ( alphaMapTransform * vec3( ALPHAMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_LIGHTMAP
	vLightMapUv = ( lightMapTransform * vec3( LIGHTMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_AOMAP
	vAoMapUv = ( aoMapTransform * vec3( AOMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_BUMPMAP
	vBumpMapUv = ( bumpMapTransform * vec3( BUMPMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_NORMALMAP
	vNormalMapUv = ( normalMapTransform * vec3( NORMALMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_DISPLACEMENTMAP
	vDisplacementMapUv = ( displacementMapTransform * vec3( DISPLACEMENTMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_EMISSIVEMAP
	vEmissiveMapUv = ( emissiveMapTransform * vec3( EMISSIVEMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_METALNESSMAP
	vMetalnessMapUv = ( metalnessMapTransform * vec3( METALNESSMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_ROUGHNESSMAP
	vRoughnessMapUv = ( roughnessMapTransform * vec3( ROUGHNESSMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_DIFFUSE_ROUGHNESSMAP
	vDiffuseRoughnessMapUv = ( diffuseRoughnessMapTransform * vec3( DIFFUSE_ROUGHNESSMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_ANISOTROPYMAP
	vAnisotropyMapUv = ( anisotropyMapTransform * vec3( ANISOTROPYMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_CLEARCOATMAP
	vClearcoatMapUv = ( clearcoatMapTransform * vec3( CLEARCOATMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_CLEARCOAT_NORMALMAP
	vClearcoatNormalMapUv = ( clearcoatNormalMapTransform * vec3( CLEARCOAT_NORMALMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_CLEARCOAT_ROUGHNESSMAP
	vClearcoatRoughnessMapUv = ( clearcoatRoughnessMapTransform * vec3( CLEARCOAT_ROUGHNESSMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_IRIDESCENCEMAP
	vIridescenceMapUv = ( iridescenceMapTransform * vec3( IRIDESCENCEMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_IRIDESCENCE_THICKNESSMAP
	vIridescenceThicknessMapUv = ( iridescenceThicknessMapTransform * vec3( IRIDESCENCE_THICKNESSMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_SHEEN_COLORMAP
	vSheenColorMapUv = ( sheenColorMapTransform * vec3( SHEEN_COLORMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_SHEEN_ROUGHNESSMAP
	vSheenRoughnessMapUv = ( sheenRoughnessMapTransform * vec3( SHEEN_ROUGHNESSMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_SPECULARMAP
	vSpecularMapUv = ( specularMapTransform * vec3( SPECULARMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_SPECULAR_COLORMAP
	vSpecularColorMapUv = ( specularColorMapTransform * vec3( SPECULAR_COLORMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_SPECULAR_INTENSITYMAP
	vSpecularIntensityMapUv = ( specularIntensityMapTransform * vec3( SPECULAR_INTENSITYMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_TRANSMISSIONMAP
	vTransmissionMapUv = ( transmissionMapTransform * vec3( TRANSMISSIONMAP_UV, 1 ) ).xy;
#endif
#ifdef USE_THICKNESSMAP
	vThicknessMapUv = ( thicknessMapTransform * vec3( THICKNESSMAP_UV, 1 ) ).xy;
#endif`,cD=`#if defined( USE_ENVMAP ) || defined( DISTANCE ) || defined ( USE_SHADOWMAP ) || defined ( USE_TRANSMISSION ) || NUM_SPOT_LIGHT_COORDS > 0
	vec4 worldPosition = vec4( transformed, 1.0 );
	#ifdef USE_BATCHING
		worldPosition = batchingMatrix * worldPosition;
	#endif
	#ifdef USE_INSTANCING
		worldPosition = instanceMatrix * worldPosition;
	#endif
	worldPosition = modelMatrix * worldPosition;
#endif`,nD=`varying vec2 vUv;
uniform mat3 uvTransform;
void main() {
	vUv = ( uvTransform * vec3( uv, 1 ) ).xy;
	gl_Position = vec4( position.xy, 1.0, 1.0 );
}`,sD=`uniform sampler2D t2D;
uniform float backgroundIntensity;
varying vec2 vUv;
void main() {
	vec4 texColor = texture2D( t2D, vUv );
	#ifdef DECODE_VIDEO_TEXTURE
		texColor = vec4( mix( pow( texColor.rgb * 0.9478672986 + vec3( 0.0521327014 ), vec3( 2.4 ) ), texColor.rgb * 0.0773993808, vec3( lessThanEqual( texColor.rgb, vec3( 0.04045 ) ) ) ), texColor.w );
	#endif
	texColor.rgb *= backgroundIntensity;
	gl_FragColor = texColor;
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
}`,iD=`varying vec3 vWorldDirection;
#include <common>
void main() {
	vWorldDirection = transformDirection( position, modelMatrix );
	#include <begin_vertex>
	#include <project_vertex>
	gl_Position.z = gl_Position.w;
}`,oD=`uniform float backgroundBlurriness;
uniform float backgroundIntensity;
uniform mat3 backgroundRotation;
varying vec3 vWorldDirection;
#include <envmap_common_pars_fragment>
#ifndef ENVMAP_TYPE_PMREM
vec3 cubeDirection( int axis, float side, vec2 uv ) {
	vec3 d = vec3( 2.0 * uv - 1.0, side );
	return axis == 0 ? d.zxy : axis == 1 ? d.yzx : d;
}
vec4 sampleBlurred( vec3 direction ) {
	vec3 a = abs( direction );
	int axis = a.x > a.z && a.x > a.y ? 0 : a.z > a.y ? 2 : 1;
	vec3 d = direction / max( max( a.x, a.y ), a.z );
	float side = d[ axis ];
	vec2 uv = 0.5 * ( axis == 0 ? d.yz : axis == 1 ? d.zx : d.xy ) + 0.5;
	float size = float( textureSize( envMap, 0 ).x );
	vec2 p = uv * size - 0.5;
	vec2 i = floor( p );
	vec2 f = p - i;
	vec2 s1 = ( 1.0 + f * ( 3.0 + f * ( 3.0 - 2.0 * f ) ) ) / 6.0;
	vec2 s0 = 1.0 - s1;
	vec2 q = 1.0 - f;
	vec2 t0 = ( i + 0.5 - q * q * q / ( 6.0 * s0 ) ) / size;
	vec2 t1 = ( i + 1.5 + f * f * f / ( 6.0 * s1 ) ) / size;
	return mix(
		mix( textureCube( envMap, cubeDirection( axis, side, t0 ) ), textureCube( envMap, cubeDirection( axis, side, vec2( t1.x, t0.y ) ) ), s1.x ),
		mix( textureCube( envMap, cubeDirection( axis, side, vec2( t0.x, t1.y ) ) ), textureCube( envMap, cubeDirection( axis, side, t1 ) ), s1.x ),
		s1.y
	);
}
#endif
void main() {
	#ifdef ENVMAP_TYPE_PMREM
		vec4 texColor = textureLod( envMap, backgroundRotation * vWorldDirection, roughnessToMip( backgroundBlurriness ) );
	#else
		vec3 direction = backgroundRotation * vWorldDirection;
		vec4 texColor;
		if ( backgroundBlurriness > 0.0 ) {
			texColor = sampleBlurred( direction );
		} else {
			texColor = textureCube( envMap, direction );
		}
	#endif
	texColor.rgb *= backgroundIntensity;
	gl_FragColor = texColor;
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
}`,aD=`varying vec3 vWorldDirection;
#include <common>
void main() {
	vWorldDirection = transformDirection( position, modelMatrix );
	#include <begin_vertex>
	#include <project_vertex>
	gl_Position.z = gl_Position.w;
}`,rD=`uniform samplerCube tCube;
uniform float tFlip;
uniform float opacity;
varying vec3 vWorldDirection;
void main() {
	vec4 texColor = textureCube( tCube, vec3( tFlip * vWorldDirection.x, vWorldDirection.yz ) );
	gl_FragColor = texColor;
	gl_FragColor.a *= opacity;
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
}`,tD=`#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <displacementmap_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
varying vec2 vHighPrecisionZW;
void main() {
	#include <uv_vertex>
	#include <batching_vertex>
	#include <skinbase_vertex>
	#include <morphinstance_vertex>
	#ifdef USE_DISPLACEMENTMAP
		#include <beginnormal_vertex>
		#include <morphnormal_vertex>
		#include <skinnormal_vertex>
	#endif
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <displacementmap_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	vHighPrecisionZW = gl_Position.zw;
}`,eD=`#if DEPTH_PACKING == 3200
	uniform float opacity;
#endif
#include <common>
#include <packing>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
varying vec2 vHighPrecisionZW;
void main() {
	vec4 diffuseColor = vec4( 1.0 );
	#include <clipping_planes_fragment>
	#if DEPTH_PACKING == 3200
		diffuseColor.a = opacity;
	#endif
	#include <map_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	#include <logdepthbuf_fragment>
	#ifdef USE_REVERSED_DEPTH_BUFFER
		float fragCoordZ = vHighPrecisionZW[ 0 ] / vHighPrecisionZW[ 1 ];
	#else
		float fragCoordZ = 0.5 * vHighPrecisionZW[ 0 ] / vHighPrecisionZW[ 1 ] + 0.5;
	#endif
	#if DEPTH_PACKING == 3200
		gl_FragColor = vec4( vec3( 1.0 - fragCoordZ ), opacity );
	#elif DEPTH_PACKING == 3201
		gl_FragColor = packDepthToRGBA( fragCoordZ );
	#elif DEPTH_PACKING == 3202
		gl_FragColor = vec4( packDepthToRGB( fragCoordZ ), 1.0 );
	#elif DEPTH_PACKING == 3203
		gl_FragColor = vec4( packDepthToRG( fragCoordZ ), 0.0, 1.0 );
	#endif
}`,JO=`#define DISTANCE
varying vec3 vWorldPosition;
#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <displacementmap_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	#include <batching_vertex>
	#include <skinbase_vertex>
	#include <morphinstance_vertex>
	#ifdef USE_DISPLACEMENTMAP
		#include <beginnormal_vertex>
		#include <morphnormal_vertex>
		#include <skinnormal_vertex>
	#endif
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <displacementmap_vertex>
	#include <project_vertex>
	#include <worldpos_vertex>
	#include <clipping_planes_vertex>
	vWorldPosition = worldPosition.xyz;
}`,QO=`#define DISTANCE
uniform vec3 referencePosition;
uniform float nearDistance;
uniform float farDistance;
varying vec3 vWorldPosition;
#include <common>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( 1.0 );
	#include <clipping_planes_fragment>
	#include <map_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	float dist = length( vWorldPosition - referencePosition );
	dist = ( dist - nearDistance ) / ( farDistance - nearDistance );
	dist = saturate( dist );
	gl_FragColor = vec4( dist, 0.0, 0.0, 1.0 );
}`,ZO=`varying vec3 vWorldDirection;
#include <common>
void main() {
	vWorldDirection = transformDirection( position, modelMatrix );
	#include <begin_vertex>
	#include <project_vertex>
}`,$O=`uniform sampler2D tEquirect;
varying vec3 vWorldDirection;
#include <common>
void main() {
	vec3 direction = normalize( vWorldDirection );
	vec2 sampleUV = equirectUv( direction );
	gl_FragColor = texture2D( tEquirect, sampleUV );
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
}`,WO=`uniform float scale;
attribute float lineDistance;
varying float vLineDistance;
#include <common>
#include <uv_pars_vertex>
#include <color_pars_vertex>
#include <fog_pars_vertex>
#include <morphtarget_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	vLineDistance = scale * lineDistance;
	#include <uv_vertex>
	#include <color_vertex>
	#include <morphinstance_vertex>
	#include <morphcolor_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	#include <fog_vertex>
}`,KO=`uniform vec3 diffuse;
uniform float opacity;
uniform float dashSize;
uniform float totalSize;
varying float vLineDistance;
#include <common>
#include <color_pars_fragment>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <fog_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	if ( mod( vLineDistance, totalSize ) > dashSize ) {
		discard;
	}
	vec3 outgoingLight = vec3( 0.0 );
	#include <logdepthbuf_fragment>
	#include <map_fragment>
	#include <color_fragment>
	outgoingLight = diffuseColor.rgb;
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
}`,HO=`#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <envmap_pars_vertex>
#include <color_pars_vertex>
#include <fog_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	#include <color_vertex>
	#include <morphinstance_vertex>
	#include <morphcolor_vertex>
	#include <batching_vertex>
	#if defined ( USE_ENVMAP ) || defined ( USE_SKINNING )
		#include <beginnormal_vertex>
		#include <morphnormal_vertex>
		#include <skinbase_vertex>
		#include <skinnormal_vertex>
		#include <defaultnormal_vertex>
	#endif
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	#include <worldpos_vertex>
	#include <envmap_vertex>
	#include <fog_vertex>
}`,XO=`uniform vec3 diffuse;
uniform float opacity;
#ifndef FLAT_SHADED
	varying vec3 vNormal;
#endif
#include <common>
#include <dithering_pars_fragment>
#include <color_pars_fragment>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <aomap_pars_fragment>
#include <lightmap_pars_fragment>
#include <envmap_common_pars_fragment>
#include <envmap_pars_fragment>
#include <fog_pars_fragment>
#include <specularmap_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	#include <logdepthbuf_fragment>
	#include <map_fragment>
	#include <color_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	#include <specularmap_fragment>
	ReflectedLight reflectedLight = ReflectedLight( vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ) );
	#ifdef USE_LIGHTMAP
		vec4 lightMapTexel = texture2D( lightMap, vLightMapUv );
		reflectedLight.indirectDiffuse += lightMapTexel.rgb * lightMapIntensity * RECIPROCAL_PI;
	#else
		reflectedLight.indirectDiffuse += vec3( 1.0 );
	#endif
	#include <aomap_fragment>
	reflectedLight.indirectDiffuse *= diffuseColor.rgb;
	vec3 outgoingLight = reflectedLight.indirectDiffuse;
	#include <envmap_fragment>
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
	#include <dithering_fragment>
}`,YO=`#define LAMBERT
varying vec3 vViewPosition;
#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <displacementmap_pars_vertex>
#include <envmap_pars_vertex>
#include <color_pars_vertex>
#include <fog_pars_vertex>
#include <normal_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <shadowmap_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	#include <color_vertex>
	#include <morphinstance_vertex>
	#include <morphcolor_vertex>
	#include <batching_vertex>
	#include <beginnormal_vertex>
	#include <morphnormal_vertex>
	#include <skinbase_vertex>
	#include <skinnormal_vertex>
	#include <defaultnormal_vertex>
	#include <normal_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <displacementmap_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	vViewPosition = - mvPosition.xyz;
	#include <worldpos_vertex>
	#include <envmap_vertex>
	#include <shadowmap_vertex>
	#include <fog_vertex>
}`,UO=`#define LAMBERT
uniform vec3 diffuse;
uniform vec3 emissive;
uniform float opacity;
#include <common>
#include <dithering_pars_fragment>
#include <color_pars_fragment>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <aomap_pars_fragment>
#include <lightmap_pars_fragment>
#include <emissivemap_pars_fragment>
#include <envmap_common_pars_fragment>
#include <envmap_pars_fragment>
#include <envmap_physical_pars_fragment>
#include <fog_pars_fragment>
#include <bsdfs>
#include <lights_pars_begin>
#include <normal_pars_fragment>
#include <lights_lambert_pars_fragment>
#include <shadowmap_pars_fragment>
#include <bumpmap_pars_fragment>
#include <normalmap_pars_fragment>
#include <specularmap_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	ReflectedLight reflectedLight = ReflectedLight( vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ) );
	vec3 totalEmissiveRadiance = emissive;
	#include <logdepthbuf_fragment>
	#include <map_fragment>
	#include <color_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	#include <specularmap_fragment>
	#include <normal_fragment_begin>
	#include <normal_fragment_maps>
	#include <emissivemap_fragment>
	#include <lights_lambert_fragment>
	#include <lights_fragment_begin>
	#include <lights_fragment_maps>
	#include <lights_fragment_end>
	#include <aomap_fragment>
	vec3 outgoingLight = reflectedLight.directDiffuse + reflectedLight.indirectDiffuse + totalEmissiveRadiance;
	#include <envmap_fragment>
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
	#include <dithering_fragment>
}`,GO=`#define MATCAP
varying vec3 vViewPosition;
#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <color_pars_vertex>
#include <displacementmap_pars_vertex>
#include <fog_pars_vertex>
#include <normal_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	#include <color_vertex>
	#include <morphinstance_vertex>
	#include <morphcolor_vertex>
	#include <batching_vertex>
	#include <beginnormal_vertex>
	#include <morphnormal_vertex>
	#include <skinbase_vertex>
	#include <skinnormal_vertex>
	#include <defaultnormal_vertex>
	#include <normal_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <displacementmap_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	#include <fog_vertex>
	vViewPosition = - mvPosition.xyz;
}`,NO=`#define MATCAP
uniform vec3 diffuse;
uniform float opacity;
uniform sampler2D matcap;
varying vec3 vViewPosition;
#include <common>
#include <dithering_pars_fragment>
#include <color_pars_fragment>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <fog_pars_fragment>
#include <normal_pars_fragment>
#include <bumpmap_pars_fragment>
#include <normalmap_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	#include <logdepthbuf_fragment>
	#include <map_fragment>
	#include <color_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	#include <normal_fragment_begin>
	#include <normal_fragment_maps>
	vec3 viewDir = normalize( vViewPosition );
	vec3 x = normalize( vec3( viewDir.z, 0.0, - viewDir.x ) );
	vec3 y = cross( viewDir, x );
	vec2 uv = vec2( dot( x, normal ), dot( y, normal ) ) * 0.495 + 0.5;
	#ifdef USE_MATCAP
		vec4 matcapColor = texture2D( matcap, uv );
	#else
		vec4 matcapColor = vec4( vec3( mix( 0.2, 0.8, uv.y ) ), 1.0 );
	#endif
	vec3 outgoingLight = diffuseColor.rgb * matcapColor.rgb;
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
	#include <dithering_fragment>
}`,EO=`#define NORMAL
#if defined( FLAT_SHADED ) || defined( USE_BUMPMAP ) || defined( USE_NORMALMAP_TANGENTSPACE )
	varying vec3 vViewPosition;
#endif
#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <displacementmap_pars_vertex>
#include <normal_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	#include <batching_vertex>
	#include <beginnormal_vertex>
	#include <morphinstance_vertex>
	#include <morphnormal_vertex>
	#include <skinbase_vertex>
	#include <skinnormal_vertex>
	#include <defaultnormal_vertex>
	#include <normal_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <displacementmap_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
#if defined( FLAT_SHADED ) || defined( USE_BUMPMAP ) || defined( USE_NORMALMAP_TANGENTSPACE )
	vViewPosition = - mvPosition.xyz;
#endif
}`,FO=`#define NORMAL
uniform float opacity;
#if defined( FLAT_SHADED ) || defined( USE_BUMPMAP ) || defined( USE_NORMALMAP_TANGENTSPACE )
	varying vec3 vViewPosition;
#endif
#include <uv_pars_fragment>
#include <normal_pars_fragment>
#include <bumpmap_pars_fragment>
#include <normalmap_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( 0.0, 0.0, 0.0, opacity );
	#include <clipping_planes_fragment>
	#include <logdepthbuf_fragment>
	#include <normal_fragment_begin>
	#include <normal_fragment_maps>
	gl_FragColor = vec4( normalize( normal ) * 0.5 + 0.5, diffuseColor.a );
	#ifdef OPAQUE
		gl_FragColor.a = 1.0;
	#endif
}`,qO=`#define PHONG
varying vec3 vViewPosition;
#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <displacementmap_pars_vertex>
#include <envmap_pars_vertex>
#include <color_pars_vertex>
#include <fog_pars_vertex>
#include <normal_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <shadowmap_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	#include <color_vertex>
	#include <morphcolor_vertex>
	#include <batching_vertex>
	#include <beginnormal_vertex>
	#include <morphinstance_vertex>
	#include <morphnormal_vertex>
	#include <skinbase_vertex>
	#include <skinnormal_vertex>
	#include <defaultnormal_vertex>
	#include <normal_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <displacementmap_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	vViewPosition = - mvPosition.xyz;
	#include <worldpos_vertex>
	#include <envmap_vertex>
	#include <shadowmap_vertex>
	#include <fog_vertex>
}`,DO=`#define PHONG
uniform vec3 diffuse;
uniform vec3 emissive;
uniform vec3 specular;
uniform float shininess;
uniform float opacity;
#include <common>
#include <dithering_pars_fragment>
#include <color_pars_fragment>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <aomap_pars_fragment>
#include <lightmap_pars_fragment>
#include <emissivemap_pars_fragment>
#include <envmap_common_pars_fragment>
#include <envmap_pars_fragment>
#include <envmap_physical_pars_fragment>
#include <fog_pars_fragment>
#include <bsdfs>
#include <lights_pars_begin>
#include <normal_pars_fragment>
#include <lights_phong_pars_fragment>
#include <shadowmap_pars_fragment>
#include <bumpmap_pars_fragment>
#include <normalmap_pars_fragment>
#include <specularmap_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	ReflectedLight reflectedLight = ReflectedLight( vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ) );
	vec3 totalEmissiveRadiance = emissive;
	#include <logdepthbuf_fragment>
	#include <map_fragment>
	#include <color_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	#include <specularmap_fragment>
	#include <normal_fragment_begin>
	#include <normal_fragment_maps>
	#include <emissivemap_fragment>
	#include <lights_phong_fragment>
	#include <lights_fragment_begin>
	#include <lights_fragment_maps>
	#include <lights_fragment_end>
	#include <aomap_fragment>
	vec3 outgoingLight = reflectedLight.directDiffuse + reflectedLight.indirectDiffuse + reflectedLight.directSpecular + reflectedLight.indirectSpecular + totalEmissiveRadiance;
	#include <envmap_fragment>
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
	#include <dithering_fragment>
}`,OO=`#define STANDARD
varying vec3 vViewPosition;
#ifdef USE_TRANSMISSION
	varying vec3 vWorldPosition;
#endif
#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <displacementmap_pars_vertex>
#include <color_pars_vertex>
#include <fog_pars_vertex>
#include <normal_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <shadowmap_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	#include <color_vertex>
	#include <morphinstance_vertex>
	#include <morphcolor_vertex>
	#include <batching_vertex>
	#include <beginnormal_vertex>
	#include <morphnormal_vertex>
	#include <skinbase_vertex>
	#include <skinnormal_vertex>
	#include <defaultnormal_vertex>
	#include <normal_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <displacementmap_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	vViewPosition = - mvPosition.xyz;
	#include <worldpos_vertex>
	#include <shadowmap_vertex>
	#include <fog_vertex>
#ifdef USE_TRANSMISSION
	vWorldPosition = worldPosition.xyz;
#endif
}`,MO=`#define STANDARD
#ifdef PHYSICAL
	#define IOR
	#define USE_SPECULAR
#endif
uniform vec3 diffuse;
uniform vec3 emissive;
uniform float roughness;
uniform float metalness;
uniform float opacity;
#ifdef IOR
	uniform float ior;
#endif
#ifdef USE_SPECULAR
	uniform float specularIntensity;
	uniform vec3 specularColor;
	#ifdef USE_SPECULAR_COLORMAP
		uniform sampler2D specularColorMap;
	#endif
	#ifdef USE_SPECULAR_INTENSITYMAP
		uniform sampler2D specularIntensityMap;
	#endif
#endif
#ifdef USE_CLEARCOAT
	uniform float clearcoat;
	uniform float clearcoatRoughness;
#endif
#ifdef USE_DIFFUSE_ROUGHNESS
	uniform float diffuseRoughness;
	#ifdef USE_DIFFUSE_ROUGHNESSMAP
		uniform sampler2D diffuseRoughnessMap;
	#endif
#endif
#ifdef USE_DISPERSION
	uniform float dispersion;
#endif
#ifdef USE_RETROREFLECTION
	uniform float retroreflectivity;
#endif
#ifdef USE_IRIDESCENCE
	uniform float iridescence;
	uniform float iridescenceIOR;
	uniform float iridescenceThicknessMinimum;
	uniform float iridescenceThicknessMaximum;
#endif
#ifdef USE_SHEEN
	uniform vec3 sheenColor;
	uniform float sheenRoughness;
	#ifdef USE_SHEEN_COLORMAP
		uniform sampler2D sheenColorMap;
	#endif
	#ifdef USE_SHEEN_ROUGHNESSMAP
		uniform sampler2D sheenRoughnessMap;
	#endif
#endif
#ifdef USE_ANISOTROPY
	uniform vec2 anisotropyVector;
	#ifdef USE_ANISOTROPYMAP
		uniform sampler2D anisotropyMap;
	#endif
#endif
varying vec3 vViewPosition;
#include <common>
#include <dithering_pars_fragment>
#include <color_pars_fragment>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <aomap_pars_fragment>
#include <lightmap_pars_fragment>
#include <emissivemap_pars_fragment>
#include <iridescence_fragment>
#include <envmap_common_pars_fragment>
#include <envmap_physical_pars_fragment>
#include <fog_pars_fragment>
#include <lights_pars_begin>
#include <normal_pars_fragment>
#include <lights_physical_pars_fragment>
#include <transmission_pars_fragment>
#include <shadowmap_pars_fragment>
#include <bumpmap_pars_fragment>
#include <normalmap_pars_fragment>
#include <clearcoat_pars_fragment>
#include <iridescence_pars_fragment>
#include <roughnessmap_pars_fragment>
#include <metalnessmap_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	ReflectedLight reflectedLight = ReflectedLight( vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ) );
	vec3 totalEmissiveRadiance = emissive;
	#include <logdepthbuf_fragment>
	#include <map_fragment>
	#include <color_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	#include <roughnessmap_fragment>
	#include <metalnessmap_fragment>
	#include <normal_fragment_begin>
	#include <normal_fragment_maps>
	#include <clearcoat_normal_fragment_begin>
	#include <clearcoat_normal_fragment_maps>
	#include <emissivemap_fragment>
	#include <lights_physical_fragment>
	#include <lights_fragment_begin>
	#include <lights_fragment_maps>
	#include <lights_fragment_end>
	#include <aomap_fragment>
	vec3 totalDiffuse = reflectedLight.directDiffuse + reflectedLight.indirectDiffuse;
	vec3 totalSpecular = reflectedLight.directSpecular + reflectedLight.indirectSpecular;
	#include <transmission_fragment>
	vec3 outgoingLight = totalDiffuse + totalSpecular + totalEmissiveRadiance;
	#ifdef USE_SHEEN
 
		outgoingLight = outgoingLight + sheenSpecularDirect + sheenSpecularIndirect;
 
 	#endif
	#ifdef USE_CLEARCOAT
		float dotNVcc = saturate( dot( geometryClearcoatNormal, geometryViewDir ) );
		vec3 Fcc = F_Schlick( material.clearcoatF0, material.clearcoatF90, dotNVcc );
		outgoingLight = outgoingLight * ( 1.0 - material.clearcoat * Fcc ) + ( clearcoatSpecularDirect + clearcoatSpecularIndirect ) * material.clearcoat;
	#endif
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
	#include <dithering_fragment>
}`,RO=`#define TOON
varying vec3 vViewPosition;
#include <common>
#include <batching_pars_vertex>
#include <uv_pars_vertex>
#include <displacementmap_pars_vertex>
#include <color_pars_vertex>
#include <fog_pars_vertex>
#include <normal_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <shadowmap_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	#include <color_vertex>
	#include <morphinstance_vertex>
	#include <morphcolor_vertex>
	#include <batching_vertex>
	#include <beginnormal_vertex>
	#include <morphnormal_vertex>
	#include <skinbase_vertex>
	#include <skinnormal_vertex>
	#include <defaultnormal_vertex>
	#include <normal_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <displacementmap_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	vViewPosition = - mvPosition.xyz;
	#include <worldpos_vertex>
	#include <shadowmap_vertex>
	#include <fog_vertex>
}`,VO=`#define TOON
uniform vec3 diffuse;
uniform vec3 emissive;
uniform float opacity;
#include <common>
#include <dithering_pars_fragment>
#include <color_pars_fragment>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <aomap_pars_fragment>
#include <lightmap_pars_fragment>
#include <emissivemap_pars_fragment>
#include <gradientmap_pars_fragment>
#include <fog_pars_fragment>
#include <bsdfs>
#include <lights_pars_begin>
#include <normal_pars_fragment>
#include <lights_toon_pars_fragment>
#include <shadowmap_pars_fragment>
#include <bumpmap_pars_fragment>
#include <normalmap_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	ReflectedLight reflectedLight = ReflectedLight( vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ), vec3( 0.0 ) );
	vec3 totalEmissiveRadiance = emissive;
	#include <logdepthbuf_fragment>
	#include <map_fragment>
	#include <color_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	#include <normal_fragment_begin>
	#include <normal_fragment_maps>
	#include <emissivemap_fragment>
	#include <lights_toon_fragment>
	#include <lights_fragment_begin>
	#include <lights_fragment_maps>
	#include <lights_fragment_end>
	#include <aomap_fragment>
	vec3 outgoingLight = reflectedLight.directDiffuse + reflectedLight.indirectDiffuse + totalEmissiveRadiance;
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
	#include <dithering_fragment>
}`,LO=`uniform float size;
uniform float scale;
#include <common>
#include <color_pars_vertex>
#include <fog_pars_vertex>
#include <morphtarget_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
#ifdef USE_POINTS_UV
	varying vec2 vUv;
	uniform mat3 uvTransform;
#endif
void main() {
	#ifdef USE_POINTS_UV
		vUv = ( uvTransform * vec3( uv, 1 ) ).xy;
	#endif
	#include <color_vertex>
	#include <morphinstance_vertex>
	#include <morphcolor_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <project_vertex>
	gl_PointSize = size;
	#ifdef USE_SIZEATTENUATION
		bool isPerspective = isPerspectiveMatrix( projectionMatrix );
		if ( isPerspective ) gl_PointSize *= ( scale / - mvPosition.z );
	#endif
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	#include <worldpos_vertex>
	#include <fog_vertex>
}`,BO=`uniform vec3 diffuse;
uniform float opacity;
#include <common>
#include <color_pars_fragment>
#include <map_particle_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <fog_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	vec3 outgoingLight = vec3( 0.0 );
	#include <logdepthbuf_fragment>
	#include <map_particle_fragment>
	#include <color_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	outgoingLight = diffuseColor.rgb;
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
}`,IO=`#include <common>
#include <batching_pars_vertex>
#include <fog_pars_vertex>
#include <morphtarget_pars_vertex>
#include <skinning_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <shadowmap_pars_vertex>
void main() {
	#include <batching_vertex>
	#include <beginnormal_vertex>
	#include <morphinstance_vertex>
	#include <morphnormal_vertex>
	#include <skinbase_vertex>
	#include <skinnormal_vertex>
	#include <defaultnormal_vertex>
	#include <begin_vertex>
	#include <morphtarget_vertex>
	#include <skinning_vertex>
	#include <project_vertex>
	#include <logdepthbuf_vertex>
	#include <worldpos_vertex>
	#include <shadowmap_vertex>
	#include <fog_vertex>
}`,zO=`uniform vec3 color;
uniform float opacity;
#include <common>
#include <fog_pars_fragment>
#include <bsdfs>
#include <lights_pars_begin>
#include <logdepthbuf_pars_fragment>
#include <shadowmap_pars_fragment>
#include <shadowmask_pars_fragment>
void main() {
	#include <logdepthbuf_fragment>
	gl_FragColor = vec4( color, opacity * ( 1.0 - getShadowMask() ) );
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
	#include <premultiplied_alpha_fragment>
}`,_O=`uniform float rotation;
uniform vec2 center;
#include <common>
#include <uv_pars_vertex>
#include <fog_pars_vertex>
#include <logdepthbuf_pars_vertex>
#include <clipping_planes_pars_vertex>
void main() {
	#include <uv_vertex>
	vec4 mvPosition = modelViewMatrix[ 3 ];
	vec2 scale = vec2( length( modelMatrix[ 0 ].xyz ), length( modelMatrix[ 1 ].xyz ) );
	#ifndef USE_SIZEATTENUATION
		bool isPerspective = isPerspectiveMatrix( projectionMatrix );
		if ( isPerspective ) scale *= - mvPosition.z;
	#endif
	vec2 alignedPosition = ( position.xy - ( center - vec2( 0.5 ) ) ) * scale;
	vec2 rotatedPosition;
	rotatedPosition.x = cos( rotation ) * alignedPosition.x - sin( rotation ) * alignedPosition.y;
	rotatedPosition.y = sin( rotation ) * alignedPosition.x + cos( rotation ) * alignedPosition.y;
	mvPosition.xy += rotatedPosition;
	gl_Position = projectionMatrix * mvPosition;
	#include <logdepthbuf_vertex>
	#include <clipping_planes_vertex>
	#include <fog_vertex>
}`,PO=`uniform vec3 diffuse;
uniform float opacity;
#include <common>
#include <uv_pars_fragment>
#include <map_pars_fragment>
#include <alphamap_pars_fragment>
#include <alphatest_pars_fragment>
#include <alphahash_pars_fragment>
#include <fog_pars_fragment>
#include <logdepthbuf_pars_fragment>
#include <clipping_planes_pars_fragment>
void main() {
	vec4 diffuseColor = vec4( diffuse, opacity );
	#include <clipping_planes_fragment>
	vec3 outgoingLight = vec3( 0.0 );
	#include <logdepthbuf_fragment>
	#include <map_fragment>
	#include <alphamap_fragment>
	#include <alphatest_fragment>
	#include <alphahash_fragment>
	outgoingLight = diffuseColor.rgb;
	#include <opaque_fragment>
	#include <tonemapping_fragment>
	#include <colorspace_fragment>
	#include <fog_fragment>
}`,YJ={alphahash_fragment:sq,alphahash_pars_fragment:iq,alphamap_fragment:oq,alphamap_pars_fragment:aq,alphatest_fragment:rq,alphatest_pars_fragment:tq,aomap_fragment:eq,aomap_pars_fragment:J1,batching_pars_vertex:Q1,batching_vertex:Z1,begin_vertex:$1,beginnormal_vertex:W1,bsdfs:K1,iridescence_fragment:H1,bumpmap_pars_fragment:X1,clipping_planes_fragment:Y1,clipping_planes_pars_fragment:U1,clipping_planes_pars_vertex:G1,clipping_planes_vertex:N1,color_fragment:E1,color_pars_fragment:F1,color_pars_vertex:q1,color_vertex:D1,common:O1,defaultnormal_vertex:M1,displacementmap_pars_vertex:R1,displacementmap_vertex:V1,emissivemap_fragment:L1,emissivemap_pars_fragment:B1,colorspace_fragment:I1,colorspace_pars_fragment:z1,envmap_fragment:_1,envmap_common_pars_fragment:P1,envmap_pars_fragment:A1,envmap_pars_vertex:k1,envmap_physical_pars_fragment:x1,envmap_vertex:C1,fog_vertex:T1,fog_pars_vertex:w1,fog_fragment:S1,fog_pars_fragment:j1,gradientmap_pars_fragment:v1,lightmap_pars_fragment:f1,lights_lambert_fragment:y1,lights_lambert_pars_fragment:b1,lights_pars_begin:h1,lights_toon_fragment:p1,lights_toon_pars_fragment:g1,lights_phong_fragment:m1,lights_phong_pars_fragment:l1,lights_physical_fragment:d1,lights_physical_pars_fragment:u1,lights_fragment_begin:c1,lights_fragment_maps:n1,lights_fragment_end:s1,lightprobes_pars_fragment:i1,logdepthbuf_fragment:o1,logdepthbuf_pars_fragment:a1,logdepthbuf_pars_vertex:r1,logdepthbuf_vertex:t1,map_fragment:e1,map_pars_fragment:JD,map_particle_fragment:QD,map_particle_pars_fragment:ZD,metalnessmap_fragment:$D,metalnessmap_pars_fragment:WD,morphinstance_vertex:KD,morphcolor_vertex:HD,morphnormal_vertex:XD,morphtarget_pars_vertex:YD,morphtarget_vertex:UD,normal_fragment_begin:GD,normal_fragment_maps:ND,normal_pars_fragment:ED,normal_pars_vertex:FD,normal_vertex:qD,normalmap_pars_fragment:DD,clearcoat_normal_fragment_begin:OD,clearcoat_normal_fragment_maps:MD,clearcoat_pars_fragment:RD,iridescence_pars_fragment:VD,opaque_fragment:LD,packing:BD,premultiplied_alpha_fragment:ID,project_vertex:zD,dithering_fragment:_D,dithering_pars_fragment:PD,roughnessmap_fragment:AD,roughnessmap_pars_fragment:kD,shadowmap_pars_fragment:CD,shadowmap_pars_vertex:TD,shadowmap_vertex:wD,shadowmask_pars_fragment:SD,skinbase_vertex:jD,skinning_pars_vertex:vD,skinning_vertex:fD,skinnormal_vertex:yD,specularmap_fragment:bD,specularmap_pars_fragment:hD,tonemapping_fragment:xD,tonemapping_pars_fragment:pD,transmission_fragment:gD,transmission_pars_fragment:mD,uv_pars_fragment:lD,uv_pars_vertex:dD,uv_vertex:uD,worldpos_vertex:cD,background_vert:nD,background_frag:sD,backgroundCube_vert:iD,backgroundCube_frag:oD,cube_vert:aD,cube_frag:rD,depth_vert:tD,depth_frag:eD,distance_vert:JO,distance_frag:QO,equirect_vert:ZO,equirect_frag:$O,linedashed_vert:WO,linedashed_frag:KO,meshbasic_vert:HO,meshbasic_frag:XO,meshlambert_vert:YO,meshlambert_frag:UO,meshmatcap_vert:GO,meshmatcap_frag:NO,meshnormal_vert:EO,meshnormal_frag:FO,meshphong_vert:qO,meshphong_frag:DO,meshphysical_vert:OO,meshphysical_frag:MO,meshtoon_vert:RO,meshtoon_frag:VO,points_vert:LO,points_frag:BO,shadow_vert:IO,shadow_frag:zO,sprite_vert:_O,sprite_frag:PO};class zZ extends CJ{constructor(J=1,Q={}){super(J,J,Q);this.isWebGLCubeRenderTarget=!0;let Z={width:J,height:J,depth:1},$=[Z,Z,Z,Z,Z,Z];this.texture=new d6($),this._setTextureOptions(Q),this.texture.isRenderTargetTexture=!0}fromEquirectangularTexture(J,Q){this.texture.type=Q.type,this.texture.colorSpace=Q.colorSpace,this.texture.generateMipmaps=Q.generateMipmaps,this.texture.minFilter=Q.minFilter,this.texture.magFilter=Q.magFilter;let Z={uniforms:{tEquirect:{value:null}},vertexShader:`

				varying vec3 vWorldDirection;

				vec3 transformDirection( in vec3 dir, in mat4 matrix ) {

					return normalize( ( matrix * vec4( dir, 0.0 ) ).xyz );

				}

				void main() {

					vWorldDirection = transformDirection( position, modelMatrix );

					#include <begin_vertex>
					#include <project_vertex>

				}
			`,fragmentShader:`

				uniform sampler2D tEquirect;

				varying vec3 vWorldDirection;

				#include <common>

				void main() {

					vec3 direction = normalize( vWorldDirection );

					vec2 sampleUV = equirectUv( direction );

					gl_FragColor = texture2D( tEquirect, sampleUV );

				}
			`},$=new D8(5,5,5),W=new rJ({name:"CubemapFromEquirect",uniforms:s6(Z.uniforms),vertexShader:Z.vertexShader,fragmentShader:Z.fragmentShader,side:eJ,blending:b9});W.uniforms.tEquirect.value=Q;let K=new FJ($,W),H=Q.minFilter;if(Q.minFilter===m6)Q.minFilter=dJ;return new c7(1,10,this).update(J,K),Q.minFilter=H,K.geometry.dispose(),K.material.dispose(),this}clear(J,Q=!0,Z=!0,$=!0){let W=J.getRenderTarget();for(let K=0;K<6;K++)J.setRenderTarget(this,K),J.clear(Q,Z,$);J.setRenderTarget(W)}}class bY{constructor(J,Q){this._renderer=J,this._name=Q,this._cubeCamera=new c7(1,10,null),this._boxMesh=new FJ(new D8(5,5,5),null),this._cubemapMaterial=null,this._equirectMaterial=null}fromTexture(J,Q){let Z;if(J.mapping===t8||J.mapping===w8){if(this._cubemapMaterial===null)this._cubemapMaterial=DN(this._name);Z=this._cubemapMaterial,Z.uniforms.flipEnvMap.value=J.isRenderTargetTexture===!1?-1:1}else{if(this._equirectMaterial===null)this._equirectMaterial=qN(this._name);Z=this._equirectMaterial}return Z.uniforms.envMap.value=J,this.render(Q,0,Z),Q}render(J,Q,Z){let $=this._boxMesh,W=this._cubeCamera;$.material=Z,W.renderTarget=J,W.activeMipmapLevel=Q;let K=J.width>>Q;J.viewport.set(0,0,K,K),W.update(this._renderer,$),J.viewport.set(0,0,J.width,J.height)}compileCubemapShader(){if(this._cubemapMaterial===null)this._cubemapMaterial=DN(this._name),this._compileMaterial(this._cubemapMaterial)}compileEquirectangularShader(){if(this._equirectMaterial===null)this._equirectMaterial=qN(this._name),this._compileMaterial(this._equirectMaterial)}dispose(){if(this._cubemapMaterial!==null)this._cubemapMaterial.dispose();if(this._equirectMaterial!==null)this._equirectMaterial.dispose();this._boxMesh.geometry.dispose()}_compileMaterial(J){this._boxMesh.material=J,this._renderer.compile(this._boxMesh,this._cubeCamera.children[0])}}function CK(J,Q,Z){return new zZ(J,{minFilter:m6,generateMipmaps:Q,type:D9,colorSpace:C7,depthBuffer:Z})}function s7(J,Q,Z){return new rJ({name:J,uniforms:Q,vertexShader:YJ.cube_vert,fragmentShader:Z,side:eJ,blending:b9,depthTest:!1,depthWrite:!1})}function qN(J){return s7(J+"EquirectangularToCubemap",{envMap:{value:null}},`

		varying vec3 vWorldDirection;

		uniform sampler2D envMap;

		#include <common>

		void main() {

			// Average four subpixel samples to preserve small, bright features.
			vec3 direction = normalize( vWorldDirection );
			vec3 dx = dFdx( direction ) * 0.25;
			vec3 dy = dFdy( direction ) * 0.25;

			vec3 color = textureLod( envMap, equirectUv( normalize( direction - dx - dy ) ), 0.0 ).rgb;
			color += textureLod( envMap, equirectUv( normalize( direction + dx - dy ) ), 0.0 ).rgb;
			color += textureLod( envMap, equirectUv( normalize( direction - dx + dy ) ), 0.0 ).rgb;
			color += textureLod( envMap, equirectUv( normalize( direction + dx + dy ) ), 0.0 ).rgb;
			gl_FragColor = vec4( color * 0.25, 1.0 );

		}
	`)}function DN(J){return s7(J+"CubemapToCubemap",{envMap:{value:null},flipEnvMap:{value:-1}},`

		varying vec3 vWorldDirection;

		uniform samplerCube envMap;
		uniform float flipEnvMap;

		void main() {

			gl_FragColor = vec4( textureLod( envMap, vec3( flipEnvMap * vWorldDirection.x, vWorldDirection.yz ), 0.0 ).rgb, 1.0 );

		}
	`)}var AO=256,ON=256,kO=512;class bN{constructor(J){this._cubeMapGenerator=new bY(J,"BackgroundBlur"),this._sourceTarget=null,this._blurMaterial=null}fromTexture(J,Q,Z=null){let $=Q*9-1,W=($<0?Math.max($+1,0):Math.pow(2,$))/64,K=Math.min(Math.max(jQ(6/W),16),AO),H=Math.min(2*K,ON),X=2/H,Y=2/K,U=Math.max(Math.sqrt(Math.max(W*W-Y*Y/3-X*X/6,0)),0.25*Y);if(Z!==null&&Z.width!==K)Z.dispose(),Z=null;if(Z===null)Z=CK(K,!1,!1),Z.texture.minFilter=dJ;let E=this._getSourceTarget(J);if(this._blurMaterial===null)this._blurMaterial=CO();let G=this._blurMaterial.uniforms;return G.envMap.value=E.texture,G.falloff.value=-0.5/(U*U),G.level.value=Math.log2(E.width/H),G.sourceSize.value=H,G.radius.value=K>16?Math.ceil(4*U/X):0,this._cubeMapGenerator.render(Z,0,this._blurMaterial),Z}dispose(){if(this._sourceTarget!==null)this._sourceTarget.dispose();if(this._blurMaterial!==null)this._blurMaterial.dispose();this._cubeMapGenerator.dispose()}_getSourceTarget(J){let Q=J.image,$=J.mapping===t8||J.mapping===w8?Q[0].width||Q[0].image.width:Q.width/8,W=Math.min(Math.max(jQ($),ON),kO);if(this._sourceTarget!==null&&this._sourceTarget.width!==W)this._sourceTarget.dispose(),this._sourceTarget=null;if(this._sourceTarget===null)this._sourceTarget=CK(W,!0,!1);return this._cubeMapGenerator.fromTexture(J,this._sourceTarget),this._sourceTarget}}function CO(){return s7("BackgroundBlur",{envMap:{value:null},falloff:{value:0},level:{value:0},sourceSize:{value:0},radius:{value:0}},`

		#include <common>

		uniform samplerCube envMap;
		uniform float falloff;
		uniform float level;
		uniform int sourceSize;
		uniform int radius;

		varying vec3 vWorldDirection;

		// The texels of a cube map get smaller towards the edges of a face.
		// Taps read a coarser level there, so that they do not skip texels.
		vec3 sampleSource( vec3 tap ) {

			vec3 a = abs( tap );

			float m = max( a.x, max( a.y, a.z ) );

			return textureLod( envMap, tap, m < 1.0 ? level - 2.0 * log2( m ) : level ).rgb;

		}

		void main() {

			vec3 direction = normalize( vWorldDirection );
			float spacing = 2.0 / float( sourceSize );
			vec3 color = vec3( 0.0 );
			float weightSum = 0.0;

			if ( radius > 0 ) {

				vec3 up = abs( direction.z ) < 0.999 ? vec3( 0.0, 0.0, 1.0 ) : vec3( 1.0, 0.0, 0.0 );
				vec3 tangent = normalize( cross( up, direction ) );
				vec3 bitangent = cross( direction, tangent );

				// Weight tangent-plane taps by angular Gaussian and solid angle.
				// Uniform bounds prevent loop unrolling.
				int radius2 = radius * radius;

				for ( int i = - radius; i <= radius; i ++ ) {

					int jMax = int( sqrt( float( radius2 - i * i ) + 0.5 ) );
					float ox = float( i ) * spacing;
					vec3 row = direction + ox * tangent;

					for ( int j = 0; j <= jMax; j ++ ) {

						float oy = float( j ) * spacing;
						float r2 = ox * ox + oy * oy;
						float theta = atan( sqrt( r2 ) );
						float invR = inversesqrt( 1.0 + r2 );
						float weight = exp( falloff * theta * theta ) * invR * invR * invR;
						vec3 dy = oy * bitangent;

						color += weight * sampleSource( row + dy );
						weightSum += weight;

						// Mirrored taps share Gaussian and solid angle weights.
						if ( j > 0 ) {

							color += weight * sampleSource( row - dy );
							weightSum += weight;

						}

					}

				}

			} else {

				// Wide blurs pair every texel of the source with its antipode.
				for ( int axis = 0; axis < 3; axis ++ ) {

					for ( int y = 0; y < sourceSize; y ++ ) {

						for ( int x = 0; x < sourceSize; x ++ ) {

							vec2 st = ( vec2( float( x ), float( y ) ) + 0.5 ) * spacing - 1.0;

							vec3 d = axis == 0 ? vec3( 1.0, st ) : axis == 1 ? vec3( st.x, 1.0, st.y ) : vec3( st, 1.0 );
							float r2 = dot( d, d );
							float solidAngle = inversesqrt( r2 * r2 * r2 );
							float theta = acos( clamp( dot( direction, d * inversesqrt( r2 ) ), - 1.0, 1.0 ) );
							float weight = exp( falloff * theta * theta ) * solidAngle;

							color += weight * textureLod( envMap, d, level ).rgb;
							weightSum += weight;

							theta = PI - theta;
							weight = exp( falloff * theta * theta ) * solidAngle;

							color += weight * textureLod( envMap, - d, level ).rgb;
							weightSum += weight;

						}

					}

				}

			}

			gl_FragColor = vec4( color / weightSum, 1.0 );

		}
	`)}var C0={common:{diffuse:{value:new S0(16777215)},opacity:{value:1},map:{value:null},mapTransform:{value:new JJ},alphaMap:{value:null},alphaMapTransform:{value:new JJ},alphaTest:{value:0}},specularmap:{specularMap:{value:null},specularMapTransform:{value:new JJ}},envmap:{envMap:{value:null},envMapRotation:{value:new JJ},reflectivity:{value:1},ior:{value:1.5},refractionRatio:{value:0.98},dfgLUT:{value:null}},aomap:{aoMap:{value:null},aoMapIntensity:{value:1},aoMapTransform:{value:new JJ}},lightmap:{lightMap:{value:null},lightMapIntensity:{value:1},lightMapTransform:{value:new JJ}},bumpmap:{bumpMap:{value:null},bumpMapTransform:{value:new JJ},bumpScale:{value:1}},normalmap:{normalMap:{value:null},normalMapTransform:{value:new JJ},normalScale:{value:new J0(1,1)}},displacementmap:{displacementMap:{value:null},displacementMapTransform:{value:new JJ},displacementScale:{value:1},displacementBias:{value:0}},emissivemap:{emissiveMap:{value:null},emissiveMapTransform:{value:new JJ}},metalnessmap:{metalnessMap:{value:null},metalnessMapTransform:{value:new JJ}},roughnessmap:{roughnessMap:{value:null},roughnessMapTransform:{value:new JJ}},gradientmap:{gradientMap:{value:null}},fog:{fogDensity:{value:0.00025},fogNear:{value:1},fogFar:{value:2000},fogColor:{value:new S0(16777215)}},lights:{ambientLightColor:{value:[]},sunLights:{value:[],properties:{direction:{},color:{}}},sunLightShadows:{value:[],properties:{shadowIntensity:1,shadowBias:{},shadowNormalBias:{},shadowRadius:{},shadowMapSize:{}}},sunShadowMatrix:{value:[]},sunShadowCascade:{value:[]},directionalLights:{value:[],properties:{direction:{},color:{}}},directionalLightShadows:{value:[],properties:{shadowIntensity:1,shadowBias:{},shadowNormalBias:{},shadowRadius:{},shadowMapSize:{}}},directionalShadowMatrix:{value:[]},spotLights:{value:[],properties:{color:{},position:{},direction:{},distance:{},coneCos:{},penumbraCos:{},decay:{}}},spotLightShadows:{value:[],properties:{shadowIntensity:1,shadowBias:{},shadowNormalBias:{},shadowRadius:{},shadowMapSize:{}}},spotLightMap:{value:[]},spotLightMatrix:{value:[]},pointLights:{value:[],properties:{color:{},position:{},decay:{},distance:{}}},pointLightShadows:{value:[],properties:{shadowIntensity:1,shadowBias:{},shadowNormalBias:{},shadowRadius:{},shadowMapSize:{},shadowCameraNear:{},shadowCameraFar:{}}},pointShadowMatrix:{value:[]},hemisphereLights:{value:[],properties:{direction:{},skyColor:{},groundColor:{}}},rectAreaLights:{value:[],properties:{color:{},position:{},width:{},height:{}}},ltc_1:{value:null},ltc_2:{value:null},probesSH:{value:[]},probesMin:{value:[]},probesMax:{value:[]},probesResolution:{value:[]},probesIntensity:{value:[]}},points:{diffuse:{value:new S0(16777215)},opacity:{value:1},size:{value:1},scale:{value:1},map:{value:null},alphaMap:{value:null},alphaMapTransform:{value:new JJ},alphaTest:{value:0},uvTransform:{value:new JJ}},sprite:{diffuse:{value:new S0(16777215)},opacity:{value:1},center:{value:new J0(0.5,0.5)},rotation:{value:0},map:{value:null},mapTransform:{value:new JJ},alphaMap:{value:null},alphaMapTransform:{value:new JJ},alphaTest:{value:0}}},Z8={basic:{uniforms:Y9([C0.common,C0.specularmap,C0.envmap,C0.aomap,C0.lightmap,C0.fog]),vertexShader:YJ.meshbasic_vert,fragmentShader:YJ.meshbasic_frag},lambert:{uniforms:Y9([C0.common,C0.specularmap,C0.envmap,C0.aomap,C0.lightmap,C0.emissivemap,C0.bumpmap,C0.normalmap,C0.displacementmap,C0.fog,C0.lights,{emissive:{value:new S0(0)},envMapIntensity:{value:1}}]),vertexShader:YJ.meshlambert_vert,fragmentShader:YJ.meshlambert_frag},phong:{uniforms:Y9([C0.common,C0.specularmap,C0.envmap,C0.aomap,C0.lightmap,C0.emissivemap,C0.bumpmap,C0.normalmap,C0.displacementmap,C0.fog,C0.lights,{emissive:{value:new S0(0)},specular:{value:new S0(1118481)},shininess:{value:30},envMapIntensity:{value:1}}]),vertexShader:YJ.meshphong_vert,fragmentShader:YJ.meshphong_frag},standard:{uniforms:Y9([C0.common,C0.envmap,C0.aomap,C0.lightmap,C0.emissivemap,C0.bumpmap,C0.normalmap,C0.displacementmap,C0.roughnessmap,C0.metalnessmap,C0.fog,C0.lights,{emissive:{value:new S0(0)},roughness:{value:1},metalness:{value:0},envMapIntensity:{value:1}}]),vertexShader:YJ.meshphysical_vert,fragmentShader:YJ.meshphysical_frag},toon:{uniforms:Y9([C0.common,C0.aomap,C0.lightmap,C0.emissivemap,C0.bumpmap,C0.normalmap,C0.displacementmap,C0.gradientmap,C0.fog,C0.lights,{emissive:{value:new S0(0)}}]),vertexShader:YJ.meshtoon_vert,fragmentShader:YJ.meshtoon_frag},matcap:{uniforms:Y9([C0.common,C0.bumpmap,C0.normalmap,C0.displacementmap,C0.fog,{matcap:{value:null}}]),vertexShader:YJ.meshmatcap_vert,fragmentShader:YJ.meshmatcap_frag},points:{uniforms:Y9([C0.points,C0.fog]),vertexShader:YJ.points_vert,fragmentShader:YJ.points_frag},dashed:{uniforms:Y9([C0.common,C0.fog,{scale:{value:1},dashSize:{value:1},totalSize:{value:2}}]),vertexShader:YJ.linedashed_vert,fragmentShader:YJ.linedashed_frag},depth:{uniforms:Y9([C0.common,C0.displacementmap]),vertexShader:YJ.depth_vert,fragmentShader:YJ.depth_frag},normal:{uniforms:Y9([C0.common,C0.bumpmap,C0.normalmap,C0.displacementmap,{opacity:{value:1}}]),vertexShader:YJ.meshnormal_vert,fragmentShader:YJ.meshnormal_frag},sprite:{uniforms:Y9([C0.sprite,C0.fog]),vertexShader:YJ.sprite_vert,fragmentShader:YJ.sprite_frag},background:{uniforms:{uvTransform:{value:new JJ},t2D:{value:null},backgroundIntensity:{value:1}},vertexShader:YJ.background_vert,fragmentShader:YJ.background_frag},backgroundCube:{uniforms:{envMap:{value:null},backgroundBlurriness:{value:0},backgroundIntensity:{value:1},backgroundRotation:{value:new JJ}},vertexShader:YJ.backgroundCube_vert,fragmentShader:YJ.backgroundCube_frag},cube:{uniforms:{tCube:{value:null},tFlip:{value:-1},opacity:{value:1}},vertexShader:YJ.cube_vert,fragmentShader:YJ.cube_frag},equirect:{uniforms:{tEquirect:{value:null}},vertexShader:YJ.equirect_vert,fragmentShader:YJ.equirect_frag},distance:{uniforms:Y9([C0.common,C0.displacementmap,{referencePosition:{value:new C},nearDistance:{value:1},farDistance:{value:1000}}]),vertexShader:YJ.distance_vert,fragmentShader:YJ.distance_frag},shadow:{uniforms:Y9([C0.lights,C0.fog,{color:{value:new S0(0)},opacity:{value:1}}]),vertexShader:YJ.shadow_vert,fragmentShader:YJ.shadow_frag}};Z8.physical={uniforms:Y9([Z8.standard.uniforms,{clearcoat:{value:0},clearcoatMap:{value:null},clearcoatMapTransform:{value:new JJ},clearcoatNormalMap:{value:null},clearcoatNormalMapTransform:{value:new JJ},clearcoatNormalScale:{value:new J0(1,1)},clearcoatRoughness:{value:0},clearcoatRoughnessMap:{value:null},clearcoatRoughnessMapTransform:{value:new JJ},diffuseRoughness:{value:0},diffuseRoughnessMap:{value:null},diffuseRoughnessMapTransform:{value:new JJ},dispersion:{value:0},retroreflectivity:{value:0},iridescence:{value:0},iridescenceMap:{value:null},iridescenceMapTransform:{value:new JJ},iridescenceIOR:{value:1.3},iridescenceThicknessMinimum:{value:100},iridescenceThicknessMaximum:{value:400},iridescenceThicknessMap:{value:null},iridescenceThicknessMapTransform:{value:new JJ},sheen:{value:0},sheenColor:{value:new S0(0)},sheenColorMap:{value:null},sheenColorMapTransform:{value:new JJ},sheenRoughness:{value:1},sheenRoughnessMap:{value:null},sheenRoughnessMapTransform:{value:new JJ},transmission:{value:0},transmissionMap:{value:null},transmissionMapTransform:{value:new JJ},transmissionSamplerSize:{value:new J0},transmissionSamplerMap:{value:null},thickness:{value:0},thicknessMap:{value:null},thicknessMapTransform:{value:new JJ},attenuationDistance:{value:0},attenuationColor:{value:new S0(0)},specularColor:{value:new S0(1,1,1)},specularColorMap:{value:null},specularColorMapTransform:{value:new JJ},specularIntensity:{value:1},specularIntensityMap:{value:null},specularIntensityMapTransform:{value:new JJ},anisotropyVector:{value:new J0},anisotropyMap:{value:null},anisotropyMapTransform:{value:new JJ}}]),vertexShader:YJ.meshphysical_vert,fragmentShader:YJ.meshphysical_frag};var AK={r:0,b:0,g:0},TO=new u0,hN=new JJ;hN.set(-1,0,0,0,1,0,0,0,1);function wO(J,Q,Z,$,W,K){let H=new S0(0),X=W===!0?0:1,Y,U,E=null,G=0,N=null,F=new WeakMap,q=null;function R(_){let k=_.isScene===!0?_.background:null;if(k&&k.isTexture){let M=k.mapping;if((M===t8||M===w8||M===P7||M===A7)&&_.backgroundBlurriness>0&&k.isPMREMTexture===!1)k=O(_);else k=Q.get(k)}return k}function O(_){let k=_.background,M=F.get(_);if(M===void 0)M={texture:null,version:0,blurriness:0,renderTarget:null,onTextureDispose:function(){M.texture.removeEventListener("dispose",M.onTextureDispose),M.texture=null,M.renderTarget.dispose(),M.renderTarget=null}},F.set(_,M);let I=_.backgroundBlurriness;if(M.texture!==k||M.version!==k.pmremVersion||M.blurriness!==I){let A=k.image;if(!(A&&(k.isCubeTexture===!0?A.length===6&&A.includes(void 0)===!1:A.height>0)))return null;if(q===null)q=new bN(J);if(M.renderTarget=q.fromTexture(k,I,M.renderTarget),M.texture!==k){if(M.texture!==null)M.texture.removeEventListener("dispose",M.onTextureDispose);k.addEventListener("dispose",M.onTextureDispose),M.texture=k}M.version=k.pmremVersion,M.blurriness=I}return M.renderTarget.texture}function D(_){let k=!1,M=R(_);if(M===null)L(H,X);else if(M&&M.isColor)L(M,1),k=!0;let I=J.xr.getEnvironmentBlendMode();if(I==="additive")Z.buffers.color.setClear(0,0,0,1,K);else if(I==="alpha-blend")Z.buffers.color.setClear(0,0,0,0,K);if(J.autoClear||k)Z.buffers.depth.setTest(!0),Z.buffers.depth.setMask(!0),Z.buffers.color.setMask(!0),J.clear(J.autoClearColor,J.autoClearDepth,J.autoClearStencil)}function V(_,k){let M=R(k);if(M&&M.isCubeTexture){if(U===void 0)U=new FJ(new D8(1,1,1),new rJ({name:"BackgroundCubeMaterial",uniforms:s6(Z8.backgroundCube.uniforms),vertexShader:Z8.backgroundCube.vertexShader,fragmentShader:Z8.backgroundCube.fragmentShader,side:eJ,depthTest:!1,depthWrite:!1,fog:!1,allowOverride:!1})),U.geometry.deleteAttribute("normal"),U.geometry.deleteAttribute("uv"),U.onBeforeRender=function(I,A,j){this.matrixWorld.copyPosition(j.matrixWorld)},Object.defineProperty(U.material,"envMap",{get:function(){return this.uniforms.envMap.value}}),$.update(U);if(U.material.uniforms.envMap.value=M,U.material.uniforms.backgroundBlurriness.value=k.backgroundBlurriness,U.material.uniforms.backgroundIntensity.value=k.backgroundIntensity,U.material.uniforms.backgroundRotation.value.setFromMatrix4(TO.makeRotationFromEuler(k.backgroundRotation)).transpose(),M.isRenderTargetTexture===!1)U.material.uniforms.backgroundRotation.value.premultiply(hN);if(U.material.toneMapped=NJ.getTransfer(M.colorSpace)!==zJ,E!==M||G!==M.version||N!==J.toneMapping)U.material.needsUpdate=!0,E=M,G=M.version,N=J.toneMapping;U.layers.enableAll(),_.unshift(U,U.geometry,U.material,0,0,null)}else if(M&&M.isTexture){if(Y===void 0)Y=new FJ(new n6(2,2),new rJ({name:"BackgroundMaterial",uniforms:s6(Z8.background.uniforms),vertexShader:Z8.background.vertexShader,fragmentShader:Z8.background.fragmentShader,side:p6,depthTest:!1,depthWrite:!1,fog:!1,allowOverride:!1})),Y.geometry.deleteAttribute("normal"),Object.defineProperty(Y.material,"map",{get:function(){return this.uniforms.t2D.value}}),$.update(Y);if(Y.material.uniforms.t2D.value=M,Y.material.uniforms.backgroundIntensity.value=k.backgroundIntensity,Y.material.toneMapped=NJ.getTransfer(M.colorSpace)!==zJ,M.matrixAutoUpdate===!0)M.updateMatrix();if(Y.material.uniforms.uvTransform.value.copy(M.matrix),E!==M||G!==M.version||N!==J.toneMapping)Y.material.needsUpdate=!0,E=M,G=M.version,N=J.toneMapping;Y.layers.enableAll(),_.unshift(Y,Y.geometry,Y.material,0,0,null)}}function L(_,k){_.getRGB(AK,uX(J)),Z.buffers.color.setClear(AK.r,AK.g,AK.b,k,K)}function B(){if(U!==void 0)U.geometry.dispose(),U.material.dispose(),U=void 0;if(Y!==void 0)Y.geometry.dispose(),Y.material.dispose(),Y=void 0;if(F=new WeakMap,q!==null)q.dispose(),q=null}return{getClearColor:function(){return H},setClearColor:function(_,k=1){H.set(_),X=k,L(H,X)},getClearAlpha:function(){return X},setClearAlpha:function(_){X=_,L(H,X)},render:D,addToRenderList:V,dispose:B}}function SO(J,Q){let Z=J.getParameter(J.MAX_VERTEX_ATTRIBS),$={},W=N(null),K=W,H=!1;function X(S,v,f,y,m){let s=!1,h=G(S,y,f,v);if(K!==h)K=h,U(K.object);if(s=F(S,y,f,m),s)q(S,y,f,m);if(m!==null)Q.update(m,J.ELEMENT_ARRAY_BUFFER);if(s||H){if(H=!1,B(S,v,f,y),m!==null)J.bindBuffer(J.ELEMENT_ARRAY_BUFFER,Q.get(m).buffer)}}function Y(){return J.createVertexArray()}function U(S){return J.bindVertexArray(S)}function E(S){return J.deleteVertexArray(S)}function G(S,v,f,y){let m=y.wireframe===!0,s=$[v.id];if(s===void 0)s={},$[v.id]=s;let h=S.isInstancedMesh===!0?S.id:0,e=s[h];if(e===void 0)e={},s[h]=e;let c=e[f.id];if(c===void 0)c={},e[f.id]=c;let i=c[m];if(i===void 0)i=N(Y()),c[m]=i;return i}function N(S){let v=[],f=[],y=[];for(let m=0;m<Z;m++)v[m]=0,f[m]=0,y[m]=0;return{geometry:null,program:null,wireframe:!1,newAttributes:v,enabledAttributes:f,attributeDivisors:y,object:S,attributes:{},index:null}}function F(S,v,f,y){let m=K.attributes,s=v.attributes,h=0,e=f.getAttributes();for(let c in e)if(e[c].location>=0){let G0=m[c],U0=s[c];if(U0===void 0){if(c==="instanceMatrix"&&S.instanceMatrix)U0=S.instanceMatrix;if(c==="instanceColor"&&S.instanceColor)U0=S.instanceColor}if(G0===void 0)return!0;if(G0.attribute!==U0)return!0;if(U0&&G0.data!==U0.data)return!0;h++}if(K.attributesNum!==h)return!0;if(K.index!==y)return!0;return!1}function q(S,v,f,y){let m={},s=v.attributes,h=0,e=f.getAttributes();for(let c in e)if(e[c].location>=0){let G0=s[c];if(G0===void 0){if(c==="instanceMatrix"&&S.instanceMatrix)G0=S.instanceMatrix;if(c==="instanceColor"&&S.instanceColor)G0=S.instanceColor}let U0={};if(U0.attribute=G0,G0&&G0.data)U0.data=G0.data;m[c]=U0,h++}K.attributes=m,K.attributesNum=h,K.index=y}function R(){let S=K.newAttributes;for(let v=0,f=S.length;v<f;v++)S[v]=0}function O(S){D(S,0)}function D(S,v){let{newAttributes:f,enabledAttributes:y,attributeDivisors:m}=K;if(f[S]=1,y[S]===0)J.enableVertexAttribArray(S),y[S]=1;if(m[S]!==v)J.vertexAttribDivisor(S,v),m[S]=v}function V(){let{newAttributes:S,enabledAttributes:v}=K;for(let f=0,y=v.length;f<y;f++)if(v[f]!==S[f])J.disableVertexAttribArray(f),v[f]=0}function L(S,v,f,y,m,s,h){if(h===!0)J.vertexAttribIPointer(S,v,f,m,s);else J.vertexAttribPointer(S,v,f,y,m,s)}function B(S,v,f,y){R();let m=y.attributes,s=f.getAttributes(),h=v.defaultAttributeValues;for(let e in s){let c=s[e];if(c.location>=0){let i=m[e];if(i===void 0){if(e==="instanceMatrix"&&S.instanceMatrix)i=S.instanceMatrix;if(e==="instanceColor"&&S.instanceColor)i=S.instanceColor}if(i!==void 0){let{normalized:G0,itemSize:U0}=i,o=Q.get(i);if(o===void 0)continue;let{buffer:$0,type:R0,bytesPerElement:p0}=o,b0=R0===J.INT||R0===J.UNSIGNED_INT||i.gpuType===n$;if(i.isInterleavedBufferAttribute){let A0=i.data,XJ=A0.isInterleavedBuffer===!0?A0.stride:A0.itemSize,t0=i.offset;if(A0.isInstancedInterleavedBuffer||A0.isInstancedBufferAttribute){for(let c0=0;c0<c.locationSize;c0++)D(c.location+c0,A0.meshPerAttribute);if(S.isInstancedMesh!==!0&&y._maxInstanceCount===void 0)y._maxInstanceCount=A0.meshPerAttribute*A0.count}else for(let c0=0;c0<c.locationSize;c0++)O(c.location+c0);J.bindBuffer(J.ARRAY_BUFFER,$0);for(let c0=0;c0<c.locationSize;c0++)L(c.location+c0,U0/c.locationSize,R0,G0,XJ*p0,(t0+U0/c.locationSize*c0)*p0,b0)}else{if(i.isInstancedBufferAttribute){for(let A0=0;A0<c.locationSize;A0++)D(c.location+A0,i.meshPerAttribute);if(S.isInstancedMesh!==!0&&y._maxInstanceCount===void 0)y._maxInstanceCount=i.meshPerAttribute*i.count}else for(let A0=0;A0<c.locationSize;A0++)O(c.location+A0);J.bindBuffer(J.ARRAY_BUFFER,$0);for(let A0=0;A0<c.locationSize;A0++)L(c.location+A0,U0/c.locationSize,R0,G0,U0*p0,U0/c.locationSize*A0*p0,b0)}}else if(h!==void 0){let G0=h[e];if(G0!==void 0)switch(G0.length){case 2:J.vertexAttrib2fv(c.location,G0);break;case 3:J.vertexAttrib3fv(c.location,G0);break;case 4:J.vertexAttrib4fv(c.location,G0);break;default:J.vertexAttrib1fv(c.location,G0)}}}}V()}function _(){A();for(let S in $){let v=$[S];for(let f in v){let y=v[f];for(let m in y){let s=y[m];for(let h in s)E(s[h].object),delete s[h];delete y[m]}}delete $[S]}}function k(S){if($[S.id]===void 0)return;let v=$[S.id];for(let f in v){let y=v[f];for(let m in y){let s=y[m];for(let h in s)E(s[h].object),delete s[h];delete y[m]}}delete $[S.id]}function M(S){for(let v in $){let f=$[v];for(let y in f){let m=f[y];if(m[S.id]===void 0)continue;let s=m[S.id];for(let h in s)E(s[h].object),delete s[h];delete m[S.id]}}}function I(S){for(let v in $){let f=$[v],y=S.isInstancedMesh===!0?S.id:0,m=f[y];if(m===void 0)continue;for(let s in m){let h=m[s];for(let e in h)E(h[e].object),delete h[e];delete m[s]}if(delete f[y],Object.keys(f).length===0)delete $[v]}}function A(){if(j(),H=!0,K===W)return;K=W,U(K.object)}function j(){W.geometry=null,W.program=null,W.wireframe=!1}return{setup:X,reset:A,resetDefaultState:j,dispose:_,releaseStatesOfGeometry:k,releaseStatesOfObject:I,releaseStatesOfProgram:M,initAttributes:R,enableAttribute:O,disableUnusedAttributes:V}}function jO(J,Q,Z){let $;function W(Y){$=Y}function K(Y,U){J.drawArrays($,Y,U),Z.update(U,$,1)}function H(Y,U,E){if(E===0)return;J.drawArraysInstanced($,Y,U,E),Z.update(U,$,E)}function X(Y,U,E){if(E===0)return;Q.get("WEBGL_multi_draw").multiDrawArraysWEBGL($,Y,0,U,0,E);let N=0;for(let F=0;F<E;F++)N+=U[F];Z.update(N,$,1)}this.setMode=W,this.render=K,this.renderInstances=H,this.renderMultiDraw=X}function vO(J,Q,Z,$){let W;function K(){if(W!==void 0)return W;if(Q.has("EXT_texture_filter_anisotropic")===!0){let M=Q.get("EXT_texture_filter_anisotropic");W=J.getParameter(M.MAX_TEXTURE_MAX_ANISOTROPY_EXT)}else W=0;return W}function H(M){if(M!==x9&&$.convert(M)!==J.getParameter(J.IMPLEMENTATION_COLOR_READ_FORMAT))return!1;return!0}function X(M){let I=M===D9&&(Q.has("EXT_color_buffer_half_float")||Q.has("EXT_color_buffer_float"));if(M!==h9&&M!==C9&&!I&&$.convert(M)!==J.getParameter(J.IMPLEMENTATION_COLOR_READ_TYPE))return!1;return!0}function Y(M){if(M==="highp"){if(J.getShaderPrecisionFormat(J.VERTEX_SHADER,J.HIGH_FLOAT).precision>0&&J.getShaderPrecisionFormat(J.FRAGMENT_SHADER,J.HIGH_FLOAT).precision>0)return"highp";M="mediump"}if(M==="mediump"){if(J.getShaderPrecisionFormat(J.VERTEX_SHADER,J.MEDIUM_FLOAT).precision>0&&J.getShaderPrecisionFormat(J.FRAGMENT_SHADER,J.MEDIUM_FLOAT).precision>0)return"mediump"}return"lowp"}let U=Z.precision!==void 0?Z.precision:"highp",E=Y(U);if(E!==U)k0("WebGLRenderer:",U,"not supported, using",E,"instead."),U=E;let G=Z.reversedDepthBuffer===!0&&Q.has("EXT_clip_control"),N=Z.logarithmicDepthBuffer===!0&&G===!1;if(Z.reversedDepthBuffer===!0&&G===!1)k0("WebGLRenderer: Unable to use reversed depth buffer due to missing EXT_clip_control extension. Fallback to default depth buffer.");if(Z.logarithmicDepthBuffer===!0&&G===!0)k0("WebGLRenderer: Logarithmic depth buffer is ignored when reversed depth buffer is enabled.");let F=J.getParameter(J.MAX_TEXTURE_IMAGE_UNITS),q=J.getParameter(J.MAX_VERTEX_TEXTURE_IMAGE_UNITS),R=J.getParameter(J.MAX_TEXTURE_SIZE),O=J.getParameter(J.MAX_CUBE_MAP_TEXTURE_SIZE),D=J.getParameter(J.MAX_VERTEX_ATTRIBS),V=J.getParameter(J.MAX_VERTEX_UNIFORM_VECTORS),L=J.getParameter(J.MAX_VARYING_VECTORS),B=J.getParameter(J.MAX_FRAGMENT_UNIFORM_VECTORS),_=J.getParameter(J.MAX_SAMPLES),k=J.getParameter(J.SAMPLES);return{isWebGL2:!0,getMaxAnisotropy:K,getMaxPrecision:Y,textureFormatReadable:H,textureTypeReadable:X,precision:U,logarithmicDepthBuffer:N,reversedDepthBuffer:G,maxTextures:F,maxVertexTextures:q,maxTextureSize:R,maxCubemapSize:O,maxAttributes:D,maxVertexUniforms:V,maxVaryings:L,maxFragmentUniforms:B,maxSamples:_,samples:k}}function fO(J){let Q=this,Z=null,$=0,W=!1,K=!1,H=new A9,X=new JJ,Y={value:null,needsUpdate:!1};this.uniform=Y,this.numPlanes=0,this.numIntersection=0,this.init=function(G,N){let F=G.length!==0||N||$!==0||W;return W=N,$=G.length,F},this.beginShadows=function(){K=!0,E(null)},this.endShadows=function(){K=!1},this.setGlobalState=function(G,N){Z=E(G,N,0)},this.setState=function(G,N,F){let{clippingPlanes:q,clipIntersection:R,clipShadows:O}=G,D=J.get(G);if(!W||q===null||q.length===0||K&&!O)if(K)E(null);else U();else{let V=K?0:$,L=V*4,B=D.clippingState||null;Y.value=B,B=E(q,N,L,F);for(let _=0;_!==L;++_)B[_]=Z[_];D.clippingState=B,this.numIntersection=R?this.numPlanes:0,this.numPlanes+=V}};function U(){if(Y.value!==Z)Y.value=Z,Y.needsUpdate=$>0;Q.numPlanes=$,Q.numIntersection=0}function E(G,N,F,q){let R=G!==null?G.length:0,O=null;if(R!==0){if(O=Y.value,q!==!0||O===null){let D=F+R*4,V=N.matrixWorldInverse;if(X.getNormalMatrix(V),O===null||O.length<D)O=new Float32Array(D);for(let L=0,B=F;L!==R;++L,B+=4)H.copy(G[L]).applyMatrix4(V,X),H.normal.toArray(O,B),O[B+3]=H.constant}Y.value=O,Y.needsUpdate=!0}return Q.numPlanes=R,Q.numIntersection=0,O}}var MN=256,yO=3,bO=20,xN=256,pN=16,hO=3,xO=new C,pO=new S0;class IZ{constructor(J){this._renderer=J,this._cubeSize=0,this._sourceTarget=null,this._cubeMapGenerator=new bY(J,"PMREM"),this._blurMaterial=null,this._ggxMaterial=null,this._integrationMaterial=null}fromScene(J,Q=0,Z=0.1,$=100,W={}){let{size:K=256,position:H=xO}=W,X=this._renderer;this._setSize(K);let Y=this._allocateTarget(),U=this._getSourceTarget(!0);if(Q>0)U.texture.mipmapsAutoUpdate=!1;let{autoClear:E,autoClearColor:G,autoClearDepth:N,autoClearStencil:F}=X,q=J.background;if(X.autoClear=!0,X.autoClearColor=!0,X.autoClearDepth=!0,X.autoClearStencil=!0,q===null)J.background=X.getClearColor(pO);let R=new c7(Z,$,U);if(R.position.copy(H),R.update(X,J),X.autoClear=E,X.autoClearColor=G,X.autoClearDepth=N,X.autoClearStencil=F,J.background=q,Q>0)U.texture.mipmapsAutoUpdate=!0,this._blur(Y,Q);return this._applyPMREM(Y),Y}fromEquirectangular(J,Q=null){return this._fromTexture(J,Q)}fromCubemap(J,Q=null){return this._fromTexture(J,Q)}compileCubemapShader(){this._cubeMapGenerator.compileCubemapShader()}compileEquirectangularShader(){this._cubeMapGenerator.compileEquirectangularShader()}dispose(){if(this._sourceTarget!==null)this._sourceTarget.dispose();if(this._blurMaterial!==null)this._blurMaterial.dispose();if(this._ggxMaterial!==null)this._ggxMaterial.dispose();if(this._integrationMaterial!==null)this._integrationMaterial.dispose();this._cubeMapGenerator.dispose()}static lodToRoughness(J,Q){return Q>0?1-Math.sqrt(1-J/Q):0}_setSize(J){this._cubeSize=Math.max(MN,jQ(J))}_fromTexture(J,Q){if(J.mapping===t8||J.mapping===w8)this._setSize(J.image.length===0?MN:J.image[0].width||J.image[0].image.width);else this._setSize(J.image.width/4);let Z=Q||this._allocateTarget();return this._cubeMapGenerator.fromTexture(J,this._getSourceTarget()),this._applyPMREM(Z),Z}_allocateTarget(){let J=this._cubeSize,Q=CK(J,!1,!1),Z=Math.log2(J)-yO;for(let $=0;$<=Z;$++)Q.texture.mipmaps.push({width:J>>$,height:J>>$});return Q.texture.name="PMREM",Q.texture.isPMREMTexture=!0,Q}_getSourceTarget(J=!1){let Q=this._cubeSize,Z=this._sourceTarget;if(Z===null||Z.width!==Q||J&&Z.depthBuffer===!1){if(Z!==null)Z.dispose();this._sourceTarget=CK(Q,!0,J)}return this._sourceTarget}_applyPMREM(J){if(this._ggxMaterial===null)this._ggxMaterial=gO(),this._integrationMaterial=mO();let Q=this._cubeSize,Z=J.texture.mipmaps.length-1,$=this._ggxMaterial.uniforms;$.envMap.value=this._sourceTarget.texture;let W=this._integrationMaterial.uniforms;W.envMap.value=this._sourceTarget.texture,W.sourceLod.value=Math.log2(Q/pN);for(let K=0;K<=Z;K++){let H=IZ.lodToRoughness(K,Z);if(K>Z-hO)W.roughness.value=H,this._cubeMapGenerator.render(J,K,this._integrationMaterial);else{let X=H>0?Math.log2(Q)+0.5*Math.log2(6/(xN*Math.pow(H,4)))+0.5:0;$.roughness.value=H,$.lodBias.value=X,this._cubeMapGenerator.render(J,K,this._ggxMaterial)}}}_blur(J,Q){if(this._blurMaterial===null)this._blurMaterial=lO();let Z=this._blurMaterial,$=Z.uniforms,W=this._sourceTarget;$.sigma.value=Math.min(Q,Math.PI)/Math.SQRT2,$.envMap.value=W.texture,this._cubeMapGenerator.render(J,0,Z),$.envMap.value=J.texture,this._cubeMapGenerator.render(W,0,Z)}}function gO(){return s7("PMREMGGXConvolution",{envMap:{value:null},roughness:{value:0},lodBias:{value:0}},`

		#define GGX_SAMPLES ${xN}u

		varying vec3 vWorldDirection;

		uniform samplerCube envMap;
		uniform float roughness;
		uniform float lodBias;

		#include <common>

		// Van der Corput radical inverse
		float radicalInverse_VdC( uint bits ) {

			bits = ( bits << 16u ) | ( bits >> 16u );
			bits = ( ( bits & 0x55555555u ) << 1u ) | ( ( bits & 0xAAAAAAAAu ) >> 1u );
			bits = ( ( bits & 0x33333333u ) << 2u ) | ( ( bits & 0xCCCCCCCCu ) >> 2u );
			bits = ( ( bits & 0x0F0F0F0Fu ) << 4u ) | ( ( bits & 0xF0F0F0F0u ) >> 4u );
			bits = ( ( bits & 0x00FF00FFu ) << 8u ) | ( ( bits & 0xFF00FF00u ) >> 8u );
			return float( bits ) * 2.3283064365386963e-10; // / 0x100000000

		}

		// Hammersley sequence
		vec2 hammersley( uint i, uint N ) {

			return vec2( float( i ) / float( N ), radicalInverse_VdC( i ) );

		}

		void main() {

			vec3 N = normalize( vWorldDirection );

			// For very low roughness, just sample the environment directly
			if ( roughness < 0.001 ) {

				gl_FragColor = vec4( textureLod( envMap, N, 0.0 ).rgb, 1.0 );
				return;

			}

			float alpha = roughness * roughness;
			float alpha2 = alpha * alpha;

			// Tangent space basis for VNDF sampling
			vec3 up = abs( N.z ) < 0.999 ? vec3( 0.0, 0.0, 1.0 ) : vec3( 1.0, 0.0, 0.0 );
			vec3 tangent = normalize( cross( up, N ) );
			vec3 bitangent = cross( N, tangent );

			vec3 prefilteredColor = vec3( 0.0 );
			float totalWeight = 0.0;

			for ( uint i = 0u; i < GGX_SAMPLES; i ++ ) {

				vec2 Xi = hammersley( i, GGX_SAMPLES );

				// With V = N, sample the reflected direction directly.
				float invQ = 1.0 / ( 1.0 - Xi.x + alpha2 * Xi.x );
				float NdotL = ( 1.0 - Xi.x - alpha2 * Xi.x ) * invQ;

				if ( NdotL > 0.0 ) {

					float phi = 2.0 * PI * Xi.y;
					float sinTheta = 2.0 * alpha * sqrt( Xi.x * ( 1.0 - Xi.x ) ) * invQ;
					vec3 L = N * NdotL + ( tangent * cos( phi ) + bitangent * sin( phi ) ) * sinTheta;

					// Match the source mip to the sample's solid angle. The terms
					// independent of the sample are precomputed in lodBias.
					float d = alpha2 * invQ;
					float lod = max( log2( d ) + lodBias, 0.0 );

					// Weight by NdotL for the split-sum approximation
					prefilteredColor += textureLod( envMap, L, lod ).rgb * NdotL;
					totalWeight += NdotL;

				}

			}

			gl_FragColor = vec4( prefilteredColor / totalWeight, 1.0 );

		}
	`)}function mO(){return s7("PMREMGGXIntegration",{envMap:{value:null},roughness:{value:0},sourceLod:{value:0},sourceSize:{value:pN}},`

		varying vec3 vWorldDirection;

		uniform samplerCube envMap;
		uniform float roughness;
		uniform float sourceLod;
		uniform int sourceSize;

		void main() {

			vec3 N = normalize( vWorldDirection );

			float alpha = roughness * roughness;
			float alpha2 = alpha * alpha;

			float texelSize = 2.0 / float( sourceSize );

			vec3 prefilteredColor = vec3( 0.0 );
			float totalWeight = 0.0;

			// Pair opposite texels: only the one in N's hemisphere contributes.
			for ( int face = 0; face < 3; face ++ ) {

				for ( int y = 0; y < sourceSize; y ++ ) {

					for ( int x = 0; x < sourceSize; x ++ ) {

						vec2 uv = ( vec2( x, y ) + 0.5 ) * texelSize - 1.0;
						vec3 texelDirection = face == 0 ? vec3( 1.0, uv ) : ( face == 1 ? vec3( uv.x, 1.0, uv.y ) : vec3( uv, 1.0 ) );

						float invDistance = inversesqrt( 1.0 + dot( uv, uv ) );
						float NdotL = dot( N, texelDirection );
						texelDirection *= NdotL < 0.0 ? - 1.0 : 1.0;
						NdotL = abs( NdotL ) * invDistance;

						// With V = N, NdotH squared is ( 1 + NdotL ) / 2. Common factors
						// in the GGX distribution and texel solid angle cancel when normalized.
						float d = 1.0 + alpha2 + ( alpha2 - 1.0 ) * NdotL;
						float weight = NdotL * invDistance * invDistance * invDistance / ( d * d );

						prefilteredColor += textureLod( envMap, texelDirection, sourceLod ).rgb * weight;
						totalWeight += weight;

					}

				}

			}

			gl_FragColor = vec4( prefilteredColor / totalWeight, 1.0 );

		}
	`)}function lO(){return s7("PMREMSphericalGaussianBlur",{envMap:{value:null},sigma:{value:0}},`

		#define SAMPLES ${bO}
		#define GOLDEN_ANGLE 2.39996322973

		varying vec3 vWorldDirection;

		uniform samplerCube envMap;
		uniform float sigma;

		#include <common>

		void main() {

			vec3 outputDirection = normalize( vWorldDirection );

			vec3 up = abs( outputDirection.z ) < 0.999 ? vec3( 0.0, 0.0, 1.0 ) : vec3( 1.0, 0.0, 0.0 );
			vec3 tangent = normalize( cross( up, outputDirection ) );
			vec3 bitangent = cross( outputDirection, tangent );

			// Truncate the kernel at three standard deviations or at the antipode.
			float thetaMax = min( 3.0 * sigma, PI );
			float truncation = 1.0 - exp( - 0.5 * thetaMax * thetaMax / ( sigma * sigma ) );

			vec3 accumColor = vec3( 0.0 );
			float accumWeight = 0.0;

			for ( int i = 0; i < SAMPLES; i ++ ) {

				// Stratified inverse-CDF sampling of the Gaussian, placed on a golden-angle spiral.
				float stratum = ( float( i ) + 0.5 ) / float( SAMPLES );
				float theta = sigma * sqrt( - 2.0 * log( 1.0 - stratum * truncation ) );
				float phi = float( i ) * GOLDEN_ANGLE;

				vec3 offset = cos( phi ) * tangent + sin( phi ) * bitangent;
				vec3 sampleDirection = cos( theta ) * outputDirection + sin( theta ) * offset;

				// Correct the planar sample density to solid angle.
				float weight = sin( theta ) / theta;

				accumColor += weight * textureLod( envMap, sampleDirection, 0.0 ).rgb;
				accumWeight += weight;

			}

			gl_FragColor = vec4( accumColor / accumWeight, 1.0 );

		}
	`)}function dO(J){let Q=new WeakMap,Z=new WeakMap,$=null;function W(N,F=!1){if(N===null||N===void 0)return null;if(F)return H(N);return K(N)}function K(N){if(N&&N.isTexture){let F=N.mapping;if(F===P7||F===A7)if(Q.has(N)){let q=Q.get(N).texture;return X(q,N.mapping)}else{let q=N.image;if(q&&q.height>0){let R=new zZ(q.height);return R.fromEquirectangularTexture(J,N),Q.set(N,R),N.addEventListener("dispose",U),X(R.texture,N.mapping)}else return null}}return N}function H(N){if(N&&N.isTexture&&N.isPMREMTexture!==!0){let F=N.mapping,q=F===P7||F===A7,R=F===t8||F===w8;if(q||R){let O=Z.get(N),D=O!==void 0?O.texture.pmremVersion:0;if(N.isRenderTargetTexture&&N.pmremVersion!==D){if($===null)$=new IZ(J);return O=q?$.fromEquirectangular(N,O):$.fromCubemap(N,O),O.texture.pmremVersion=N.pmremVersion,Z.set(N,O),O.texture}else if(O!==void 0)return O.texture;else{let V=N.image;if(q&&V&&V.height>0||R&&V&&Y(V)){if($===null)$=new IZ(J);return O=q?$.fromEquirectangular(N):$.fromCubemap(N),O.texture.pmremVersion=N.pmremVersion,Z.set(N,O),N.addEventListener("dispose",E),O.texture}else return null}}}return N}function X(N,F){if(F===P7)N.mapping=t8;else if(F===A7)N.mapping=w8;return N}function Y(N){let F=0,q=6;for(let R=0;R<q;R++)if(N[R]!==void 0)F++;return F===q}function U(N){let F=N.target;F.removeEventListener("dispose",U);let q=Q.get(F);if(q!==void 0)Q.delete(F),q.dispose()}function E(N){let F=N.target;F.removeEventListener("dispose",E);let q=Z.get(F);if(q!==void 0)Z.delete(F),q.dispose()}function G(){if(Q=new WeakMap,Z=new WeakMap,$!==null)$.dispose(),$=null}return{get:W,dispose:G}}function uO(J){let Q={};function Z($){if(Q[$]!==void 0)return Q[$];let W=J.getExtension($);return Q[$]=W,W}return{has:function($){return Z($)!==null},init:function(){Z("EXT_color_buffer_float"),Z("WEBGL_clip_cull_distance"),Z("OES_texture_float_linear"),Z("EXT_color_buffer_half_float"),Z("WEBGL_multisampled_render_to_texture"),Z("WEBGL_render_shared_exponent")},get:function($){let W=Z($);if(W===null)tJ("WebGLRenderer: "+$+" extension not supported.");return W}}}function cO(J,Q,Z,$){let W={},K=new WeakMap,H=new FinalizationRegistry((q)=>delete W[q]);function X(q){Y(q.target)}function Y(q){if(q.index!==null)Q.remove(q.index);for(let O in q.attributes)Q.remove(q.attributes[O]);q.removeEventListener("dispose",X),delete W[q.id],H.unregister(q);let R=K.get(q);if(R)Q.remove(R),K.delete(q);if($.releaseStatesOfGeometry(q),q.isInstancedBufferGeometry===!0)delete q._maxInstanceCount;Z.memory.geometries--}function U(q,R){if(W[R.id]!==void 0)return R;return R.addEventListener("dispose",X),W[R.id]=new WeakRef(R),H.register(R,R.id,R),Z.memory.geometries++,R}function E(q){let R=q.attributes;for(let O in R)Q.update(R[O],J.ARRAY_BUFFER)}function G(q){let R=q.index,O=q.attributes.position,D=0;if(O===void 0)return;let V=R!==null?R.count:O.count-1,B=new(O.count>=65535?hQ:bQ)(Math.ceil(V/3)*6,1),_=B.array;if(R!==null){let M=R.array;D=R.version;for(let I=0,A=0;I<V;I+=3){let j=M[I+0],S=M[I+1],v=M[I+2];_[A++]=j,_[A++]=S,_[A++]=S,_[A++]=v,_[A++]=v,_[A++]=j}}else{D=O.version;for(let M=0,I=0;M<V;M+=3){let A=M+0,j=M+1,S=M+2;_[I++]=A,_[I++]=j,_[I++]=j,_[I++]=S,_[I++]=S,_[I++]=A}}B.version=D;let k=K.get(q);if(k)Q.remove(k);K.set(q,B)}function N(q){let R=K.get(q);if(R){let O=q.index;if(O!==null){if(R.version<O.version)G(q)}}else G(q);return K.get(q)}function F(){for(let q in W){let R=W[q].deref();if(R!==void 0)Y(R)}}return{get:U,update:E,getWireframeAttribute:N,dispose:F}}function nO(J,Q,Z){let $;function W(G){$=G}let K,H;function X(G){K=G.type,H=G.bytesPerElement}function Y(G,N){J.drawElements($,N,K,G*H),Z.update(N,$,1)}function U(G,N,F){if(F===0)return;J.drawElementsInstanced($,N,K,G*H,F),Z.update(N,$,F)}function E(G,N,F){if(F===0)return;Q.get("WEBGL_multi_draw").multiDrawElementsWEBGL($,N,0,K,G,0,F);let R=0;for(let O=0;O<F;O++)R+=N[O];Z.update(R,$,1)}this.setMode=W,this.setIndex=X,this.render=Y,this.renderInstances=U,this.renderMultiDraw=E}function sO(J){let Q={geometries:0,textures:0},Z={frame:0,calls:0,triangles:0,points:0,lines:0};function $(K,H,X){switch(Z.calls++,H){case J.TRIANGLES:Z.triangles+=X*(K/3);break;case J.LINES:Z.lines+=X*(K/2);break;case J.LINE_STRIP:Z.lines+=X*(K-1);break;case J.LINE_LOOP:Z.lines+=X*K;break;case J.POINTS:Z.points+=X*K;break;default:m0("WebGLInfo: Unknown draw mode:",H);break}}function W(){Z.calls=0,Z.triangles=0,Z.points=0,Z.lines=0}return{memory:Q,render:Z,programs:null,autoReset:!0,reset:W,update:$}}function iO(J,Q,Z){let $=new WeakMap,W=new HJ;function K(H,X,Y){let U=H.morphTargetInfluences,E=X.morphAttributes.position||X.morphAttributes.normal||X.morphAttributes.color,G=E!==void 0?E.length:0,N=$.get(X);if(N===void 0||N.count!==G){let A=function(){M.dispose(),$.delete(X),X.removeEventListener("dispose",A)};if(N!==void 0)N.texture.dispose();let F=X.morphAttributes.position!==void 0,q=X.morphAttributes.normal!==void 0,R=X.morphAttributes.color!==void 0,O=X.morphAttributes.position||[],D=X.morphAttributes.normal||[],V=X.morphAttributes.color||[],L=0;if(F===!0)L=1;if(q===!0)L=2;if(R===!0)L=3;let B=X.attributes.position.count*L,_=1;if(B>Q.maxTextureSize)_=Math.ceil(B/Q.maxTextureSize),B=Q.maxTextureSize;let k=new Float32Array(B*_*4*G),M=new w7(k,B,_,G);M.type=C9,M.needsUpdate=!0;let I=L*4;for(let j=0;j<G;j++){let S=O[j],v=D[j],f=V[j],y=B*_*4*j;for(let m=0;m<S.count;m++){let s=m*I;if(F===!0)W.fromBufferAttribute(S,m),k[y+s+0]=W.x,k[y+s+1]=W.y,k[y+s+2]=W.z,k[y+s+3]=0;if(q===!0)W.fromBufferAttribute(v,m),k[y+s+4]=W.x,k[y+s+5]=W.y,k[y+s+6]=W.z,k[y+s+7]=0;if(R===!0)W.fromBufferAttribute(f,m),k[y+s+8]=W.x,k[y+s+9]=W.y,k[y+s+10]=W.z,k[y+s+11]=f.itemSize===4?W.w:1}}N={count:G,texture:M,size:new J0(B,_)},$.set(X,N),X.addEventListener("dispose",A)}if(H.isInstancedMesh===!0&&H.morphTexture!==null)Y.getUniforms().setValue(J,"morphTexture",H.morphTexture,Z);else{let F=0;for(let R=0;R<U.length;R++)F+=U[R];let q=X.morphTargetsRelative?1:1-F;Y.getUniforms().setValue(J,"morphTargetBaseInfluence",q),Y.getUniforms().setValue(J,"morphTargetInfluences",U)}Y.getUniforms().setValue(J,"morphTargetsTexture",N.texture,Z),Y.getUniforms().setValue(J,"morphTargetsTextureSize",N.size)}return{update:K}}function oO(J,Q,Z,$,W){let K=new WeakMap;function H(U){let E=W.render.frame,G=U.geometry,N=Q.get(U,G);if(K.get(N)!==E)Q.update(N),K.set(N,E);if(U.isInstancedMesh){if(U.hasEventListener("dispose",Y)===!1)U.addEventListener("dispose",Y);if(K.get(U)!==E){if(Z.update(U.instanceMatrix,J.ARRAY_BUFFER),U.instanceColor!==null)Z.update(U.instanceColor,J.ARRAY_BUFFER);K.set(U,E)}}if(U.isSkinnedMesh){let F=U.skeleton;if(K.get(F)!==E)F.update(),K.set(F,E)}return N}function X(){K=new WeakMap}function Y(U){let E=U.target;if(E.removeEventListener("dispose",Y),$.releaseStatesOfObject(E),Z.remove(E.instanceMatrix),E.instanceColor!==null)Z.remove(E.instanceColor)}return{update:H,dispose:X}}var aO={[x$]:"LINEAR_TONE_MAPPING",[p$]:"REINHARD_TONE_MAPPING",[g$]:"CINEON_TONE_MAPPING",[m$]:"ACES_FILMIC_TONE_MAPPING",[d$]:"AGX_TONE_MAPPING",[u$]:"NEUTRAL_TONE_MAPPING",[l$]:"CUSTOM_TONE_MAPPING"};function rO(J,Q,Z,$,W,K){let H=new CJ(Q,Z,{type:J,depthBuffer:W,stencilBuffer:K,samples:$?4:0,storeMultisampledDepthBuffer:!1,storeMultisampledStencilBuffer:!1,resolveDepthBuffer:!1,resolveStencilBuffer:!1}),X=null,Y=null,U=null,E=new i0;E.setAttribute("position",new q0([-1,3,0,-1,-1,0,3,-1,0],3)),E.setAttribute("uv",new q0([0,2,0,0,2,0],2));let G=new HZ({uniforms:{tDiffuse:{value:null}},vertexShader:`
			precision highp float;

			uniform mat4 modelViewMatrix;
			uniform mat4 projectionMatrix;

			attribute vec3 position;
			attribute vec2 uv;

			varying vec2 vUv;

			void main() {
				vUv = uv;
				gl_Position = projectionMatrix * modelViewMatrix * vec4( position, 1.0 );
			}`,fragmentShader:`
			precision highp float;

			uniform sampler2D tDiffuse;

			varying vec2 vUv;

			#include <tonemapping_pars_fragment>
			#include <colorspace_pars_fragment>

			void main() {
				gl_FragColor = texture2D( tDiffuse, vUv );

				#ifdef LINEAR_TONE_MAPPING
					gl_FragColor.rgb = LinearToneMapping( gl_FragColor.rgb );
				#elif defined( REINHARD_TONE_MAPPING )
					gl_FragColor.rgb = ReinhardToneMapping( gl_FragColor.rgb );
				#elif defined( CINEON_TONE_MAPPING )
					gl_FragColor.rgb = CineonToneMapping( gl_FragColor.rgb );
				#elif defined( ACES_FILMIC_TONE_MAPPING )
					gl_FragColor.rgb = ACESFilmicToneMapping( gl_FragColor.rgb );
				#elif defined( AGX_TONE_MAPPING )
					gl_FragColor.rgb = AgXToneMapping( gl_FragColor.rgb );
				#elif defined( NEUTRAL_TONE_MAPPING )
					gl_FragColor.rgb = NeutralToneMapping( gl_FragColor.rgb );
				#elif defined( CUSTOM_TONE_MAPPING )
					gl_FragColor.rgb = CustomToneMapping( gl_FragColor.rgb );
				#endif

				#ifdef SRGB_TRANSFER
					gl_FragColor = sRGBTransferOETF( gl_FragColor );
				#endif
			}`,depthTest:!1,depthWrite:!1}),N=new FJ(E,G),F=new M8(-1,1,1,-1,0,1),q=null,R=null,O=!1,D,V=null,L=[],B=!1,_=performance.now();this.setSize=function(k,M){if(H.setSize(k,M),X!==null)X.setSize(k,M);if(Y!==null)Y.setSize(k,M);for(let I=0;I<L.length;I++){let A=L[I];if(A.setSize)A.setSize(k,M)}},this.setEffects=function(k){L=k,B=L.length>0&&L[0].isRenderPass===!0;let{width:M,height:I}=H;if(L.length>0&&X===null)X=new CJ(M,I,{type:D9,depthBuffer:!1,stencilBuffer:!1}),Y=new CJ(M,I,{type:D9,depthBuffer:!1,stencilBuffer:!1});let A=W===!0&&L.some((j)=>j.needsDepthTexture===!0);if(A!==(H.depthTexture!==null)){if(A===!0&&U===null){if(U=new Q8(M,I),K===!0)U.format=q8,U.type=e8}H.dispose(),H.depthTexture=A?U:null,H.resolveDepthBuffer=A,H.storeMultisampledDepthBuffer=A}for(let j=0;j<L.length;j++){let S=L[j];if(S.setSize)S.setSize(M,I);if(A&&S.needsDepthTexture===!0&&S.setDepthTexture)S.setDepthTexture(U)}},this.begin=function(k,M){if(O)return!1;if(k.toneMapping===k9&&L.length===0)return!1;if(V=M,M!==null){let{width:I,height:A}=M;if(H.width!==I||H.height!==A)this.setSize(I,A)}if(B===!1)k.setRenderTarget(H);return D=k.toneMapping,k.toneMapping=k9,!0},this.hasRenderPass=function(){return B},this.end=function(k){k.toneMapping=D,O=!0;let M=performance.now(),I=(M-_)/1000;_=M;let A=H,j=X;for(let S=0;S<L.length;S++){let v=L[S];if(v.enabled===!1)continue;if(v.render(k,j,A,I),v.needsSwap!==!1)A=j,j=j===X?Y:X}if(q!==k.outputColorSpace||R!==k.toneMapping){if(q=k.outputColorSpace,R=k.toneMapping,G.defines={},NJ.getTransfer(q)===zJ)G.defines.SRGB_TRANSFER="";let S=aO[R];if(S)G.defines[S]="";G.needsUpdate=!0}G.uniforms.tDiffuse.value=A.texture,k.setRenderTarget(V),k.render(N,F),V=null,O=!1},this.isCompositing=function(){return O},this.dispose=function(){if(H.dispose(),X!==null)X.dispose();if(Y!==null)Y.dispose();if(U!==null)U.dispose();E.dispose(),G.dispose()}}var gN=new wJ,mN=new Q8(1,1),lN=new lQ(1),dN=new w7,uN=new S7,cN=new d6,RN=[],VN=[],LN=new Float32Array(16),BN=new Float32Array(9),IN=new Float32Array(4);function i7(J,Q,Z){let $=J[0];if($<=0||$>0)return J;let W=Q*Z,K=RN[W];if(K===void 0)K=new Float32Array(W),RN[W]=K;if(Q!==0){$.toArray(K,0);for(let H=1,X=0;H!==Q;++H)X+=Z,J[H].toArray(K,X)}return K}function nJ(J,Q){if(J.length!==Q.length)return!1;for(let Z=0,$=J.length;Z<$;Z++)if(J[Z]!==Q[Z])return!1;return!0}function sJ(J,Q){for(let Z=0,$=Q.length;Z<$;Z++)J[Z]=Q[Z]}function TK(J,Q){let Z=VN[Q];if(Z===void 0)Z=new Int32Array(Q),VN[Q]=Z;for(let $=0;$!==Q;++$)Z[$]=J.allocateTextureUnit();return Z}function tO(J,Q){let Z=this.cache;if(Z[0]===Q)return;J.uniform1f(this.addr,Q),Z[0]=Q}function eO(J,Q){let Z=this.cache;if(Q.x!==void 0){if(Z[0]!==Q.x||Z[1]!==Q.y)J.uniform2f(this.addr,Q.x,Q.y),Z[0]=Q.x,Z[1]=Q.y}else{if(nJ(Z,Q))return;J.uniform2fv(this.addr,Q),sJ(Z,Q)}}function JM(J,Q){let Z=this.cache;if(Q.x!==void 0){if(Z[0]!==Q.x||Z[1]!==Q.y||Z[2]!==Q.z)J.uniform3f(this.addr,Q.x,Q.y,Q.z),Z[0]=Q.x,Z[1]=Q.y,Z[2]=Q.z}else if(Q.r!==void 0){if(Z[0]!==Q.r||Z[1]!==Q.g||Z[2]!==Q.b)J.uniform3f(this.addr,Q.r,Q.g,Q.b),Z[0]=Q.r,Z[1]=Q.g,Z[2]=Q.b}else{if(nJ(Z,Q))return;J.uniform3fv(this.addr,Q),sJ(Z,Q)}}function QM(J,Q){let Z=this.cache;if(Q.x!==void 0){if(Z[0]!==Q.x||Z[1]!==Q.y||Z[2]!==Q.z||Z[3]!==Q.w)J.uniform4f(this.addr,Q.x,Q.y,Q.z,Q.w),Z[0]=Q.x,Z[1]=Q.y,Z[2]=Q.z,Z[3]=Q.w}else{if(nJ(Z,Q))return;J.uniform4fv(this.addr,Q),sJ(Z,Q)}}function ZM(J,Q){let Z=this.cache,$=Q.elements;if($===void 0){if(nJ(Z,Q))return;J.uniformMatrix2fv(this.addr,!1,Q),sJ(Z,Q)}else{if(nJ(Z,$))return;IN.set($),J.uniformMatrix2fv(this.addr,!1,IN),sJ(Z,$)}}function $M(J,Q){let Z=this.cache,$=Q.elements;if($===void 0){if(nJ(Z,Q))return;J.uniformMatrix3fv(this.addr,!1,Q),sJ(Z,Q)}else{if(nJ(Z,$))return;BN.set($),J.uniformMatrix3fv(this.addr,!1,BN),sJ(Z,$)}}function WM(J,Q){let Z=this.cache,$=Q.elements;if($===void 0){if(nJ(Z,Q))return;J.uniformMatrix4fv(this.addr,!1,Q),sJ(Z,Q)}else{if(nJ(Z,$))return;LN.set($),J.uniformMatrix4fv(this.addr,!1,LN),sJ(Z,$)}}function KM(J,Q){let Z=this.cache;if(Q=Number(Q),Z[0]===Q)return;J.uniform1i(this.addr,Q),Z[0]=Q}function HM(J,Q){let Z=this.cache;if(Q.x!==void 0){if(Z[0]!==Q.x||Z[1]!==Q.y)J.uniform2i(this.addr,Q.x,Q.y),Z[0]=Q.x,Z[1]=Q.y}else{if(nJ(Z,Q))return;J.uniform2iv(this.addr,Q),sJ(Z,Q)}}function XM(J,Q){let Z=this.cache;if(Q.x!==void 0){if(Z[0]!==Q.x||Z[1]!==Q.y||Z[2]!==Q.z)J.uniform3i(this.addr,Q.x,Q.y,Q.z),Z[0]=Q.x,Z[1]=Q.y,Z[2]=Q.z}else{if(nJ(Z,Q))return;J.uniform3iv(this.addr,Q),sJ(Z,Q)}}function YM(J,Q){let Z=this.cache;if(Q.x!==void 0){if(Z[0]!==Q.x||Z[1]!==Q.y||Z[2]!==Q.z||Z[3]!==Q.w)J.uniform4i(this.addr,Q.x,Q.y,Q.z,Q.w),Z[0]=Q.x,Z[1]=Q.y,Z[2]=Q.z,Z[3]=Q.w}else{if(nJ(Z,Q))return;J.uniform4iv(this.addr,Q),sJ(Z,Q)}}function UM(J,Q){let Z=this.cache;if(Z[0]===Q)return;J.uniform1ui(this.addr,Q),Z[0]=Q}function GM(J,Q){let Z=this.cache;if(Q.x!==void 0){if(Z[0]!==Q.x||Z[1]!==Q.y)J.uniform2ui(this.addr,Q.x,Q.y),Z[0]=Q.x,Z[1]=Q.y}else{if(nJ(Z,Q))return;J.uniform2uiv(this.addr,Q),sJ(Z,Q)}}function NM(J,Q){let Z=this.cache;if(Q.x!==void 0){if(Z[0]!==Q.x||Z[1]!==Q.y||Z[2]!==Q.z)J.uniform3ui(this.addr,Q.x,Q.y,Q.z),Z[0]=Q.x,Z[1]=Q.y,Z[2]=Q.z}else{if(nJ(Z,Q))return;J.uniform3uiv(this.addr,Q),sJ(Z,Q)}}function EM(J,Q){let Z=this.cache;if(Q.x!==void 0){if(Z[0]!==Q.x||Z[1]!==Q.y||Z[2]!==Q.z||Z[3]!==Q.w)J.uniform4ui(this.addr,Q.x,Q.y,Q.z,Q.w),Z[0]=Q.x,Z[1]=Q.y,Z[2]=Q.z,Z[3]=Q.w}else{if(nJ(Z,Q))return;J.uniform4uiv(this.addr,Q),sJ(Z,Q)}}function wK(J){if(J.version===0)J.compareFunction=SW,J.needsUpdate=!0;return J}function FM(J,Q,Z){let $=this.cache,W=Z.allocateTextureUnit();if($[0]!==W)J.uniform1i(this.addr,W),$[0]=W;let K;if(this.type===J.SAMPLER_2D_SHADOW)K=wK(mN);else K=gN;Z.setTexture2D(Q||K,W)}function qM(J,Q,Z){let $=this.cache,W=Z.allocateTextureUnit();if($[0]!==W)J.uniform1i(this.addr,W),$[0]=W;Z.setTexture3D(Q||uN,W)}function DM(J,Q,Z){let $=this.cache,W=Z.allocateTextureUnit();if($[0]!==W)J.uniform1i(this.addr,W),$[0]=W;let K;if(this.type===J.SAMPLER_CUBE_SHADOW)K=wK(lN);else K=cN;Z.setTextureCube(Q||K,W)}function OM(J,Q,Z){let $=this.cache,W=Z.allocateTextureUnit();if($[0]!==W)J.uniform1i(this.addr,W),$[0]=W;Z.setTexture2DArray(Q||dN,W)}function MM(J){switch(J){case 5126:return tO;case 35664:return eO;case 35665:return JM;case 35666:return QM;case 35674:return ZM;case 35675:return $M;case 35676:return WM;case 5124:case 35670:return KM;case 35667:case 35671:return HM;case 35668:case 35672:return XM;case 35669:case 35673:return YM;case 5125:return UM;case 36294:return GM;case 36295:return NM;case 36296:return EM;case 35678:case 36198:case 36298:case 36306:case 35682:return FM;case 35679:case 36299:case 36307:return qM;case 35680:case 36300:case 36308:case 36293:return DM;case 36289:case 36303:case 36311:case 36292:return OM}}function RM(J,Q){J.uniform1fv(this.addr,Q)}function VM(J,Q){let Z=i7(Q,this.size,2);J.uniform2fv(this.addr,Z)}function LM(J,Q){let Z=i7(Q,this.size,3);J.uniform3fv(this.addr,Z)}function BM(J,Q){let Z=i7(Q,this.size,4);J.uniform4fv(this.addr,Z)}function IM(J,Q){let Z=i7(Q,this.size,4);J.uniformMatrix2fv(this.addr,!1,Z)}function zM(J,Q){let Z=i7(Q,this.size,9);J.uniformMatrix3fv(this.addr,!1,Z)}function _M(J,Q){let Z=i7(Q,this.size,16);J.uniformMatrix4fv(this.addr,!1,Z)}function PM(J,Q){J.uniform1iv(this.addr,Q)}function AM(J,Q){J.uniform2iv(this.addr,Q)}function kM(J,Q){J.uniform3iv(this.addr,Q)}function CM(J,Q){J.uniform4iv(this.addr,Q)}function TM(J,Q){J.uniform1uiv(this.addr,Q)}function wM(J,Q){J.uniform2uiv(this.addr,Q)}function SM(J,Q){J.uniform3uiv(this.addr,Q)}function jM(J,Q){J.uniform4uiv(this.addr,Q)}function vM(J,Q,Z){let $=this.cache,W=Q.length,K=TK(Z,W);if(!nJ($,K))J.uniform1iv(this.addr,K),sJ($,K);let H;if(this.type===J.SAMPLER_2D_SHADOW)H=wK(mN);else H=gN;for(let X=0;X!==W;++X)Z.setTexture2D(Q[X]||H,K[X])}function fM(J,Q,Z){let $=this.cache,W=Q.length,K=TK(Z,W);if(!nJ($,K))J.uniform1iv(this.addr,K),sJ($,K);for(let H=0;H!==W;++H)Z.setTexture3D(Q[H]||uN,K[H])}function yM(J,Q,Z){let $=this.cache,W=Q.length,K=TK(Z,W);if(!nJ($,K))J.uniform1iv(this.addr,K),sJ($,K);let H;if(this.type===J.SAMPLER_CUBE_SHADOW)H=wK(lN);else H=cN;for(let X=0;X!==W;++X)Z.setTextureCube(Q[X]||H,K[X])}function bM(J,Q,Z){let $=this.cache,W=Q.length,K=TK(Z,W);if(!nJ($,K))J.uniform1iv(this.addr,K),sJ($,K);for(let H=0;H!==W;++H)Z.setTexture2DArray(Q[H]||dN,K[H])}function hM(J){switch(J){case 5126:return RM;case 35664:return VM;case 35665:return LM;case 35666:return BM;case 35674:return IM;case 35675:return zM;case 35676:return _M;case 5124:case 35670:return PM;case 35667:case 35671:return AM;case 35668:case 35672:return kM;case 35669:case 35673:return CM;case 5125:return TM;case 36294:return wM;case 36295:return SM;case 36296:return jM;case 35678:case 36198:case 36298:case 36306:case 35682:return vM;case 35679:case 36299:case 36307:return fM;case 35680:case 36300:case 36308:case 36293:return yM;case 36289:case 36303:case 36311:case 36292:return bM}}class nN{constructor(J,Q,Z){this.id=J,this.addr=Z,this.cache=[],this.type=Q.type,this.setValue=MM(Q.type)}}class sN{constructor(J,Q,Z){this.id=J,this.addr=Z,this.cache=[],this.type=Q.type,this.size=Q.size,this.setValue=hM(Q.type)}}class iN{constructor(J){this.id=J,this.seq=[],this.map={}}setValue(J,Q,Z){let $=this.seq;for(let W=0,K=$.length;W!==K;++W){let H=$[W];H.setValue(J,Q[H.id],Z)}}}var vY=/(\w+)(\])?(\[|\.)?/g;function zN(J,Q){J.seq.push(Q),J.map[Q.id]=Q}function xM(J,Q,Z){let $=J.name,W=$.length;vY.lastIndex=0;while(!0){let K=vY.exec($),H=vY.lastIndex,X=K[1],Y=K[2]==="]",U=K[3];if(Y)X=X|0;if(U===void 0||U==="["&&H+2===W){zN(Z,U===void 0?new nN(X,J,Q):new sN(X,J,Q));break}else{let G=Z.map[X];if(G===void 0)G=new iN(X),zN(Z,G);Z=G}}}class BZ{constructor(J,Q){this.seq=[],this.map={};let Z=J.getProgramParameter(Q,J.ACTIVE_UNIFORMS);for(let K=0;K<Z;++K){let H=J.getActiveUniform(Q,K),X=J.getUniformLocation(Q,H.name);xM(H,X,this)}let $=[],W=[];for(let K of this.seq)if(K.type===J.SAMPLER_2D_SHADOW||K.type===J.SAMPLER_CUBE_SHADOW||K.type===J.SAMPLER_2D_ARRAY_SHADOW)$.push(K);else W.push(K);if($.length>0)this.seq=$.concat(W)}setValue(J,Q,Z,$){let W=this.map[Q];if(W!==void 0)W.setValue(J,Z,$)}setOptional(J,Q,Z){let $=Q[Z];if($!==void 0)this.setValue(J,Z,$)}static upload(J,Q,Z,$){for(let W=0,K=Q.length;W!==K;++W){let H=Q[W],X=Z[H.id];if(X.needsUpdate!==!1)H.setValue(J,X.value,$)}}static seqWithValue(J,Q){let Z=[];for(let $=0,W=J.length;$!==W;++$){let K=J[$];if(K.id in Q)Z.push(K)}return Z}}function _N(J,Q,Z){let $=J.createShader(Q);return J.shaderSource($,Z),J.compileShader($),$}var pM=37297,gM=0;function mM(J,Q){let Z=J.split(`
`),$=[],W=Math.max(Q-6,0),K=Math.min(Q+6,Z.length);for(let H=W;H<K;H++){let X=H+1;$.push(`${X===Q?">":" "} ${X}: ${Z[H]}`)}return $.join(`
`)}var PN=new JJ;function lM(J){NJ._getMatrix(PN,NJ.workingColorSpace,J);let Q=`mat3( ${PN.elements.map((Z)=>Z.toFixed(4))} )`;switch(NJ.getTransfer(J)){case TW:return[Q,"LinearTransferOETF"];case zJ:return[Q,"sRGBTransferOETF"];default:return k0("WebGLProgram: Unsupported color space: ",J),[Q,"LinearTransferOETF"]}}function AN(J,Q,Z){let $=J.getShaderParameter(Q,J.COMPILE_STATUS),K=(J.getShaderInfoLog(Q)||"").trim();if($&&K==="")return"";let H=/ERROR: 0:(\d+)/.exec(K);if(H){let X=parseInt(H[1]);return Z.toUpperCase()+`

`+K+`

`+mM(J.getShaderSource(Q),X)}else return K}function dM(J,Q){let Z=lM(Q);return[`vec4 ${J}( vec4 value ) {`,`	return ${Z[1]}( vec4( ${Z[0]} * value.rgb, value.a ) );`,"}"].join(`
`)}var uM={[x$]:"Linear",[p$]:"Reinhard",[g$]:"Cineon",[m$]:"ACESFilmic",[d$]:"AgX",[u$]:"Neutral",[l$]:"Custom"};function cM(J,Q){let Z=uM[Q];if(Z===void 0)return k0("WebGLProgram: Unsupported toneMapping:",Q),"vec3 "+J+"( vec3 color ) { return LinearToneMapping( color ); }";return"vec3 "+J+"( vec3 color ) { return "+Z+"ToneMapping( color ); }"}var kK=new C;function nM(){NJ.getLuminanceCoefficients(kK);let J=kK.x.toFixed(4),Q=kK.y.toFixed(4),Z=kK.z.toFixed(4);return["float luminance( const in vec3 rgb ) {",`	const vec3 weights = vec3( ${J}, ${Q}, ${Z} );`,"\treturn dot( weights, rgb );","}"].join(`
`)}function sM(J){return[J.extensionClipCullDistance?"#extension GL_ANGLE_clip_cull_distance : require":"",J.extensionMultiDraw?"#extension GL_ANGLE_multi_draw : require":""].filter(LZ).join(`
`)}function iM(J){let Q=[];for(let Z in J){let $=J[Z];if($===!1)continue;Q.push("#define "+Z+" "+$)}return Q.join(`
`)}function oM(J,Q){let Z={},$=J.getProgramParameter(Q,J.ACTIVE_ATTRIBUTES);for(let W=0;W<$;W++){let K=J.getActiveAttrib(Q,W),H=K.name,X=1;if(K.type===J.FLOAT_MAT2)X=2;if(K.type===J.FLOAT_MAT3)X=3;if(K.type===J.FLOAT_MAT4)X=4;Z[H]={type:K.type,location:J.getAttribLocation(Q,H),locationSize:X}}return Z}function LZ(J){return J!==""}function kN(J,Q){let Z=Q.numSpotLightShadows+Q.numSpotLightMaps-Q.numSpotLightShadowsWithMaps;return J.replace(/NUM_SUN_LIGHTS/g,Q.numSunLights).replace(/NUM_DIR_LIGHTS/g,Q.numDirLights).replace(/NUM_SPOT_LIGHTS/g,Q.numSpotLights).replace(/NUM_SPOT_LIGHT_MAPS/g,Q.numSpotLightMaps).replace(/NUM_SPOT_LIGHT_COORDS/g,Z).replace(/NUM_RECT_AREA_LIGHTS/g,Q.numRectAreaLights).replace(/NUM_POINT_LIGHTS/g,Q.numPointLights).replace(/NUM_HEMI_LIGHTS/g,Q.numHemiLights).replace(/NUM_SUN_LIGHT_SHADOWS/g,Q.numSunLightShadows).replace(/NUM_DIR_LIGHT_SHADOWS/g,Q.numDirLightShadows).replace(/NUM_SPOT_LIGHT_SHADOWS_WITH_MAPS/g,Q.numSpotLightShadowsWithMaps).replace(/NUM_SPOT_LIGHT_SHADOWS/g,Q.numSpotLightShadows).replace(/NUM_POINT_LIGHT_SHADOWS/g,Q.numPointLightShadows).replace(/NUM_LIGHT_PROBE_GRIDS/g,Q.numLightProbeGrids)}function CN(J,Q){return J.replace(/NUM_CLIPPING_PLANES/g,Q.numClippingPlanes).replace(/UNION_CLIPPING_PLANES/g,Q.numClippingPlanes-Q.numClipIntersection)}var aM=/^[ \t]*#include +<([\w\d./]+)>/gm;function yY(J){return J.replace(aM,rM)}function rM(J,Q){let Z=YJ[Q];if(Z===void 0)throw Error("THREE.WebGLProgram: Can not resolve #include <"+Q+">");return yY(Z)}var tM=/#pragma unroll_loop_start\s+for\s*\(\s*int\s+i\s*=\s*(\d+)\s*;\s*i\s*<\s*(\d+)\s*;\s*i\s*\+\+\s*\)\s*{([\s\S]+?)}\s+#pragma unroll_loop_end/g;function TN(J){return J.replace(tM,eM)}function eM(J,Q,Z,$){let W="";for(let K=parseInt(Q);K<parseInt(Z);K++)W+=$.replace(/\[\s*i\s*\]/g,"[ "+K+" ]").replace(/UNROLLED_LOOP_INDEX/g,K);return W}function wN(J){let Q=`precision ${J.precision} float;
	precision ${J.precision} int;
	precision ${J.precision} sampler2D;
	precision ${J.precision} samplerCube;
	precision ${J.precision} sampler3D;
	precision ${J.precision} sampler2DArray;
	precision ${J.precision} sampler2DShadow;
	precision ${J.precision} samplerCubeShadow;
	precision ${J.precision} sampler2DArrayShadow;
	precision ${J.precision} isampler2D;
	precision ${J.precision} isampler3D;
	precision ${J.precision} isamplerCube;
	precision ${J.precision} isampler2DArray;
	precision ${J.precision} usampler2D;
	precision ${J.precision} usampler3D;
	precision ${J.precision} usamplerCube;
	precision ${J.precision} usampler2DArray;
	`;if(J.precision==="highp")Q+=`
#define HIGH_PRECISION`;else if(J.precision==="mediump")Q+=`
#define MEDIUM_PRECISION`;else if(J.precision==="lowp")Q+=`
#define LOW_PRECISION`;return Q}var JR={[z7]:"SHADOWMAP_TYPE_PCF",[x6]:"SHADOWMAP_TYPE_VSM"};function QR(J){return JR[J.shadowMapType]||"SHADOWMAP_TYPE_BASIC"}var ZR={[w8]:"ENVMAP_MODE_REFRACTION"};function $R(J){if(J.envMap===!1)return"ENVMAP_MODE_REFLECTION";return ZR[J.envMapMode]||"ENVMAP_MODE_REFLECTION"}var WR={[XX]:"ENVMAP_BLENDING_MULTIPLY",[YX]:"ENVMAP_BLENDING_MIX",[UX]:"ENVMAP_BLENDING_ADD"};function KR(J){if(J.envMap===!1)return"ENVMAP_BLENDING_NONE";return WR[J.combine]||"ENVMAP_BLENDING_NONE"}function HR(J,Q,Z,$){let W=J.getContext(),K=Z.defines,H=Z.vertexShader,X=Z.fragmentShader,Y=QR(Z),U=Z.envMapPMREM===!0?"ENVMAP_TYPE_PMREM":"ENVMAP_TYPE_CUBE",E=$R(Z),G=KR(Z),N=sM(Z),F=iM(K),q=W.createProgram(),R,O,D=Z.glslVersion?"#version "+Z.glslVersion+`
`:"";if(Z.isRawShaderMaterial){if(R=["#define SHADER_TYPE "+Z.shaderType,"#define SHADER_NAME "+Z.shaderName,F].filter(LZ).join(`
`),R.length>0)R+=`
`;if(O=["#define SHADER_TYPE "+Z.shaderType,"#define SHADER_NAME "+Z.shaderName,F].filter(LZ).join(`
`),O.length>0)O+=`
`}else R=[wN(Z),"#define SHADER_TYPE "+Z.shaderType,"#define SHADER_NAME "+Z.shaderName,F,Z.extensionClipCullDistance?"#define USE_CLIP_DISTANCE":"",Z.batching?"#define USE_BATCHING":"",Z.batchingColor?"#define USE_BATCHING_COLOR":"",Z.instancing?"#define USE_INSTANCING":"",Z.instancingColor?"#define USE_INSTANCING_COLOR":"",Z.instancingMorph?"#define USE_INSTANCING_MORPH":"",Z.useFog&&Z.fog?"#define USE_FOG":"",Z.useFog&&Z.fogExp2?"#define FOG_EXP2":"",Z.map?"#define USE_MAP":"",Z.envMap?"#define USE_ENVMAP":"",Z.envMap?"#define "+E:"",Z.lightMap?"#define USE_LIGHTMAP":"",Z.aoMap?"#define USE_AOMAP":"",Z.bumpMap?"#define USE_BUMPMAP":"",Z.normalMap?"#define USE_NORMALMAP":"",Z.normalMapObjectSpace?"#define USE_NORMALMAP_OBJECTSPACE":"",Z.normalMapTangentSpace?"#define USE_NORMALMAP_TANGENTSPACE":"",Z.displacementMap?"#define USE_DISPLACEMENTMAP":"",Z.emissiveMap?"#define USE_EMISSIVEMAP":"",Z.anisotropy?"#define USE_ANISOTROPY":"",Z.anisotropyMap?"#define USE_ANISOTROPYMAP":"",Z.clearcoatMap?"#define USE_CLEARCOATMAP":"",Z.clearcoatRoughnessMap?"#define USE_CLEARCOAT_ROUGHNESSMAP":"",Z.clearcoatNormalMap?"#define USE_CLEARCOAT_NORMALMAP":"",Z.diffuseRoughnessMap?"#define USE_DIFFUSE_ROUGHNESSMAP":"",Z.iridescenceMap?"#define USE_IRIDESCENCEMAP":"",Z.iridescenceThicknessMap?"#define USE_IRIDESCENCE_THICKNESSMAP":"",Z.specularMap?"#define USE_SPECULARMAP":"",Z.specularColorMap?"#define USE_SPECULAR_COLORMAP":"",Z.specularIntensityMap?"#define USE_SPECULAR_INTENSITYMAP":"",Z.roughnessMap?"#define USE_ROUGHNESSMAP":"",Z.metalnessMap?"#define USE_METALNESSMAP":"",Z.alphaMap?"#define USE_ALPHAMAP":"",Z.alphaHash?"#define USE_ALPHAHASH":"",Z.transmission?"#define USE_TRANSMISSION":"",Z.transmissionMap?"#define USE_TRANSMISSIONMAP":"",Z.thicknessMap?"#define USE_THICKNESSMAP":"",Z.sheenColorMap?"#define USE_SHEEN_COLORMAP":"",Z.sheenRoughnessMap?"#define USE_SHEEN_ROUGHNESSMAP":"",Z.mapUv?"#define MAP_UV "+Z.mapUv:"",Z.alphaMapUv?"#define ALPHAMAP_UV "+Z.alphaMapUv:"",Z.lightMapUv?"#define LIGHTMAP_UV "+Z.lightMapUv:"",Z.aoMapUv?"#define AOMAP_UV "+Z.aoMapUv:"",Z.emissiveMapUv?"#define EMISSIVEMAP_UV "+Z.emissiveMapUv:"",Z.bumpMapUv?"#define BUMPMAP_UV "+Z.bumpMapUv:"",Z.normalMapUv?"#define NORMALMAP_UV "+Z.normalMapUv:"",Z.displacementMapUv?"#define DISPLACEMENTMAP_UV "+Z.displacementMapUv:"",Z.metalnessMapUv?"#define METALNESSMAP_UV "+Z.metalnessMapUv:"",Z.roughnessMapUv?"#define ROUGHNESSMAP_UV "+Z.roughnessMapUv:"",Z.anisotropyMapUv?"#define ANISOTROPYMAP_UV "+Z.anisotropyMapUv:"",Z.clearcoatMapUv?"#define CLEARCOATMAP_UV "+Z.clearcoatMapUv:"",Z.clearcoatNormalMapUv?"#define CLEARCOAT_NORMALMAP_UV "+Z.clearcoatNormalMapUv:"",Z.clearcoatRoughnessMapUv?"#define CLEARCOAT_ROUGHNESSMAP_UV "+Z.clearcoatRoughnessMapUv:"",Z.diffuseRoughnessMapUv?"#define DIFFUSE_ROUGHNESSMAP_UV "+Z.diffuseRoughnessMapUv:"",Z.iridescenceMapUv?"#define IRIDESCENCEMAP_UV "+Z.iridescenceMapUv:"",Z.iridescenceThicknessMapUv?"#define IRIDESCENCE_THICKNESSMAP_UV "+Z.iridescenceThicknessMapUv:"",Z.sheenColorMapUv?"#define SHEEN_COLORMAP_UV "+Z.sheenColorMapUv:"",Z.sheenRoughnessMapUv?"#define SHEEN_ROUGHNESSMAP_UV "+Z.sheenRoughnessMapUv:"",Z.specularMapUv?"#define SPECULARMAP_UV "+Z.specularMapUv:"",Z.specularColorMapUv?"#define SPECULAR_COLORMAP_UV "+Z.specularColorMapUv:"",Z.specularIntensityMapUv?"#define SPECULAR_INTENSITYMAP_UV "+Z.specularIntensityMapUv:"",Z.transmissionMapUv?"#define TRANSMISSIONMAP_UV "+Z.transmissionMapUv:"",Z.thicknessMapUv?"#define THICKNESSMAP_UV "+Z.thicknessMapUv:"",Z.vertexTangents&&Z.flatShading===!1?"#define USE_TANGENT":"",Z.vertexNormals?"#define HAS_NORMAL":"",Z.vertexColors?"#define USE_COLOR":"",Z.vertexAlphas?"#define USE_COLOR_ALPHA":"",Z.vertexUv1s?"#define USE_UV1":"",Z.vertexUv2s?"#define USE_UV2":"",Z.vertexUv3s?"#define USE_UV3":"",Z.pointsUvs?"#define USE_POINTS_UV":"",Z.flatShading?"#define FLAT_SHADED":"",Z.skinning?"#define USE_SKINNING":"",Z.morphTargets?"#define USE_MORPHTARGETS":"",Z.morphNormals&&Z.flatShading===!1?"#define USE_MORPHNORMALS":"",Z.morphColors?"#define USE_MORPHCOLORS":"",Z.morphTargetsCount>0?"#define MORPHTARGETS_TEXTURE_STRIDE "+Z.morphTextureStride:"",Z.morphTargetsCount>0?"#define MORPHTARGETS_COUNT "+Z.morphTargetsCount:"",Z.doubleSided?"#define DOUBLE_SIDED":"",Z.flipSided?"#define FLIP_SIDED":"",Z.shadowMapEnabled?"#define USE_SHADOWMAP":"",Z.shadowMapEnabled?"#define "+Y:"",Z.sizeAttenuation?"#define USE_SIZEATTENUATION":"",Z.logarithmicDepthBuffer?"#define USE_LOGARITHMIC_DEPTH_BUFFER":"",Z.reversedDepthBuffer?"#define USE_REVERSED_DEPTH_BUFFER":"","uniform mat4 modelMatrix;","uniform mat4 modelViewMatrix;","uniform mat4 projectionMatrix;","uniform mat4 viewMatrix;","uniform mat3 normalMatrix;","uniform vec3 cameraPosition;","uniform bool isOrthographic;","#ifdef USE_INSTANCING","\tattribute mat4 instanceMatrix;","#endif","#ifdef USE_INSTANCING_COLOR","\tattribute vec3 instanceColor;","#endif","#ifdef USE_INSTANCING_MORPH","\tuniform sampler2D morphTexture;","#endif","attribute vec3 position;","attribute vec3 normal;","attribute vec2 uv;","#ifdef USE_UV1","\tattribute vec2 uv1;","#endif","#ifdef USE_UV2","\tattribute vec2 uv2;","#endif","#ifdef USE_UV3","\tattribute vec2 uv3;","#endif","#ifdef USE_TANGENT","\tattribute vec4 tangent;","#endif","#if defined( USE_COLOR_ALPHA )","\tattribute vec4 color;","#elif defined( USE_COLOR )","\tattribute vec3 color;","#endif","#ifdef USE_SKINNING","\tattribute vec4 skinIndex;","\tattribute vec4 skinWeight;","#endif",`
`].filter(LZ).join(`
`),O=[wN(Z),"#define SHADER_TYPE "+Z.shaderType,"#define SHADER_NAME "+Z.shaderName,F,Z.useFog&&Z.fog?"#define USE_FOG":"",Z.useFog&&Z.fogExp2?"#define FOG_EXP2":"",Z.alphaToCoverage?"#define ALPHA_TO_COVERAGE":"",Z.map?"#define USE_MAP":"",Z.matcap?"#define USE_MATCAP":"",Z.envMap?"#define USE_ENVMAP":"",Z.envMap?"#define "+U:"",Z.envMap?"#define "+E:"",Z.envMap?"#define "+G:"",Z.envMapPMREM?"#define ENVMAP_MAX_LOD "+Z.envMapMaxLod+".0":"",Z.envMapPMREM?"#define ENVMAP_SIZE "+Z.envMapSize+".0":"",Z.lightMap?"#define USE_LIGHTMAP":"",Z.aoMap?"#define USE_AOMAP":"",Z.bumpMap?"#define USE_BUMPMAP":"",Z.normalMap?"#define USE_NORMALMAP":"",Z.normalMapObjectSpace?"#define USE_NORMALMAP_OBJECTSPACE":"",Z.normalMapTangentSpace?"#define USE_NORMALMAP_TANGENTSPACE":"",Z.packedNormalMap?"#define USE_PACKED_NORMALMAP":"",Z.emissiveMap?"#define USE_EMISSIVEMAP":"",Z.anisotropy?"#define USE_ANISOTROPY":"",Z.anisotropyMap?"#define USE_ANISOTROPYMAP":"",Z.clearcoat?"#define USE_CLEARCOAT":"",Z.clearcoatMap?"#define USE_CLEARCOATMAP":"",Z.clearcoatRoughnessMap?"#define USE_CLEARCOAT_ROUGHNESSMAP":"",Z.clearcoatNormalMap?"#define USE_CLEARCOAT_NORMALMAP":"",Z.diffuseRoughness?"#define USE_DIFFUSE_ROUGHNESS":"",Z.diffuseRoughnessMap?"#define USE_DIFFUSE_ROUGHNESSMAP":"",Z.dispersion?"#define USE_DISPERSION":"",Z.retroreflection?"#define USE_RETROREFLECTION":"",Z.iridescence?"#define USE_IRIDESCENCE":"",Z.iridescenceMap?"#define USE_IRIDESCENCEMAP":"",Z.iridescenceThicknessMap?"#define USE_IRIDESCENCE_THICKNESSMAP":"",Z.specularMap?"#define USE_SPECULARMAP":"",Z.specularColorMap?"#define USE_SPECULAR_COLORMAP":"",Z.specularIntensityMap?"#define USE_SPECULAR_INTENSITYMAP":"",Z.roughnessMap?"#define USE_ROUGHNESSMAP":"",Z.metalnessMap?"#define USE_METALNESSMAP":"",Z.alphaMap?"#define USE_ALPHAMAP":"",Z.alphaTest?"#define USE_ALPHATEST":"",Z.alphaHash?"#define USE_ALPHAHASH":"",Z.sheen?"#define USE_SHEEN":"",Z.sheenColorMap?"#define USE_SHEEN_COLORMAP":"",Z.sheenRoughnessMap?"#define USE_SHEEN_ROUGHNESSMAP":"",Z.transmission?"#define USE_TRANSMISSION":"",Z.transmissionMap?"#define USE_TRANSMISSIONMAP":"",Z.thicknessMap?"#define USE_THICKNESSMAP":"",Z.vertexTangents&&Z.flatShading===!1?"#define USE_TANGENT":"",Z.vertexColors||Z.instancingColor?"#define USE_COLOR":"",Z.vertexAlphas||Z.batchingColor?"#define USE_COLOR_ALPHA":"",Z.vertexUv1s?"#define USE_UV1":"",Z.vertexUv2s?"#define USE_UV2":"",Z.vertexUv3s?"#define USE_UV3":"",Z.pointsUvs?"#define USE_POINTS_UV":"",Z.gradientMap?"#define USE_GRADIENTMAP":"",Z.flatShading?"#define FLAT_SHADED":"",Z.doubleSided?"#define DOUBLE_SIDED":"",Z.flipSided?"#define FLIP_SIDED":"",Z.shadowMapEnabled?"#define USE_SHADOWMAP":"",Z.shadowMapEnabled?"#define "+Y:"",Z.premultipliedAlpha?"#define PREMULTIPLIED_ALPHA":"",Z.decodeVideoTexture?"#define DECODE_VIDEO_TEXTURE":"",Z.decodeVideoTextureEmissive?"#define DECODE_VIDEO_TEXTURE_EMISSIVE":"",Z.logarithmicDepthBuffer?"#define USE_LOGARITHMIC_DEPTH_BUFFER":"",Z.reversedDepthBuffer?"#define USE_REVERSED_DEPTH_BUFFER":"","uniform mat4 viewMatrix;","uniform vec3 cameraPosition;","uniform bool isOrthographic;",Z.toneMapping!==k9?"#define TONE_MAPPING":"",Z.toneMapping!==k9?YJ.tonemapping_pars_fragment:"",Z.toneMapping!==k9?cM("toneMapping",Z.toneMapping):"",Z.dithering?"#define DITHERING":"",Z.opaque?"#define OPAQUE":"",YJ.colorspace_pars_fragment,dM("linearToOutputTexel",Z.outputColorSpace),nM(),Z.useDepthPacking?"#define DEPTH_PACKING "+Z.depthPacking:"",`
`].filter(LZ).join(`
`);if(H=yY(H),H=kN(H,Z),H=CN(H,Z),X=yY(X),X=kN(X,Z),X=CN(X,Z),H=TN(H),X=TN(X),Z.isRawShaderMaterial!==!0)D=`#version 300 es
`,R=[N,"#define attribute in","#define varying out","#define texture2D texture"].join(`
`)+`
`+R,O=["#define varying in",Z.glslVersion===J8?"":"layout(location = 0) out highp vec4 pc_fragColor;",Z.glslVersion===J8?"":"#define gl_FragColor pc_fragColor","#define gl_FragDepthEXT gl_FragDepth","#define texture2D texture","#define textureCube texture","#define texture2DProj textureProj","#define texture2DLodEXT textureLod","#define texture2DProjLodEXT textureProjLod","#define textureCubeLodEXT textureLod","#define texture2DGradEXT textureGrad","#define texture2DProjGradEXT textureProjGrad","#define textureCubeGradEXT textureGrad"].join(`
`)+`
`+O;let V=D+R+H,L=D+O+X,B=_N(W,W.VERTEX_SHADER,V),_=_N(W,W.FRAGMENT_SHADER,L);if(W.attachShader(q,B),W.attachShader(q,_),Z.index0AttributeName!==void 0)W.bindAttribLocation(q,0,Z.index0AttributeName);else if(Z.hasPositionAttribute===!0)W.bindAttribLocation(q,0,"position");W.linkProgram(q);function k(j){if(J.debug.checkShaderErrors){let S=W.getProgramInfoLog(q)||"",v=W.getShaderInfoLog(B)||"",f=W.getShaderInfoLog(_)||"",y=S.trim(),m=v.trim(),s=f.trim(),h=!0,e=!0;if(W.getProgramParameter(q,W.LINK_STATUS)===!1)if(h=!1,typeof J.debug.onShaderError==="function")J.debug.onShaderError(W,q,B,_);else{let c=AN(W,B,"vertex"),i=AN(W,_,"fragment");m0("WebGLProgram: Shader Error "+W.getError()+" - VALIDATE_STATUS "+W.getProgramParameter(q,W.VALIDATE_STATUS)+`

Material Name: `+j.name+`
Material Type: `+j.type+`

Program Info Log: `+y+`
`+c+`
`+i)}else if(y!=="")k0("WebGLProgram: Program Info Log:",y);else if(m===""||s==="")e=!1;if(e)j.diagnostics={runnable:h,programLog:y,vertexShader:{log:m,prefix:R},fragmentShader:{log:s,prefix:O}}}W.deleteShader(B),W.deleteShader(_),M=new BZ(W,q),I=oM(W,q)}let M;this.getUniforms=function(){if(M===void 0)k(this);return M};let I;this.getAttributes=function(){if(I===void 0)k(this);return I};let A=Z.rendererExtensionParallelShaderCompile===!1;return this.isReady=function(){if(A===!1)A=W.getProgramParameter(q,pM);return A},this.destroy=function(){$.releaseStatesOfProgram(this),W.deleteProgram(q),this.program=void 0},this.type=Z.shaderType,this.name=Z.shaderName,this.id=gM++,this.cacheKey=Q,this.usedTimes=1,this.program=q,this.vertexShader=B,this.fragmentShader=_,this}var XR=0;class oN{constructor(){this.shaderCache=new Map,this.materialCache=new Map}update(J,Q,Z){let $=this._getShaderCacheForMaterial(J);if($.has(Q)===!1)$.add(Q),Q.usedTimes++;if($.has(Z)===!1)$.add(Z),Z.usedTimes++;return this}remove(J){let Q=this.materialCache.get(J);for(let Z of Q)if(Z.usedTimes--,Z.usedTimes===0)this.shaderCache.delete(Z.code);return this.materialCache.delete(J),this}getVertexShaderStage(J){return this._getShaderStage(J.vertexShader)}getFragmentShaderStage(J){return this._getShaderStage(J.fragmentShader)}dispose(){this.shaderCache.clear(),this.materialCache.clear()}_getShaderCacheForMaterial(J){let Q=this.materialCache,Z=Q.get(J);if(Z===void 0)Z=new Set,Q.set(J,Z);return Z}_getShaderStage(J){let Q=this.shaderCache,Z=Q.get(J);if(Z===void 0)Z=new aN(J),Q.set(J,Z);return Z}}class aN{constructor(J){this.id=XR++,this.code=J,this.usedTimes=0}}function YR(J){return J===Q6||J===TQ||J===wQ}function UR(J,Q,Z,$,W,K){let H=new j7,X=new oN,Y=new Set,U=[],E=new Map,G=$.logarithmicDepthBuffer,N={MeshDepthMaterial:"depth",MeshDistanceMaterial:"distance",MeshNormalMaterial:"normal",MeshBasicMaterial:"basic",MeshLambertMaterial:"lambert",MeshPhongMaterial:"phong",MeshToonMaterial:"toon",MeshStandardMaterial:"physical",MeshPhysicalMaterial:"physical",MeshMatcapMaterial:"matcap",LineBasicMaterial:"basic",LineDashedMaterial:"dashed",PointsMaterial:"points",ShadowMaterial:"shadow",SpriteMaterial:"sprite"};function F(M){if(Y.add(M),M===0)return"uv";return`uv${M}`}function q(M,I,A,j,S,v){let f=j.fog,y=S.geometry,m=M.isMeshStandardMaterial||M.isMeshLambertMaterial||M.isMeshPhongMaterial?j.environment:null,s=M.isMeshStandardMaterial||M.isMeshLambertMaterial&&!M.envMap||M.isMeshPhongMaterial&&!M.envMap,h=Q.get(M.envMap||m,s),e=N[M.type],c=$.precision;if(M.precision!==null){if(c=$.getMaxPrecision(M.precision),c!==M.precision)k0("WebGLProgram.getParameters:",M.precision,"not supported, using",c,"instead.")}let i=y.morphAttributes.position||y.morphAttributes.normal||y.morphAttributes.color,G0=i!==void 0?i.length:0,U0=0;if(y.morphAttributes.position!==void 0)U0=1;if(y.morphAttributes.normal!==void 0)U0=2;if(y.morphAttributes.color!==void 0)U0=3;let o,$0,R0,p0;if(e){let _0=Z8[e];o=_0.vertexShader,$0=_0.fragmentShader}else{o=M.vertexShader,$0=M.fragmentShader;let _0=X.getVertexShaderStage(M),KJ=X.getFragmentShaderStage(M);X.update(M,_0,KJ),R0=_0.id,p0=KJ.id}let b0=J.getRenderTarget(),A0=J.state.buffers.depth.getReversed(),XJ=S.isInstancedMesh===!0,t0=S.isBatchedMesh===!0,c0=!!M.map,UJ=!!M.matcap,K0=!!h,N0=K0&&h.isPMREMTexture===!0,M0=!!M.aoMap,T0=!!M.lightMap,v0=!!M.bumpMap&&M.wireframe===!1,d0=!!M.normalMap,y0=!!M.displacementMap,o0=!!M.emissiveMap,$J=!!M.metalnessMap,OJ=!!M.roughnessMap,p=M.anisotropy>0,hJ=M.clearcoat>0,w0=M.diffuseRoughness>0,PJ=M.dispersion>0,V0=M.retroreflectivity>0,RJ=M.iridescence>0,s0=M.sheen>0,r0=M.transmission>0,TJ=p&&!!M.anisotropyMap,w=hJ&&!!M.clearcoatMap,z=hJ&&!!M.clearcoatNormalMap,l=hJ&&!!M.clearcoatRoughnessMap,X0=w0&&!!M.diffuseRoughnessMap,W0=RJ&&!!M.iridescenceMap,F0=RJ&&!!M.iridescenceThicknessMap,E0=s0&&!!M.sheenColorMap,t=s0&&!!M.sheenRoughnessMap,Q0=!!M.specularMap,b=!!M.specularColorMap,Y0=!!M.specularIntensityMap,T=r0&&!!M.transmissionMap,u=r0&&!!M.thicknessMap,a=!!M.gradientMap,H0=!!M.alphaMap,L0=M.alphaTest>0,z0=!!M.alphaHash,f0=!!M.extensions,O0=k9;if(M.toneMapped){if(b0===null||b0.isXRRenderTarget===!0)O0=J.toneMapping}let WJ=N0?h.isCompressedCubeTexture?h.image[0].mipmaps:h.mipmaps:null,g0={shaderID:e,shaderType:M.type,shaderName:M.name,vertexShader:o,fragmentShader:$0,defines:M.defines,customVertexShaderID:R0,customFragmentShaderID:p0,isRawShaderMaterial:M.isRawShaderMaterial===!0,glslVersion:M.glslVersion,precision:c,batching:t0,batchingColor:t0&&S._colorsTexture!==null,instancing:XJ,instancingColor:XJ&&S.instanceColor!==null,instancingMorph:XJ&&S.morphTexture!==null,outputColorSpace:b0===null?J.outputColorSpace:b0.isXRRenderTarget===!0?b0.texture.colorSpace:NJ.workingColorSpace,alphaToCoverage:!!M.alphaToCoverage,map:c0,matcap:UJ,envMap:K0,envMapMode:K0&&h.mapping,envMapPMREM:N0,envMapMaxLod:N0?WJ.length-1:null,envMapSize:N0?WJ[0].width:null,aoMap:M0,lightMap:T0,bumpMap:v0,normalMap:d0,displacementMap:y0,emissiveMap:o0,normalMapObjectSpace:d0&&M.normalMapType===VX,normalMapTangentSpace:d0&&M.normalMapType===CW,packedNormalMap:d0&&M.normalMapType===CW&&YR(M.normalMap.format),metalnessMap:$J,roughnessMap:OJ,anisotropy:p,anisotropyMap:TJ,clearcoat:hJ,clearcoatMap:w,clearcoatNormalMap:z,clearcoatRoughnessMap:l,diffuseRoughness:w0,diffuseRoughnessMap:X0,dispersion:PJ,retroreflection:V0,iridescence:RJ,iridescenceMap:W0,iridescenceThicknessMap:F0,sheen:s0,sheenColorMap:E0,sheenRoughnessMap:t,specularMap:Q0,specularColorMap:b,specularIntensityMap:Y0,transmission:r0,transmissionMap:T,thicknessMap:u,gradientMap:a,opaque:M.transparent===!1&&M.blending===_7&&M.alphaToCoverage===!1,alphaMap:H0,alphaTest:L0,alphaHash:z0,combine:M.combine,mapUv:c0&&F(M.map.channel),aoMapUv:M0&&F(M.aoMap.channel),lightMapUv:T0&&F(M.lightMap.channel),bumpMapUv:v0&&F(M.bumpMap.channel),normalMapUv:d0&&F(M.normalMap.channel),displacementMapUv:y0&&F(M.displacementMap.channel),emissiveMapUv:o0&&F(M.emissiveMap.channel),metalnessMapUv:$J&&F(M.metalnessMap.channel),roughnessMapUv:OJ&&F(M.roughnessMap.channel),anisotropyMapUv:TJ&&F(M.anisotropyMap.channel),clearcoatMapUv:w&&F(M.clearcoatMap.channel),clearcoatNormalMapUv:z&&F(M.clearcoatNormalMap.channel),clearcoatRoughnessMapUv:l&&F(M.clearcoatRoughnessMap.channel),diffuseRoughnessMapUv:X0&&F(M.diffuseRoughnessMap.channel),iridescenceMapUv:W0&&F(M.iridescenceMap.channel),iridescenceThicknessMapUv:F0&&F(M.iridescenceThicknessMap.channel),sheenColorMapUv:E0&&F(M.sheenColorMap.channel),sheenRoughnessMapUv:t&&F(M.sheenRoughnessMap.channel),specularMapUv:Q0&&F(M.specularMap.channel),specularColorMapUv:b&&F(M.specularColorMap.channel),specularIntensityMapUv:Y0&&F(M.specularIntensityMap.channel),transmissionMapUv:T&&F(M.transmissionMap.channel),thicknessMapUv:u&&F(M.thicknessMap.channel),alphaMapUv:H0&&F(M.alphaMap.channel),vertexTangents:!!y.attributes.tangent&&(d0||p),vertexNormals:!!y.attributes.normal,vertexColors:M.vertexColors,vertexAlphas:M.vertexColors===!0&&!!y.attributes.color&&y.attributes.color.itemSize===4,pointsUvs:S.isPoints===!0&&!!y.attributes.uv&&(c0||H0),fog:!!f,useFog:M.fog===!0,fogExp2:!!f&&f.isFogExp2,flatShading:M.wireframe===!1&&(M.flatShading===!0||y.attributes.normal===void 0&&d0===!1&&(M.isMeshLambertMaterial||M.isMeshPhongMaterial||M.isMeshStandardMaterial||M.isMeshPhysicalMaterial)),sizeAttenuation:M.sizeAttenuation===!0,logarithmicDepthBuffer:G,reversedDepthBuffer:A0,skinning:S.isSkinnedMesh===!0,hasPositionAttribute:y.attributes.position!==void 0,morphTargets:y.morphAttributes.position!==void 0,morphNormals:y.morphAttributes.normal!==void 0,morphColors:y.morphAttributes.color!==void 0,morphTargetsCount:G0,morphTextureStride:U0,numSunLights:I.sun.length,numDirLights:I.directional.length,numPointLights:I.point.length,numSpotLights:I.spot.length,numSpotLightMaps:I.spotLightMap.length,numRectAreaLights:I.rectArea.length,numHemiLights:I.hemi.length,numSunLightShadows:I.sunShadowMap.length,numDirLightShadows:I.directionalShadowMap.length,numPointLightShadows:I.pointShadowMap.length,numSpotLightShadows:I.spotShadowMap.length,numSpotLightShadowsWithMaps:I.numSpotLightShadowsWithMaps,numLightProbeGrids:v.filter((_0)=>_0.texture!==null).length,numClippingPlanes:K.numPlanes,numClipIntersection:K.numIntersection,dithering:M.dithering,shadowMapEnabled:J.shadowMap.enabled&&A.length>0,shadowMapType:J.shadowMap.type,toneMapping:O0,decodeVideoTexture:c0&&M.map.isVideoTexture===!0&&NJ.getTransfer(M.map.colorSpace)===zJ,decodeVideoTextureEmissive:o0&&M.emissiveMap.isVideoTexture===!0&&NJ.getTransfer(M.emissiveMap.colorSpace)===zJ,premultipliedAlpha:M.premultipliedAlpha,doubleSided:M.side===aJ,flipSided:M.side===eJ,useDepthPacking:M.depthPacking>=0,depthPacking:M.depthPacking||0,index0AttributeName:M.index0AttributeName,extensionClipCullDistance:f0&&M.extensions.clipCullDistance===!0&&Z.has("WEBGL_clip_cull_distance"),extensionMultiDraw:(f0&&M.extensions.multiDraw===!0||t0)&&Z.has("WEBGL_multi_draw"),rendererExtensionParallelShaderCompile:Z.has("KHR_parallel_shader_compile"),customProgramCacheKey:M.customProgramCacheKey()};return g0.vertexUv1s=Y.has(1),g0.vertexUv2s=Y.has(2),g0.vertexUv3s=Y.has(3),Y.clear(),g0}function R(M){let I=[];if(M.shaderID)I.push(M.shaderID);else I.push(M.customVertexShaderID),I.push(M.customFragmentShaderID);if(M.defines!==void 0)for(let A in M.defines)I.push(A),I.push(M.defines[A]);if(M.isRawShaderMaterial===!1)O(I,M),D(I,M);return I.push(M.customProgramCacheKey),I.join()}function O(M,I){M.push(I.precision),M.push(I.outputColorSpace),M.push(I.envMapMode),M.push(I.envMapPMREM),M.push(I.envMapMaxLod),M.push(I.envMapSize),M.push(I.mapUv),M.push(I.alphaMapUv),M.push(I.lightMapUv),M.push(I.aoMapUv),M.push(I.bumpMapUv),M.push(I.normalMapUv),M.push(I.displacementMapUv),M.push(I.emissiveMapUv),M.push(I.metalnessMapUv),M.push(I.roughnessMapUv),M.push(I.anisotropyMapUv),M.push(I.clearcoatMapUv),M.push(I.clearcoatNormalMapUv),M.push(I.clearcoatRoughnessMapUv),M.push(I.diffuseRoughnessMapUv),M.push(I.iridescenceMapUv),M.push(I.iridescenceThicknessMapUv),M.push(I.sheenColorMapUv),M.push(I.sheenRoughnessMapUv),M.push(I.specularMapUv),M.push(I.specularColorMapUv),M.push(I.specularIntensityMapUv),M.push(I.transmissionMapUv),M.push(I.thicknessMapUv),M.push(I.combine),M.push(I.fogExp2),M.push(I.sizeAttenuation),M.push(I.morphTargetsCount),M.push(I.numSunLights),M.push(I.numDirLights),M.push(I.numPointLights),M.push(I.numSpotLights),M.push(I.numSpotLightMaps),M.push(I.numHemiLights),M.push(I.numRectAreaLights),M.push(I.numSunLightShadows),M.push(I.numDirLightShadows),M.push(I.numPointLightShadows),M.push(I.numSpotLightShadows),M.push(I.numSpotLightShadowsWithMaps),M.push(I.numLightProbeGrids),M.push(I.shadowMapType),M.push(I.toneMapping),M.push(I.numClippingPlanes),M.push(I.numClipIntersection),M.push(I.depthPacking)}function D(M,I){if(H.disableAll(),I.instancing)H.enable(0);if(I.instancingColor)H.enable(1);if(I.instancingMorph)H.enable(2);if(I.matcap)H.enable(3);if(I.envMap)H.enable(4);if(I.normalMapObjectSpace)H.enable(5);if(I.normalMapTangentSpace)H.enable(6);if(I.clearcoat)H.enable(7);if(I.iridescence)H.enable(8);if(I.alphaTest)H.enable(9);if(I.vertexColors)H.enable(10);if(I.vertexAlphas)H.enable(11);if(I.vertexUv1s)H.enable(12);if(I.vertexUv2s)H.enable(13);if(I.vertexUv3s)H.enable(14);if(I.vertexTangents)H.enable(15);if(I.anisotropy)H.enable(16);if(I.alphaHash)H.enable(17);if(I.batching)H.enable(18);if(I.dispersion)H.enable(19);if(I.retroreflection)H.enable(24);if(I.diffuseRoughness)H.enable(25);if(I.batchingColor)H.enable(20);if(I.gradientMap)H.enable(21);if(I.packedNormalMap)H.enable(22);if(I.vertexNormals)H.enable(23);if(M.push(H.mask),H.disableAll(),I.fog)H.enable(0);if(I.useFog)H.enable(1);if(I.flatShading)H.enable(2);if(I.logarithmicDepthBuffer)H.enable(3);if(I.reversedDepthBuffer)H.enable(4);if(I.skinning)H.enable(5);if(I.morphTargets)H.enable(6);if(I.morphNormals)H.enable(7);if(I.morphColors)H.enable(8);if(I.premultipliedAlpha)H.enable(9);if(I.shadowMapEnabled)H.enable(10);if(I.doubleSided)H.enable(11);if(I.flipSided)H.enable(12);if(I.useDepthPacking)H.enable(13);if(I.dithering)H.enable(14);if(I.transmission)H.enable(15);if(I.sheen)H.enable(16);if(I.opaque)H.enable(17);if(I.pointsUvs)H.enable(18);if(I.decodeVideoTexture)H.enable(19);if(I.decodeVideoTextureEmissive)H.enable(20);if(I.alphaToCoverage)H.enable(21);if(I.numLightProbeGrids>0)H.enable(22);if(I.hasPositionAttribute)H.enable(23);M.push(H.mask)}function V(M){let I=N[M.type],A;if(I){let j=Z8[I];A=cX.clone(j.uniforms)}else A=M.uniforms;return A}function L(M,I){let A=E.get(I);if(A!==void 0)++A.usedTimes;else A=new HR(J,I,M,W),U.push(A),E.set(I,A);return A}function B(M){if(--M.usedTimes===0){let I=U.indexOf(M);U[I]=U[U.length-1],U.pop(),E.delete(M.cacheKey),M.destroy()}}function _(M){X.remove(M)}function k(){X.dispose()}return{getParameters:q,getProgramCacheKey:R,getUniforms:V,acquireProgram:L,releaseProgram:B,releaseShaderCache:_,programs:U,dispose:k}}function GR(){let J=new WeakMap;function Q(H){return J.has(H)}function Z(H){let X=J.get(H);if(X===void 0)X={},J.set(H,X);return X}function $(H){J.delete(H)}function W(H,X,Y){J.get(H)[X]=Y}function K(){J=new WeakMap}return{has:Q,get:Z,remove:$,update:W,dispose:K}}function NR(J,Q){if(J.groupOrder!==Q.groupOrder)return J.groupOrder-Q.groupOrder;else if(J.renderOrder!==Q.renderOrder)return J.renderOrder-Q.renderOrder;else if(J.material.id!==Q.material.id)return J.material.id-Q.material.id;else if(J.materialVariant!==Q.materialVariant)return J.materialVariant-Q.materialVariant;else if(J.z!==Q.z)return J.z-Q.z;else return J.id-Q.id}function SN(J,Q){if(J.groupOrder!==Q.groupOrder)return J.groupOrder-Q.groupOrder;else if(J.renderOrder!==Q.renderOrder)return J.renderOrder-Q.renderOrder;else if(J.z!==Q.z)return Q.z-J.z;else return J.id-Q.id}function jN(){let J=[],Q=0,Z=[],$=[],W=[];function K(){Q=0,Z.length=0,$.length=0,W.length=0}function H(N){let F=0;if(N.isInstancedMesh)F+=2;if(N.isSkinnedMesh)F+=1;return F}function X(N,F,q,R,O,D){let V=J[Q];if(V===void 0)V={id:N.id,object:N,geometry:F,material:q,materialVariant:H(N),groupOrder:R,renderOrder:N.renderOrder,z:O,group:D},J[Q]=V;else V.id=N.id,V.object=N,V.geometry=F,V.material=q,V.materialVariant=H(N),V.groupOrder=R,V.renderOrder=N.renderOrder,V.z=O,V.group=D;return Q++,V}function Y(N,F,q,R,O,D,V){if(V.reversedDepth===!0)O=-O;let L=X(N,F,q,R,O,D);if(q.transmission>0)$.push(L);else if(q.transparent===!0)W.push(L);else Z.push(L)}function U(N,F,q,R,O,D){let V=X(N,F,q,R,O,D);if(q.transmission>0)$.unshift(V);else if(q.transparent===!0)W.unshift(V);else Z.unshift(V)}function E(N,F){if(Z.length>1)Z.sort(N||NR);if($.length>1)$.sort(F||SN);if(W.length>1)W.sort(F||SN)}function G(){for(let N=Q,F=J.length;N<F;N++){let q=J[N];if(q.id===null)break;q.id=null,q.object=null,q.geometry=null,q.material=null,q.group=null}}return{opaque:Z,transmissive:$,transparent:W,init:K,push:Y,unshift:U,finish:G,sort:E}}function ER(){let J=new WeakMap;function Q($,W){let K=J.get($),H;if(K===void 0)H=new jN,J.set($,[H]);else if(W>=K.length)H=new jN,K.push(H);else H=K[W];return H}function Z(){J=new WeakMap}return{get:Q,dispose:Z}}function FR(){let J={};return{get:function(Q){if(J[Q.id]!==void 0)return J[Q.id];let Z;switch(Q.type){case"SunLight":case"DirectionalLight":Z={direction:new C,color:new S0};break;case"SpotLight":Z={position:new C,direction:new C,color:new S0,distance:0,coneCos:0,penumbraCos:0,decay:0};break;case"PointLight":Z={position:new C,color:new S0,distance:0,decay:0};break;case"HemisphereLight":Z={direction:new C,skyColor:new S0,groundColor:new S0};break;case"RectAreaLight":Z={color:new S0,position:new C,halfWidth:new C,halfHeight:new C};break}return J[Q.id]=Z,Z}}}function qR(){let J={};return{get:function(Q){if(J[Q.id]!==void 0)return J[Q.id];let Z;switch(Q.type){case"SunLight":case"DirectionalLight":Z={shadowIntensity:1,shadowBias:0,shadowNormalBias:0,shadowRadius:1,shadowMapSize:new J0};break;case"SpotLight":Z={shadowIntensity:1,shadowBias:0,shadowNormalBias:0,shadowRadius:1,shadowMapSize:new J0};break;case"PointLight":Z={shadowIntensity:1,shadowBias:0,shadowNormalBias:0,shadowRadius:1,shadowMapSize:new J0,shadowCameraNear:1,shadowCameraFar:1000};break}return J[Q.id]=Z,Z}}}var DR=0;function OR(J,Q){return(Q.castShadow?2:0)-(J.castShadow?2:0)+(Q.map?1:0)-(J.map?1:0)}function MR(J){let Q=new FR,Z=qR(),$={version:0,hash:{sunLength:-1,directionalLength:-1,pointLength:-1,spotLength:-1,rectAreaLength:-1,hemiLength:-1,numSunShadows:-1,numDirectionalShadows:-1,numPointShadows:-1,numSpotShadows:-1,numSpotMaps:-1},ambient:[0,0,0],sun:[],sunShadow:[],sunShadowMap:[],sunShadowMatrix:[],sunShadowCascade:[],directional:[],directionalShadow:[],directionalShadowMap:[],directionalShadowMatrix:[],spot:[],spotLightMap:[],spotShadow:[],spotShadowMap:[],spotLightMatrix:[],rectArea:[],rectAreaLTC1:null,rectAreaLTC2:null,point:[],pointShadow:[],pointShadowMap:[],pointShadowMatrix:[],hemi:[],numSpotLightShadowsWithMaps:0},W=new C,K=new u0,H=new u0;function X(U){let E=0,G=0,N=0,F=0,q=0,R=0,O=0,D=0,V=0,L=0,B=0,_=0,k=0,M=0,I=0,A=0;U.sort(OR);for(let S=0,v=U.length;S<v;S++){let f=U[S],y=f.color,m=f.intensity,s=f.distance,h=null;if(f.shadow&&f.shadow.map)if(f.shadow.map.texture.format===Q6)h=f.shadow.map.texture;else h=f.shadow.map.depthTexture||f.shadow.map.texture;if(f.isAmbientLight)E+=y.r*m,G+=y.g*m,N+=y.b*m;else if(f.isSunLight){let e=Q.get(f);if(e.color.copy(f.color).multiplyScalar(f.intensity),f.castShadow){let c=f.shadow,i=Z.get(f);i.shadowIntensity=c.intensity,i.shadowBias=c.bias,i.shadowNormalBias=c.normalBias,i.shadowRadius=c.radius,i.shadowMapSize.copy(c.mapSize).multiply(c.getFrameExtents()),$.sunShadow[q]=i,$.sunShadowMap[q]=h;let G0=c.getViewportCount();for(let U0=0;U0<G0;U0++)$.sunShadowMatrix[R+U0]=c.getMatrix(U0),$.sunShadowCascade[R+U0]=c._cascadeData[U0];R+=G0,q++}$.sun[F]=e,F++}else if(f.isDirectionalLight){let e=Q.get(f);if(e.color.copy(f.color).multiplyScalar(f.intensity),f.castShadow){let c=f.shadow,i=Z.get(f);i.shadowIntensity=c.intensity,i.shadowBias=c.bias,i.shadowNormalBias=c.normalBias,i.shadowRadius=c.radius,i.shadowMapSize=c.mapSize,$.directionalShadow[O]=i,$.directionalShadowMap[O]=h,$.directionalShadowMatrix[O]=f.shadow.matrix,_++}$.directional[O]=e,O++}else if(f.isSpotLight){let e=Q.get(f);e.position.setFromMatrixPosition(f.matrixWorld),e.color.copy(y).multiplyScalar(m),e.distance=s,e.coneCos=Math.cos(f.angle),e.penumbraCos=Math.cos(f.angle*(1-f.penumbra)),e.decay=f.decay,$.spot[V]=e;let c=f.shadow;if(f.map){if($.spotLightMap[I]=f.map,I++,c.updateMatrices(f),f.castShadow)A++}if($.spotLightMatrix[V]=c.matrix,f.castShadow){let i=Z.get(f);i.shadowIntensity=c.intensity,i.shadowBias=c.bias,i.shadowNormalBias=c.normalBias,i.shadowRadius=c.radius,i.shadowMapSize=c.mapSize,$.spotShadow[V]=i,$.spotShadowMap[V]=h,M++}V++}else if(f.isRectAreaLight){let e=Q.get(f);e.color.copy(y).multiplyScalar(m),e.halfWidth.set(f.width*0.5,0,0),e.halfHeight.set(0,f.height*0.5,0),$.rectArea[L]=e,L++}else if(f.isPointLight){let e=Q.get(f);if(e.color.copy(f.color).multiplyScalar(f.intensity),e.distance=f.distance,e.decay=f.decay,f.castShadow){let c=f.shadow,i=Z.get(f);i.shadowIntensity=c.intensity,i.shadowBias=c.bias,i.shadowNormalBias=c.normalBias,i.shadowRadius=c.radius,i.shadowMapSize=c.mapSize,i.shadowCameraNear=c.camera.near,i.shadowCameraFar=c.camera.far,$.pointShadow[D]=i,$.pointShadowMap[D]=h,$.pointShadowMatrix[D]=f.shadow.matrix,k++}$.point[D]=e,D++}else if(f.isHemisphereLight){let e=Q.get(f);e.skyColor.copy(f.color).multiplyScalar(m),e.groundColor.copy(f.groundColor).multiplyScalar(m),$.hemi[B]=e,B++}}if(L>0)if(J.has("OES_texture_float_linear")===!0)$.rectAreaLTC1=C0.LTC_FLOAT_1,$.rectAreaLTC2=C0.LTC_FLOAT_2;else $.rectAreaLTC1=C0.LTC_HALF_1,$.rectAreaLTC2=C0.LTC_HALF_2;$.ambient[0]=E,$.ambient[1]=G,$.ambient[2]=N;let j=$.hash;if(j.sunLength!==F||j.directionalLength!==O||j.pointLength!==D||j.spotLength!==V||j.rectAreaLength!==L||j.hemiLength!==B||j.numSunShadows!==q||j.numDirectionalShadows!==_||j.numPointShadows!==k||j.numSpotShadows!==M||j.numSpotMaps!==I)$.sun.length=F,$.directional.length=O,$.spot.length=V,$.rectArea.length=L,$.point.length=D,$.hemi.length=B,$.sunShadow.length=q,$.sunShadowMap.length=q,$.sunShadowMatrix.length=R,$.sunShadowCascade.length=R,$.directionalShadow.length=_,$.directionalShadowMap.length=_,$.directionalShadowMatrix.length=_,$.pointShadow.length=k,$.pointShadowMap.length=k,$.pointShadowMatrix.length=k,$.spotShadow.length=M,$.spotShadowMap.length=M,$.spotLightMatrix.length=M+I-A,$.spotLightMap.length=I,$.numSpotLightShadowsWithMaps=A,j.sunLength=F,j.directionalLength=O,j.pointLength=D,j.spotLength=V,j.rectAreaLength=L,j.hemiLength=B,j.numSunShadows=q,j.numDirectionalShadows=_,j.numPointShadows=k,j.numSpotShadows=M,j.numSpotMaps=I,$.version=DR++}function Y(U,E){let G=0,N=0,F=0,q=0,R=0,O=0,D=E.matrixWorldInverse;for(let V=0,L=U.length;V<L;V++){let B=U[V];if(B.isSunLight){let _=$.sun[G];_.direction.setFromMatrixPosition(B.matrixWorld),_.direction.transformDirection(D),G++}else if(B.isDirectionalLight){let _=$.directional[N];_.direction.setFromMatrixPosition(B.matrixWorld),W.setFromMatrixPosition(B.target.matrixWorld),_.direction.sub(W),_.direction.transformDirection(D),N++}else if(B.isSpotLight){let _=$.spot[q];_.position.setFromMatrixPosition(B.matrixWorld),_.position.applyMatrix4(D),_.direction.setFromMatrixPosition(B.matrixWorld),W.setFromMatrixPosition(B.target.matrixWorld),_.direction.sub(W),_.direction.transformDirection(D),q++}else if(B.isRectAreaLight){let _=$.rectArea[R];_.position.setFromMatrixPosition(B.matrixWorld),_.position.applyMatrix4(D),H.identity(),K.copy(B.matrixWorld),K.premultiply(D),H.extractRotation(K),_.halfWidth.set(B.width*0.5,0,0),_.halfHeight.set(0,B.height*0.5,0),_.halfWidth.applyMatrix4(H),_.halfHeight.applyMatrix4(H),R++}else if(B.isPointLight){let _=$.point[F];_.position.setFromMatrixPosition(B.matrixWorld),_.position.applyMatrix4(D),F++}else if(B.isHemisphereLight){let _=$.hemi[O];_.direction.setFromMatrixPosition(B.matrixWorld),_.direction.transformDirection(D),O++}}}return{setup:X,setupView:Y,state:$}}function vN(J){let Q=new MR(J),Z=[],$=[],W=[];function K(G){E.camera=G,Z.length=0,$.length=0,W.length=0}function H(G){if(G.isLightProbeGrid)W.push(G);else Z.push(G)}function X(G){$.push(G)}function Y(){Q.setup(Z),W.sort((G,N)=>G.priority-N.priority||G.id-N.id)}function U(G){Q.setupView(Z,G)}let E={lightsArray:Z,shadowsArray:$,lightProbeGridArray:W,camera:null,lights:Q,transmissionRenderTarget:{},textureUnits:0};return{init:K,state:E,setupLights:Y,setupLightsView:U,pushLight:H,pushShadow:X}}function RR(J){let Q=new WeakMap;function Z(W,K=0){let H=Q.get(W),X;if(H===void 0)X=new vN(J),Q.set(W,[X]);else if(K>=H.length)X=new vN(J),H.push(X);else X=H[K];return X}function $(){Q=new WeakMap}return{get:Z,dispose:$}}var VR=`void main() {
	gl_Position = vec4( position, 1.0 );
}`,LR=`uniform sampler2D shadow_pass;
uniform vec2 resolution;
uniform float radius;
void main() {
	const float samples = float( VSM_SAMPLES );
	float mean = 0.0;
	float squared_mean = 0.0;
	float uvStride = samples <= 1.0 ? 0.0 : 2.0 / ( samples - 1.0 );
	float uvStart = samples <= 1.0 ? 0.0 : - 1.0;
	for ( float i = 0.0; i < samples; i ++ ) {
		float uvOffset = uvStart + i * uvStride;
		#ifdef HORIZONTAL_PASS
			vec2 distribution = textureLod( shadow_pass, ( gl_FragCoord.xy + vec2( uvOffset, 0.0 ) * radius ) / resolution, 0.0 ).rg;
			mean += distribution.x;
			squared_mean += distribution.y * distribution.y + distribution.x * distribution.x;
		#else
			float depth = textureLod( shadow_pass, ( gl_FragCoord.xy + vec2( 0.0, uvOffset ) * radius ) / resolution, 0.0 ).r;
			mean += depth;
			squared_mean += depth * depth;
		#endif
	}
	mean = mean / samples;
	squared_mean = squared_mean / samples;
	float std_dev = sqrt( max( 0.0, squared_mean - mean * mean ) );
	gl_FragColor = vec4( mean, std_dev, 0.0, 1.0 );
}`,BR=[new C(1,0,0),new C(-1,0,0),new C(0,1,0),new C(0,-1,0),new C(0,0,1),new C(0,0,-1)],IR=[new C(0,-1,0),new C(0,-1,0),new C(0,0,1),new C(0,0,-1),new C(0,-1,0),new C(0,-1,0)],fN=new u0,VZ=new C,fY=new C;function zR(J,Q,Z){let $=new T8,W=new J0,K=new J0,H=new HJ,X=new YZ,Y=new UZ,U={},E=Z.maxTextureSize,G={[p6]:eJ,[eJ]:p6,[aJ]:aJ},N=new rJ({defines:{VSM_SAMPLES:8},uniforms:{shadow_pass:{value:null},resolution:{value:new J0},radius:{value:4}},vertexShader:VR,fragmentShader:LR}),F=N.clone();F.defines.HORIZONTAL_PASS=1;let q=new i0;q.setAttribute("position",new EJ(new Float32Array([-1,-1,0.5,3,-1,0.5,-1,3,0.5]),3));let R=new FJ(q,N),O=this;this.enabled=!1,this.autoUpdate=!0,this.needsUpdate=!1,this.type=z7;let D=this.type;this.render=function(k,M,I){if(O.enabled===!1)return;if(O.autoUpdate===!1&&O.needsUpdate===!1)return;if(k.length===0)return;if(this.type===vH)k0("WebGLShadowMap: PCFSoftShadowMap has been removed. Using PCFShadowMap instead."),this.type=z7;let A=J.getRenderTarget(),j=J.getActiveCubeFace(),S=J.getActiveMipmapLevel(),v=J.state;if(v.setBlending(b9),v.buffers.depth.getReversed()===!0)v.buffers.color.setClear(0,0,0,0);else v.buffers.color.setClear(1,1,1,1);v.buffers.depth.setTest(!0),v.setScissorTest(!1);let f=D!==this.type;if(f)M.traverse(function(y){if(y.material)if(Array.isArray(y.material))y.material.forEach((m)=>m.needsUpdate=!0);else y.material.needsUpdate=!0});for(let y=0,m=k.length;y<m;y++){let s=k[y],h=s.shadow;if(h===void 0){k0("WebGLShadowMap:",s,"has no shadow.");continue}if(h.autoUpdate===!1&&h.needsUpdate===!1)continue;W.copy(h.mapSize);let e=h.getFrameExtents();if(W.multiply(e),K.copy(h.mapSize),W.x>E||W.y>E){if(W.x>E)K.x=Math.floor(E/e.x),W.x=K.x*e.x,h.mapSize.x=K.x;if(W.y>E)K.y=Math.floor(E/e.y),W.y=K.y*e.y,h.mapSize.y=K.y}let c=J.state.buffers.depth.getReversed();if(h.camera._reversedDepth=c,h.map===null||f===!0){if(h.map!==null){if(h.map.depthTexture!==null)h.map.depthTexture.dispose(),h.map.depthTexture=null;h.map.dispose()}if(this.type===x6){if(s.isPointLight){k0("WebGLShadowMap: VSM shadow maps are not supported for PointLights. Use PCF or BasicShadowMap instead.");continue}h.map=new CJ(W.x,W.y,{format:Q6,type:D9,minFilter:dJ,magFilter:dJ,generateMipmaps:!1}),h.map.texture.name=s.name+".shadowMap",h.map.depthTexture=new Q8(W.x,W.y,C9),h.map.depthTexture.name=s.name+".shadowMapDepth",h.map.depthTexture.format=J6,h.map.depthTexture.compareFunction=null,h.map.depthTexture.minFilter=J9,h.map.depthTexture.magFilter=J9}else{if(s.isPointLight)h.map=new zZ(W.x),h.map.depthTexture=new lQ(W.x,e9);else h.map=new CJ(W.x,W.y),h.map.depthTexture=new Q8(W.x,W.y,e9);if(h.map.depthTexture.name=s.name+".shadowMap",h.map.depthTexture.format=J6,this.type===z7)h.map.depthTexture.compareFunction=c?wW:T7,h.map.depthTexture.minFilter=dJ,h.map.depthTexture.magFilter=dJ;else h.map.depthTexture.compareFunction=null,h.map.depthTexture.minFilter=J9,h.map.depthTexture.magFilter=J9}h.camera.updateProjectionMatrix()}if(h.map.isWebGLCubeRenderTarget!==!0&&(h.map.width!==W.x||h.map.height!==W.y))h.map.setSize(W.x,W.y);let i=h.map.isWebGLCubeRenderTarget?6:h.getViewportCount();if(s.isPointLight!==!0)h.updateMatrices(s,I);let G0=(h.camera.layers.mask&4294967294)!==0?h.camera.layers:I.layers;for(let U0=0;U0<i;U0++){let o=h.getCamera(U0);if(s.isPointLight){let{camera:$0,matrix:R0}=h,p0=s.distance||$0.far;if(p0!==$0.far)$0.far=p0,$0.updateProjectionMatrix();VZ.setFromMatrixPosition(s.matrixWorld),$0.position.copy(VZ),fY.copy($0.position),fY.add(BR[U0]),$0.up.copy(IR[U0]),$0.lookAt(fY),$0.updateMatrixWorld(),R0.makeTranslation(-VZ.x,-VZ.y,-VZ.z),fN.multiplyMatrices($0.projectionMatrix,$0.matrixWorldInverse),h._frustum.setFromProjectionMatrix(fN,$0.coordinateSystem,$0.reversedDepth)}if(h.map.isWebGLCubeRenderTarget)J.setRenderTarget(h.map,U0),J.clear();else{if(U0===0)J.setRenderTarget(h.map),J.clear();let $0=h.getViewport(U0);H.set(K.x*$0.x,K.y*$0.y,K.x*$0.z,K.y*$0.w),v.viewport(H)}$=h.getFrustum(U0),B(M,I,o,s,G0,this.type)}if(h.isPointLightShadow!==!0&&this.type===x6)V(h,I);h.needsUpdate=!1}D=this.type,O.needsUpdate=!1,J.setRenderTarget(A,j,S)};function V(k,M){let I=Q.update(R);if(N.defines.VSM_SAMPLES!==k.blurSamples)N.defines.VSM_SAMPLES=k.blurSamples,F.defines.VSM_SAMPLES=k.blurSamples,N.needsUpdate=!0,F.needsUpdate=!0;if(k.mapPass===null)k.mapPass=new CJ(W.x,W.y,{format:Q6,type:D9});else if(k.mapPass.width!==k.map.width||k.mapPass.height!==k.map.height)k.mapPass.setSize(k.map.width,k.map.height);N.uniforms.shadow_pass.value=k.map.depthTexture,N.uniforms.resolution.value.set(k.map.width,k.map.height),N.uniforms.radius.value=k.radius,J.setRenderTarget(k.mapPass),J.clear(),J.renderBufferDirect(M,null,I,N,R,null),F.uniforms.shadow_pass.value=k.mapPass.texture,F.uniforms.resolution.value.set(k.map.width,k.map.height),F.uniforms.radius.value=k.radius,J.setRenderTarget(k.map),J.clear(),J.renderBufferDirect(M,null,I,F,R,null)}function L(k,M,I,A){let j=null,S=I.isPointLight===!0?k.customDistanceMaterial:k.customDepthMaterial;if(S!==void 0)j=S;else if(j=I.isPointLight===!0?Y:X,J.localClippingEnabled&&M.clipShadows===!0&&Array.isArray(M.clippingPlanes)&&M.clippingPlanes.length!==0||M.displacementMap&&M.displacementScale!==0||M.alphaMap&&M.alphaTest>0||M.map&&M.alphaTest>0||M.alphaToCoverage===!0){let v=j.uuid,f=M.uuid,y=U[v];if(y===void 0)y={},U[v]=y;let m=y[f];if(m===void 0)m=j.clone(),y[f]=m,M.addEventListener("dispose",_);j=m}if(j.visible=M.visible,j.wireframe=M.wireframe,A===x6)j.side=M.shadowSide!==null?M.shadowSide:M.side;else j.side=M.shadowSide!==null?M.shadowSide:G[M.side];if(j.alphaMap=M.alphaMap,j.alphaTest=M.alphaToCoverage===!0?0.5:M.alphaTest,j.map=M.map,j.clipShadows=M.clipShadows,j.clippingPlanes=M.clippingPlanes,j.clipIntersection=M.clipIntersection,j.displacementMap=M.displacementMap,j.displacementScale=M.displacementScale,j.displacementBias=M.displacementBias,j.wireframeLinewidth=M.wireframeLinewidth,j.linewidth=M.linewidth,I.isPointLight===!0&&j.isMeshDistanceMaterial===!0){let v=J.properties.get(j);v.light=I}return j}function B(k,M,I,A,j,S){if(k.visible===!1)return;if(k.layers.test(j)&&(k.isMesh||k.isLine||k.isPoints)){if((k.castShadow||k.receiveShadow&&S===x6)&&(!k.frustumCulled||k.intersectsFrustum($))){k.modelViewMatrix.multiplyMatrices(I.matrixWorldInverse,k.matrixWorld);let y=Q.update(k),m=k.material;if(Array.isArray(m)){let s=y.groups;for(let h=0,e=s.length;h<e;h++){let c=s[h],i=m[c.materialIndex];if(i&&i.visible){let G0=L(k,i,A,S);k.onBeforeShadow(J,k,M,I,y,G0,c),J.renderBufferDirect(I,null,y,G0,k,c),k.onAfterShadow(J,k,M,I,y,G0,c)}}}else if(m.visible){let s=L(k,m,A,S);k.onBeforeShadow(J,k,M,I,y,s,null),J.renderBufferDirect(I,null,y,s,k,null),k.onAfterShadow(J,k,M,I,y,s,null)}}}let f=k.children;for(let y=0,m=f.length;y<m;y++)B(f[y],M,I,A,j,S)}function _(k){k.target.removeEventListener("dispose",_);for(let I in U){let A=U[I],j=k.target.uuid;if(j in A)A[j].dispose(),delete A[j]}}}function _R(J,Q){function Z(){let T=!1,u=new HJ,a=null,H0=new HJ(0,0,0,0);return{setMask:function(L0){if(a!==L0&&!T)J.colorMask(L0,L0,L0,L0),a=L0},setLocked:function(L0){T=L0},setClear:function(L0,z0,f0,O0,WJ){if(WJ===!0)L0*=O0,z0*=O0,f0*=O0;if(u.set(L0,z0,f0,O0),H0.equals(u)===!1)J.clearColor(L0,z0,f0,O0),H0.copy(u)},reset:function(){T=!1,a=null,H0.set(-1,0,0,0)}}}function $(){let T=!1,u=!1,a=null,H0=null,L0=null;return{setReversed:function(z0){if(u!==z0){let f0=Q.get("EXT_clip_control");if(z0)f0.clipControlEXT(f0.LOWER_LEFT_EXT,f0.ZERO_TO_ONE_EXT);else f0.clipControlEXT(f0.LOWER_LEFT_EXT,f0.NEGATIVE_ONE_TO_ONE_EXT);u=z0;let O0=L0;L0=null,this.setClear(O0)}},getReversed:function(){return u},setTest:function(z0){if(z0)A0(J.DEPTH_TEST);else XJ(J.DEPTH_TEST)},setMask:function(z0){if(a!==z0&&!T)J.depthMask(z0),a=z0},setFunc:function(z0){if(u)z0=aG[z0];if(H0!==z0){switch(z0){case JX:J.depthFunc(J.NEVER);break;case QX:J.depthFunc(J.ALWAYS);break;case ZX:J.depthFunc(J.LESS);break;case h$:J.depthFunc(J.LEQUAL);break;case $X:J.depthFunc(J.EQUAL);break;case WX:J.depthFunc(J.GEQUAL);break;case KX:J.depthFunc(J.GREATER);break;case HX:J.depthFunc(J.NOTEQUAL);break;default:J.depthFunc(J.LEQUAL)}H0=z0}},setLocked:function(z0){T=z0},setClear:function(z0){if(L0!==z0){if(L0=z0,u)z0=1-z0;J.clearDepth(z0)}},reset:function(){T=!1,a=null,H0=null,L0=null,u=!1}}}function W(){let T=!1,u=null,a=null,H0=null,L0=null,z0=null,f0=null,O0=null,WJ=null;return{setTest:function(g0){if(!T)if(g0)A0(J.STENCIL_TEST);else XJ(J.STENCIL_TEST)},setMask:function(g0){if(u!==g0&&!T)J.stencilMask(g0),u=g0},setFunc:function(g0,_0,KJ){if(a!==g0||H0!==_0||L0!==KJ)J.stencilFunc(g0,_0,KJ),a=g0,H0=_0,L0=KJ},setOp:function(g0,_0,KJ){if(z0!==g0||f0!==_0||O0!==KJ)J.stencilOp(g0,_0,KJ),z0=g0,f0=_0,O0=KJ},setLocked:function(g0){T=g0},setClear:function(g0){if(WJ!==g0)J.clearStencil(g0),WJ=g0},reset:function(){T=!1,u=null,a=null,H0=null,L0=null,z0=null,f0=null,O0=null,WJ=null}}}let K=new Z,H=new $,X=new W,Y={},U=new WeakMap,E={},G={},N={},F=new WeakMap,q=[],R=null,O=!1,D=null,V=null,L=null,B=null,_=null,k=null,M=null,I=new S0(0,0,0),A=0,j=!1,S=null,v=null,f=null,y=null,m=null,s=J.getParameter(J.MAX_COMBINED_TEXTURE_IMAGE_UNITS),h=!1,e=0,c=J.getParameter(J.VERSION);if(c.indexOf("WebGL")!==-1)e=parseFloat(/^WebGL (\d)/.exec(c)[1]),h=e>=1;else if(c.indexOf("OpenGL ES")!==-1)e=parseFloat(/^OpenGL ES (\d)/.exec(c)[1]),h=e>=2;let i=null,G0={},U0=J.getParameter(J.SCISSOR_BOX),o=J.getParameter(J.VIEWPORT),$0=new HJ().fromArray(U0),R0=new HJ().fromArray(o);function p0(T,u,a,H0){let L0=new Uint8Array(4),z0=J.createTexture();J.bindTexture(T,z0),J.texParameteri(T,J.TEXTURE_MIN_FILTER,J.NEAREST),J.texParameteri(T,J.TEXTURE_MAG_FILTER,J.NEAREST);for(let f0=0;f0<a;f0++)if(T===J.TEXTURE_3D||T===J.TEXTURE_2D_ARRAY)J.texImage3D(u,0,J.RGBA,1,1,H0,0,J.RGBA,J.UNSIGNED_BYTE,L0);else J.texImage2D(u+f0,0,J.RGBA,1,1,0,J.RGBA,J.UNSIGNED_BYTE,L0);return z0}let b0={};b0[J.TEXTURE_2D]=p0(J.TEXTURE_2D,J.TEXTURE_2D,1),b0[J.TEXTURE_CUBE_MAP]=p0(J.TEXTURE_CUBE_MAP,J.TEXTURE_CUBE_MAP_POSITIVE_X,6),b0[J.TEXTURE_2D_ARRAY]=p0(J.TEXTURE_2D_ARRAY,J.TEXTURE_2D_ARRAY,1,1),b0[J.TEXTURE_3D]=p0(J.TEXTURE_3D,J.TEXTURE_3D,1,1),K.setClear(0,0,0,1),H.setClear(1),X.setClear(0),A0(J.DEPTH_TEST),H.setFunc(h$),d0(!1),y0(v$),A0(J.CULL_FACE),T0(b9);function A0(T){if(E[T]!==!0)J.enable(T),E[T]=!0}function XJ(T){if(E[T]!==!1)J.disable(T),E[T]=!1}function t0(T,u){if(T===J.FRAMEBUFFER){if(N[J.DRAW_FRAMEBUFFER]===u&&N[J.READ_FRAMEBUFFER]===u)return!1;return J.bindFramebuffer(J.FRAMEBUFFER,u),N[J.DRAW_FRAMEBUFFER]=u,N[J.READ_FRAMEBUFFER]=u,!0}if(N[T]===u)return!1;return J.bindFramebuffer(T,u),N[T]=u,!0}function c0(T){if(T===J.FRAMEBUFFER)T=J.DRAW_FRAMEBUFFER;return N[T]||null}function UJ(T,u){let a=q,H0=!1;if(T){if(a=F.get(u),a===void 0)a=[],F.set(u,a);let L0=T.textures;if(a.length!==L0.length||a[0]!==J.COLOR_ATTACHMENT0){for(let z0=0,f0=L0.length;z0<f0;z0++)a[z0]=J.COLOR_ATTACHMENT0+z0;a.length=L0.length,H0=!0}}else if(a[0]!==J.BACK)a[0]=J.BACK,H0=!0;if(H0)J.drawBuffers(a)}function K0(T){if(R!==T)return J.useProgram(T),R=T,!0;return!1}let N0={[g6]:J.FUNC_ADD,[yH]:J.FUNC_SUBTRACT,[bH]:J.FUNC_REVERSE_SUBTRACT};N0[hH]=J.MIN,N0[xH]=J.MAX;let M0={[pH]:J.ZERO,[gH]:J.ONE,[mH]:J.SRC_COLOR,[dH]:J.SRC_ALPHA,[oH]:J.SRC_ALPHA_SATURATE,[sH]:J.DST_COLOR,[cH]:J.DST_ALPHA,[lH]:J.ONE_MINUS_SRC_COLOR,[uH]:J.ONE_MINUS_SRC_ALPHA,[iH]:J.ONE_MINUS_DST_COLOR,[nH]:J.ONE_MINUS_DST_ALPHA,[aH]:J.CONSTANT_COLOR,[rH]:J.ONE_MINUS_CONSTANT_COLOR,[tH]:J.CONSTANT_ALPHA,[eH]:J.ONE_MINUS_CONSTANT_ALPHA};function T0(T,u,a,H0,L0,z0,f0,O0,WJ,g0){if(T===b9){if(O===!0)XJ(J.BLEND),O=!1;return}if(O===!1)A0(J.BLEND),O=!0;if(T!==fH){if(T!==D||g0!==j){if(V!==g6||_!==g6)J.blendEquation(J.FUNC_ADD),V=g6,_=g6;if(g0)switch(T){case _7:J.blendFuncSeparate(J.ONE,J.ONE_MINUS_SRC_ALPHA,J.ONE,J.ONE_MINUS_SRC_ALPHA);break;case f$:J.blendFunc(J.ONE,J.ONE);break;case y$:J.blendFuncSeparate(J.ZERO,J.ONE_MINUS_SRC_COLOR,J.ZERO,J.ONE);break;case b$:J.blendFuncSeparate(J.DST_COLOR,J.ONE_MINUS_SRC_ALPHA,J.ZERO,J.ONE);break;default:m0("WebGLState: Invalid blending: ",T);break}else switch(T){case _7:J.blendFuncSeparate(J.SRC_ALPHA,J.ONE_MINUS_SRC_ALPHA,J.ONE,J.ONE_MINUS_SRC_ALPHA);break;case f$:J.blendFuncSeparate(J.SRC_ALPHA,J.ONE,J.ONE,J.ONE);break;case y$:m0("WebGLState: SubtractiveBlending requires material.premultipliedAlpha = true");break;case b$:m0("WebGLState: MultiplyBlending requires material.premultipliedAlpha = true");break;default:m0("WebGLState: Invalid blending: ",T);break}L=null,B=null,k=null,M=null,I.set(0,0,0),A=0,D=T,j=g0}return}if(L0=L0||u,z0=z0||a,f0=f0||H0,u!==V||L0!==_)J.blendEquationSeparate(N0[u],N0[L0]),V=u,_=L0;if(a!==L||H0!==B||z0!==k||f0!==M)J.blendFuncSeparate(M0[a],M0[H0],M0[z0],M0[f0]),L=a,B=H0,k=z0,M=f0;if(O0.equals(I)===!1||WJ!==A)J.blendColor(O0.r,O0.g,O0.b,WJ),I.copy(O0),A=WJ;D=T,j=!1}function v0(T,u){T.side===aJ?XJ(J.CULL_FACE):A0(J.CULL_FACE);let a=T.side===eJ;if(u)a=!a;d0(a),T.blending===_7&&T.transparent===!1?T0(b9):T0(T.blending,T.blendEquation,T.blendSrc,T.blendDst,T.blendEquationAlpha,T.blendSrcAlpha,T.blendDstAlpha,T.blendColor,T.blendAlpha,T.premultipliedAlpha),H.setFunc(T.depthFunc),H.setTest(T.depthTest),H.setMask(T.depthWrite),K.setMask(T.colorWrite);let H0=T.stencilWrite;if(X.setTest(H0),H0)X.setMask(T.stencilWriteMask),X.setFunc(T.stencilFunc,T.stencilRef,T.stencilFuncMask),X.setOp(T.stencilFail,T.stencilZFail,T.stencilZPass);$J(T.polygonOffset,T.polygonOffsetFactor,T.polygonOffsetUnits),T.alphaToCoverage===!0?A0(J.SAMPLE_ALPHA_TO_COVERAGE):XJ(J.SAMPLE_ALPHA_TO_COVERAGE)}function d0(T){if(S!==T){if(T)J.frontFace(J.CW);else J.frontFace(J.CCW);S=T}}function y0(T){if(T!==SH){if(A0(J.CULL_FACE),T!==v)if(T===v$)J.cullFace(J.BACK);else if(T===jH)J.cullFace(J.FRONT);else J.cullFace(J.FRONT_AND_BACK)}else XJ(J.CULL_FACE);v=T}function o0(T){if(T!==f){if(h)J.lineWidth(T);f=T}}function $J(T,u,a){if(T){if(A0(J.POLYGON_OFFSET_FILL),y!==u||m!==a){if(y=u,m=a,H.getReversed())u=-u,a=-a;J.polygonOffset(u,a)}}else XJ(J.POLYGON_OFFSET_FILL)}function OJ(T){if(T)A0(J.SCISSOR_TEST);else XJ(J.SCISSOR_TEST)}function p(T){if(T===void 0)T=J.TEXTURE0+s-1;if(i!==T)J.activeTexture(T),i=T}function hJ(T,u,a){if(a===void 0)if(i===null)a=J.TEXTURE0+s-1;else a=i;let H0=G0[a];if(H0===void 0)H0={type:void 0,texture:void 0},G0[a]=H0;if(H0.type!==T||H0.texture!==u){if(i!==a)J.activeTexture(a),i=a;J.bindTexture(T,u||b0[T]),H0.type=T,H0.texture=u}}function w0(){let T=G0[i];if(T!==void 0&&T.type!==void 0)J.bindTexture(T.type,null),T.type=void 0,T.texture=void 0}function PJ(){try{J.compressedTexImage2D(...arguments)}catch(T){m0("WebGLState:",T)}}function V0(){try{J.compressedTexImage3D(...arguments)}catch(T){m0("WebGLState:",T)}}function RJ(){try{J.texSubImage2D(...arguments)}catch(T){m0("WebGLState:",T)}}function s0(){try{J.texSubImage3D(...arguments)}catch(T){m0("WebGLState:",T)}}function r0(){try{J.compressedTexSubImage2D(...arguments)}catch(T){m0("WebGLState:",T)}}function TJ(){try{J.compressedTexSubImage3D(...arguments)}catch(T){m0("WebGLState:",T)}}function w(){try{J.texStorage2D(...arguments)}catch(T){m0("WebGLState:",T)}}function z(){try{J.texStorage3D(...arguments)}catch(T){m0("WebGLState:",T)}}function l(){try{J.texImage2D(...arguments)}catch(T){m0("WebGLState:",T)}}function X0(){try{J.texImage3D(...arguments)}catch(T){m0("WebGLState:",T)}}function W0(T){if(G[T]!==void 0)return G[T];else return J.getParameter(T)}function F0(T,u){if(G[T]!==u)J.pixelStorei(T,u),G[T]=u}function E0(T){if($0.equals(T)===!1)J.scissor(T.x,T.y,T.z,T.w),$0.copy(T)}function t(T){if(R0.equals(T)===!1)J.viewport(T.x,T.y,T.z,T.w),R0.copy(T)}function Q0(T,u){let a=U.get(u);if(a===void 0)a=new WeakMap,U.set(u,a);let H0=a.get(T);if(H0===void 0)H0=J.getUniformBlockIndex(u,T.name),J.uniformBlockBinding(u,H0,H0),a.set(T,H0)}function b(T,u,a){let L0=U.get(u).get(T);if(Y[L0]!==a)J.bindBufferBase(J.UNIFORM_BUFFER,L0,a),Y[L0]=a}function Y0(){J.disable(J.BLEND),J.disable(J.CULL_FACE),J.disable(J.DEPTH_TEST),J.disable(J.POLYGON_OFFSET_FILL),J.disable(J.SCISSOR_TEST),J.disable(J.STENCIL_TEST),J.disable(J.SAMPLE_ALPHA_TO_COVERAGE),J.blendEquation(J.FUNC_ADD),J.blendFunc(J.ONE,J.ZERO),J.blendFuncSeparate(J.ONE,J.ZERO,J.ONE,J.ZERO),J.blendColor(0,0,0,0),J.colorMask(!0,!0,!0,!0),J.clearColor(0,0,0,0),J.depthMask(!0),J.depthFunc(J.LESS),H.setReversed(!1),J.clearDepth(1),J.stencilMask(4294967295),J.stencilFunc(J.ALWAYS,0,4294967295),J.stencilOp(J.KEEP,J.KEEP,J.KEEP),J.clearStencil(0),J.cullFace(J.BACK),J.frontFace(J.CCW),J.polygonOffset(0,0),J.activeTexture(J.TEXTURE0),J.bindFramebuffer(J.FRAMEBUFFER,null),J.bindFramebuffer(J.DRAW_FRAMEBUFFER,null),J.bindFramebuffer(J.READ_FRAMEBUFFER,null),J.useProgram(null),J.lineWidth(1),J.scissor(0,0,J.canvas.width,J.canvas.height),J.viewport(0,0,J.canvas.width,J.canvas.height),J.pixelStorei(J.PACK_ALIGNMENT,4),J.pixelStorei(J.UNPACK_ALIGNMENT,4),J.pixelStorei(J.UNPACK_FLIP_Y_WEBGL,!1),J.pixelStorei(J.UNPACK_PREMULTIPLY_ALPHA_WEBGL,!1),J.pixelStorei(J.UNPACK_COLORSPACE_CONVERSION_WEBGL,J.BROWSER_DEFAULT_WEBGL),J.pixelStorei(J.PACK_ROW_LENGTH,0),J.pixelStorei(J.PACK_SKIP_PIXELS,0),J.pixelStorei(J.PACK_SKIP_ROWS,0),J.pixelStorei(J.UNPACK_ROW_LENGTH,0),J.pixelStorei(J.UNPACK_IMAGE_HEIGHT,0),J.pixelStorei(J.UNPACK_SKIP_PIXELS,0),J.pixelStorei(J.UNPACK_SKIP_ROWS,0),J.pixelStorei(J.UNPACK_SKIP_IMAGES,0),E={},G={},i=null,G0={},N={},Y={},F=new WeakMap,q=[],R=null,O=!1,D=null,V=null,L=null,B=null,_=null,k=null,M=null,I=new S0(0,0,0),A=0,j=!1,S=null,v=null,f=null,y=null,m=null,$0.set(0,0,J.canvas.width,J.canvas.height),R0.set(0,0,J.canvas.width,J.canvas.height),K.reset(),H.reset(),X.reset()}return{buffers:{color:K,depth:H,stencil:X},enable:A0,disable:XJ,bindFramebuffer:t0,getBoundFramebuffer:c0,drawBuffers:UJ,useProgram:K0,setBlending:T0,setMaterial:v0,setFlipSided:d0,setCullFace:y0,setLineWidth:o0,setPolygonOffset:$J,setScissorTest:OJ,activeTexture:p,bindTexture:hJ,unbindTexture:w0,compressedTexImage2D:PJ,compressedTexImage3D:V0,texImage2D:l,texImage3D:X0,pixelStorei:F0,getParameter:W0,updateUBOMapping:Q0,uniformBlockBinding:b,texStorage2D:w,texStorage3D:z,texSubImage2D:RJ,texSubImage3D:s0,compressedTexSubImage2D:r0,compressedTexSubImage3D:TJ,scissor:E0,viewport:t,reset:Y0}}function PR(J,Q,Z,$,W,K,H){let X=Q.has("WEBGL_multisampled_render_to_texture")?Q.get("WEBGL_multisampled_render_to_texture"):null,Y=typeof navigator>"u"?!1:/OculusBrowser/g.test(navigator.userAgent),U=new J0,E=new WeakMap,G=new Set,N,F=new WeakMap,q=new Set,R=new FinalizationRegistry((w)=>q.delete(w)),O=!1;try{O=typeof OffscreenCanvas<"u"&&new OffscreenCanvas(1,1).getContext("2d")!==null}catch(w){}function D(w,z){return O?new OffscreenCanvas(w,z):L7("canvas")}function V(w,z,l){let X0=1,W0=TJ(w);if(W0.width>l||W0.height>l)X0=l/Math.max(W0.width,W0.height);if(X0<1)if(typeof HTMLImageElement<"u"&&w instanceof HTMLImageElement||typeof HTMLCanvasElement<"u"&&w instanceof HTMLCanvasElement||typeof ImageBitmap<"u"&&w instanceof ImageBitmap||typeof VideoFrame<"u"&&w instanceof VideoFrame){let F0=Math.floor(X0*W0.width),E0=Math.floor(X0*W0.height);if(N===void 0)N=D(F0,E0);let t=z?D(F0,E0):N;return t.width=F0,t.height=E0,t.getContext("2d").drawImage(w,0,0,F0,E0),k0("WebGLRenderer: Texture has been resized from ("+W0.width+"x"+W0.height+") to ("+F0+"x"+E0+")."),t}else{if("data"in w)k0("WebGLRenderer: Image in DataTexture is too big ("+W0.width+"x"+W0.height+").");return w}return w}function L(w){if(w.type===C9&&(Q.has("OES_texture_float_linear")===!1||Q.has("EXT_color_buffer_float")===!1))return!1;return w.generateMipmaps}function B(w){J.generateMipmap(w)}function _(w){if(w.isWebGLCubeRenderTarget)return J.TEXTURE_CUBE_MAP;if(w.isWebGL3DRenderTarget)return J.TEXTURE_3D;if(w.isWebGLArrayRenderTarget||w.isCompressedArrayTexture)return J.TEXTURE_2D_ARRAY;return J.TEXTURE_2D}function k(w,z,l,X0,W0,F0=!1){if(w!==null){if(J[w]!==void 0)return J[w];k0("WebGLRenderer: Attempt to use non-existing WebGL internal format '"+w+"'")}let E0;if(X0){if(E0=Q.get("EXT_texture_norm16"),!E0)k0("WebGLRenderer: Unable to use normalized textures without EXT_texture_norm16 extension")}let t=z;if(z===J.RED){if(l===J.FLOAT)t=J.R32F;if(l===J.HALF_FLOAT)t=J.R16F;if(l===J.UNSIGNED_BYTE)t=J.R8;if(l===J.UNSIGNED_SHORT&&E0)t=E0.R16_EXT;if(l===J.SHORT&&E0)t=E0.R16_SNORM_EXT}if(z===J.RED_INTEGER){if(l===J.UNSIGNED_BYTE)t=J.R8UI;if(l===J.UNSIGNED_SHORT)t=J.R16UI;if(l===J.UNSIGNED_INT)t=J.R32UI;if(l===J.BYTE)t=J.R8I;if(l===J.SHORT)t=J.R16I;if(l===J.INT)t=J.R32I}if(z===J.RG){if(l===J.FLOAT)t=J.RG32F;if(l===J.HALF_FLOAT)t=J.RG16F;if(l===J.UNSIGNED_BYTE)t=J.RG8;if(l===J.UNSIGNED_SHORT&&E0)t=E0.RG16_EXT;if(l===J.SHORT&&E0)t=E0.RG16_SNORM_EXT}if(z===J.RG_INTEGER){if(l===J.UNSIGNED_BYTE)t=J.RG8UI;if(l===J.UNSIGNED_SHORT)t=J.RG16UI;if(l===J.UNSIGNED_INT)t=J.RG32UI;if(l===J.BYTE)t=J.RG8I;if(l===J.SHORT)t=J.RG16I;if(l===J.INT)t=J.RG32I}if(z===J.RGB_INTEGER){if(l===J.UNSIGNED_BYTE)t=J.RGB8UI;if(l===J.UNSIGNED_SHORT)t=J.RGB16UI;if(l===J.UNSIGNED_INT)t=J.RGB32UI;if(l===J.BYTE)t=J.RGB8I;if(l===J.SHORT)t=J.RGB16I;if(l===J.INT)t=J.RGB32I}if(z===J.RGBA_INTEGER){if(l===J.UNSIGNED_BYTE)t=J.RGBA8UI;if(l===J.UNSIGNED_SHORT)t=J.RGBA16UI;if(l===J.UNSIGNED_INT)t=J.RGBA32UI;if(l===J.BYTE)t=J.RGBA8I;if(l===J.SHORT)t=J.RGBA16I;if(l===J.INT)t=J.RGBA32I}if(z===J.RGB){if(l===J.UNSIGNED_SHORT&&E0)t=E0.RGB16_EXT;if(l===J.SHORT&&E0)t=E0.RGB16_SNORM_EXT;if(l===J.UNSIGNED_INT_5_9_9_9_REV)t=J.RGB9_E5;if(l===J.UNSIGNED_INT_10F_11F_11F_REV)t=J.R11F_G11F_B10F}if(z===J.RGBA){let Q0=F0?TW:NJ.getTransfer(W0);if(l===J.FLOAT)t=J.RGBA32F;if(l===J.HALF_FLOAT)t=J.RGBA16F;if(l===J.UNSIGNED_BYTE)t=Q0===zJ?J.SRGB8_ALPHA8:J.RGBA8;if(l===J.UNSIGNED_SHORT&&E0)t=E0.RGBA16_EXT;if(l===J.SHORT&&E0)t=E0.RGBA16_SNORM_EXT;if(l===J.UNSIGNED_SHORT_4_4_4_4)t=J.RGBA4;if(l===J.UNSIGNED_SHORT_5_5_5_1)t=J.RGB5_A1}if(t===J.R16F||t===J.R32F||t===J.RG16F||t===J.RG32F||t===J.RGBA16F||t===J.RGBA32F)Q.get("EXT_color_buffer_float");return t}function M(w,z){let l;if(w){if(z===null||z===e9||z===e8)l=J.DEPTH24_STENCIL8;else if(z===C9)l=J.DEPTH32F_STENCIL8;else if(z===k7)l=J.DEPTH24_STENCIL8,k0("DepthTexture: 16 bit depth attachment is not supported with stencil. Using 24-bit attachment.")}else if(z===null||z===e9||z===e8)l=J.DEPTH_COMPONENT24;else if(z===C9)l=J.DEPTH_COMPONENT32F;else if(z===k7)l=J.DEPTH_COMPONENT16;return l}function I(w,z){if(L(w)===!0||w.isFramebufferTexture&&w.minFilter!==J9&&w.minFilter!==dJ)return Math.log2(Math.max(z.width,z.height))+1;else if(w.mipmaps.length>0)return w.mipmaps.length;else if(w.isCompressedTexture&&Array.isArray(w.image))return z.mipmaps.length;else return 1}function A(w){let z=new WeakRef(w);$.get(w).__ref=z,q.add(z),R.register(w,z,z)}function j(w){let z=$.get(w).__ref;if(z===void 0)return;q.delete(z),R.unregister(z)}function S(w){f(w.target)}function v(w){y(w.target)}function f(w){if(w.removeEventListener("dispose",S),j(w),s(w),w.isVideoTexture)E.delete(w);if(w.isHTMLTexture)G.delete(w)}function y(w){w.removeEventListener("dispose",v),j(w),e(w)}function m(){for(let w of q){let z=w.deref();if(z===void 0)continue;if(z.isRenderTarget===!0)y(z);else f(z)}q.clear(),G.clear()}function s(w){let z=$.get(w);if(z.__webglInit===void 0)return;let l=w.source,X0=F.get(l);if(X0){let W0=X0[z.__cacheKey];if(W0.usedTimes--,W0.usedTimes===0)h(w);if(Object.keys(X0).length===0)F.delete(l)}$.remove(w)}function h(w){let z=$.get(w);J.deleteTexture(z.__webglTexture);let l=w.source,X0=F.get(l);delete X0[z.__cacheKey],H.memory.textures--}function e(w){let z=$.get(w);if(z.__depthDisposeCallback)z.__depthDisposeCallback();let l=w.depthTexture;if(l&&l.renderTarget===w)f(l);if(w.isWebGLCubeRenderTarget)for(let W0=0;W0<6;W0++){if(Array.isArray(z.__webglFramebuffer[W0]))for(let F0=0;F0<z.__webglFramebuffer[W0].length;F0++)J.deleteFramebuffer(z.__webglFramebuffer[W0][F0]);else J.deleteFramebuffer(z.__webglFramebuffer[W0]);if(z.__webglDepthbuffer)J.deleteRenderbuffer(z.__webglDepthbuffer[W0])}else{if(Array.isArray(z.__webglFramebuffer))for(let W0=0;W0<z.__webglFramebuffer.length;W0++)J.deleteFramebuffer(z.__webglFramebuffer[W0]);else J.deleteFramebuffer(z.__webglFramebuffer);if(z.__webglDepthbuffer)J.deleteRenderbuffer(z.__webglDepthbuffer);if(z.__webglMultisampledFramebuffer)J.deleteFramebuffer(z.__webglMultisampledFramebuffer);if(z.__webglColorRenderbuffer){for(let W0=0;W0<z.__webglColorRenderbuffer.length;W0++)if(z.__webglColorRenderbuffer[W0])J.deleteRenderbuffer(z.__webglColorRenderbuffer[W0])}if(z.__webglDepthRenderbuffer)J.deleteRenderbuffer(z.__webglDepthRenderbuffer)}let X0=w.textures;for(let W0=0,F0=X0.length;W0<F0;W0++){let E0=$.get(X0[W0]);if(E0.__webglTexture)J.deleteTexture(E0.__webglTexture),H.memory.textures--;$.remove(X0[W0])}$.remove(w)}let c=0;function i(){c=0}function G0(){return c}function U0(w){c=w}function o(){let w=c;if(w>=W.maxTextures)k0("WebGLTextures: Trying to use "+(w+1)+" texture units while this GPU supports only "+W.maxTextures);return c+=1,w}function $0(w){let z=[];return z.push(w.wrapS),z.push(w.wrapT),z.push(w.wrapR||0),z.push(w.magFilter),z.push(w.minFilter),z.push(w.anisotropy),z.push(w.internalFormat),z.push(w.format),z.push(w.type),z.push(w.generateMipmaps),z.push(w.mipmapsAutoUpdate),z.push(w.premultiplyAlpha),z.push(w.flipY),z.push(w.unpackAlignment),z.push(w.colorSpace),z.join()}function R0(w,z){let l=$.get(w);if(w.isVideoTexture)s0(w);if(w.isRenderTargetTexture===!1&&w.isExternalTexture!==!0&&w.version>0&&l.__version!==w.version){let X0=w.image;if(X0===null)k0("WebGLRenderer: Texture marked for update but no image data found.");else if(X0.complete===!1)k0("WebGLRenderer: Texture marked for update but image is incomplete");else{T0(l,w,z);return}}else if(w.isExternalTexture)l.__webglTexture=w.sourceTexture?w.sourceTexture:null;Z.bindTexture(J.TEXTURE_2D,l.__webglTexture,J.TEXTURE0+z)}function p0(w,z){let l=$.get(w);if(w.isRenderTargetTexture===!1&&w.version>0&&l.__version!==w.version){T0(l,w,z);return}else if(w.isExternalTexture)l.__webglTexture=w.sourceTexture?w.sourceTexture:null;Z.bindTexture(J.TEXTURE_2D_ARRAY,l.__webglTexture,J.TEXTURE0+z)}function b0(w,z){let l=$.get(w);if(w.isRenderTargetTexture===!1&&w.version>0&&l.__version!==w.version){T0(l,w,z);return}Z.bindTexture(J.TEXTURE_3D,l.__webglTexture,J.TEXTURE0+z)}function A0(w,z){let l=$.get(w);if(w.version>0&&l.__version!==w.version){v0(l,w,z);return}Z.bindTexture(J.TEXTURE_CUBE_MAP,l.__webglTexture,J.TEXTURE0+z)}let XJ={[GX]:J.REPEAT,[IQ]:J.CLAMP_TO_EDGE,[NX]:J.MIRRORED_REPEAT},t0={[J9]:J.NEAREST,[zQ]:J.NEAREST_MIPMAP_NEAREST,[c$]:J.NEAREST_MIPMAP_LINEAR,[dJ]:J.LINEAR,[EX]:J.LINEAR_MIPMAP_NEAREST,[m6]:J.LINEAR_MIPMAP_LINEAR},c0={[LX]:J.NEVER,[SW]:J.ALWAYS,[BX]:J.LESS,[T7]:J.LEQUAL,[IX]:J.EQUAL,[wW]:J.GEQUAL,[zX]:J.GREATER,[_X]:J.NOTEQUAL};function UJ(w,z){let{magFilter:l,minFilter:X0}=z;if(z.type===C9&&z.format!==J6&&z.format!==q8&&Q.has("OES_texture_float_linear")===!1){if(l!==J9||X0!==J9&&X0!==zQ)tJ("WebGLRenderer: Unable to use linear filtering with floating point textures. OES_texture_float_linear not supported on this device. Falling back to nearest filtering.");l=J9,X0=X0!==J9&&X0!==dJ&&z.mipmaps.length>0?zQ:J9}if(J.texParameteri(w,J.TEXTURE_WRAP_S,XJ[z.wrapS]),J.texParameteri(w,J.TEXTURE_WRAP_T,XJ[z.wrapT]),w===J.TEXTURE_3D||w===J.TEXTURE_2D_ARRAY)J.texParameteri(w,J.TEXTURE_WRAP_R,XJ[z.wrapR]);if(J.texParameteri(w,J.TEXTURE_MAG_FILTER,t0[l]),J.texParameteri(w,J.TEXTURE_MIN_FILTER,t0[X0]),z.compareFunction)J.texParameteri(w,J.TEXTURE_COMPARE_MODE,J.COMPARE_REF_TO_TEXTURE),J.texParameteri(w,J.TEXTURE_COMPARE_FUNC,c0[z.compareFunction]);if(Q.has("EXT_texture_filter_anisotropic")===!0){if(z.magFilter===J9)return;if(z.minFilter!==c$&&z.minFilter!==m6)return;if(z.type===C9&&Q.has("OES_texture_float_linear")===!1)return;if(z.anisotropy>1||$.get(z).__currentAnisotropy){let W0=Q.get("EXT_texture_filter_anisotropic");J.texParameterf(w,W0.TEXTURE_MAX_ANISOTROPY_EXT,Math.min(z.anisotropy,W.getMaxAnisotropy())),$.get(z).__currentAnisotropy=z.anisotropy}}}function K0(w,z){let l=!1;if(w.__webglInit===void 0)w.__webglInit=!0,z.addEventListener("dispose",S),A(z);let X0=z.source,W0=F.get(X0);if(W0===void 0)W0={},F.set(X0,W0);let F0=$0(z);if(F0!==w.__cacheKey){if(W0[F0]===void 0)W0[F0]={texture:J.createTexture(),usedTimes:0},H.memory.textures++,l=!0;W0[F0].usedTimes++;let E0=W0[w.__cacheKey];if(E0!==void 0){if(W0[w.__cacheKey].usedTimes--,E0.usedTimes===0)h(z)}w.__cacheKey=F0,w.__webglTexture=W0[F0].texture}return l}function N0(w,z,l){return Math.floor(Math.floor(w/l)/z)}function M0(w,z,l,X0){let F0=w.updateRanges;if(F0.length===0)Z.texSubImage2D(J.TEXTURE_2D,0,0,0,z.width,z.height,l,X0,z.data);else{F0.sort((Y0,T)=>Y0.start-T.start);let E0=0;for(let Y0=1;Y0<F0.length;Y0++){let T=F0[E0],u=F0[Y0],a=T.start+T.count,H0=N0(u.start,z.width,4),L0=N0(T.start,z.width,4);if(u.start<=a+1&&H0===L0&&N0(u.start+u.count-1,z.width,4)===H0)T.count=Math.max(T.count,u.start+u.count-T.start);else++E0,F0[E0]=u}F0.length=E0+1;let t=Z.getParameter(J.UNPACK_ROW_LENGTH),Q0=Z.getParameter(J.UNPACK_SKIP_PIXELS),b=Z.getParameter(J.UNPACK_SKIP_ROWS);Z.pixelStorei(J.UNPACK_ROW_LENGTH,z.width);for(let Y0=0,T=F0.length;Y0<T;Y0++){let u=F0[Y0],a=Math.floor(u.start/4),H0=Math.ceil(u.count/4),L0=a%z.width,z0=Math.floor(a/z.width),f0=H0,O0=1;Z.pixelStorei(J.UNPACK_SKIP_PIXELS,L0),Z.pixelStorei(J.UNPACK_SKIP_ROWS,z0),Z.texSubImage2D(J.TEXTURE_2D,0,L0,z0,f0,1,l,X0,z.data)}w.clearUpdateRanges(),Z.pixelStorei(J.UNPACK_ROW_LENGTH,t),Z.pixelStorei(J.UNPACK_SKIP_PIXELS,Q0),Z.pixelStorei(J.UNPACK_SKIP_ROWS,b)}}function T0(w,z,l){let X0=J.TEXTURE_2D;if(z.isDataArrayTexture||z.isCompressedArrayTexture)X0=J.TEXTURE_2D_ARRAY;if(z.isData3DTexture)X0=J.TEXTURE_3D;let W0=K0(w,z),F0=z.source;Z.bindTexture(X0,w.__webglTexture,J.TEXTURE0+l);let E0=$.get(F0);if(F0.version!==E0.__version||W0===!0){if(Z.activeTexture(J.TEXTURE0+l),(typeof ImageBitmap<"u"&&z.image instanceof ImageBitmap)===!1){let O0=NJ.getPrimaries(NJ.workingColorSpace),WJ=z.colorSpace===p9?null:NJ.getPrimaries(z.colorSpace),g0=z.colorSpace===p9||O0===WJ?J.NONE:J.BROWSER_DEFAULT_WEBGL;Z.pixelStorei(J.UNPACK_FLIP_Y_WEBGL,z.flipY),Z.pixelStorei(J.UNPACK_PREMULTIPLY_ALPHA_WEBGL,z.premultiplyAlpha),Z.pixelStorei(J.UNPACK_COLORSPACE_CONVERSION_WEBGL,g0)}Z.pixelStorei(J.UNPACK_ALIGNMENT,z.unpackAlignment);let Q0=V(z.image,!1,W.maxTextureSize);Q0=r0(z,Q0);let b=K.convert(z.format,z.colorSpace),Y0=K.convert(z.type),T=k(z.internalFormat,b,Y0,z.normalized,z.colorSpace,z.isVideoTexture);UJ(X0,z);let u,a=z.mipmaps,H0=z.isVideoTexture!==!0,L0=E0.__version===void 0||W0===!0,z0=F0.dataReady,f0=I(z,Q0);if(z.isDepthTexture){if(T=M(z.format===q8,z.type),L0)if(H0)Z.texStorage2D(J.TEXTURE_2D,1,T,Q0.width,Q0.height);else Z.texImage2D(J.TEXTURE_2D,0,T,Q0.width,Q0.height,0,b,Y0,null)}else if(z.isDataTexture)if(a.length>0){if(H0&&L0)Z.texStorage2D(J.TEXTURE_2D,f0,T,a[0].width,a[0].height);for(let O0=0,WJ=a.length;O0<WJ;O0++)if(u=a[O0],H0){if(z0)Z.texSubImage2D(J.TEXTURE_2D,O0,0,0,u.width,u.height,b,Y0,u.data)}else Z.texImage2D(J.TEXTURE_2D,O0,T,u.width,u.height,0,b,Y0,u.data);z.generateMipmaps=!1}else if(H0){if(L0)Z.texStorage2D(J.TEXTURE_2D,f0,T,Q0.width,Q0.height);if(z0)M0(z,Q0,b,Y0)}else Z.texImage2D(J.TEXTURE_2D,0,T,Q0.width,Q0.height,0,b,Y0,Q0.data);else if(z.isCompressedTexture)if(z.isCompressedArrayTexture){if(H0&&L0)Z.texStorage3D(J.TEXTURE_2D_ARRAY,f0,T,a[0].width,a[0].height,Q0.depth);for(let O0=0,WJ=a.length;O0<WJ;O0++)if(u=a[O0],z.format!==x9)if(b!==null)if(H0){if(z0)if(z.layerUpdates.size>0){let g0=PK(u.width,u.height,z.format,z.type);for(let _0 of z.layerUpdates){let KJ=u.data.subarray(_0*g0/u.data.BYTES_PER_ELEMENT,(_0+1)*g0/u.data.BYTES_PER_ELEMENT);Z.compressedTexSubImage3D(J.TEXTURE_2D_ARRAY,O0,0,0,_0,u.width,u.height,1,b,KJ)}}else Z.compressedTexSubImage3D(J.TEXTURE_2D_ARRAY,O0,0,0,0,u.width,u.height,Q0.depth,b,u.data)}else Z.compressedTexImage3D(J.TEXTURE_2D_ARRAY,O0,T,u.width,u.height,Q0.depth,0,u.data,0,0);else k0("WebGLRenderer: Attempt to load unsupported compressed texture format in .uploadTexture()");else if(H0){if(z0)Z.texSubImage3D(J.TEXTURE_2D_ARRAY,O0,0,0,0,u.width,u.height,Q0.depth,b,Y0,u.data)}else Z.texImage3D(J.TEXTURE_2D_ARRAY,O0,T,u.width,u.height,Q0.depth,0,b,Y0,u.data);if(z.layerUpdates.size>0)z.clearLayerUpdates()}else{if(H0&&L0)Z.texStorage2D(J.TEXTURE_2D,f0,T,a[0].width,a[0].height);for(let O0=0,WJ=a.length;O0<WJ;O0++)if(u=a[O0],z.format!==x9)if(b!==null)if(H0){if(z0)Z.compressedTexSubImage2D(J.TEXTURE_2D,O0,0,0,u.width,u.height,b,u.data)}else Z.compressedTexImage2D(J.TEXTURE_2D,O0,T,u.width,u.height,0,u.data);else k0("WebGLRenderer: Attempt to load unsupported compressed texture format in .uploadTexture()");else if(H0){if(z0)Z.texSubImage2D(J.TEXTURE_2D,O0,0,0,u.width,u.height,b,Y0,u.data)}else Z.texImage2D(J.TEXTURE_2D,O0,T,u.width,u.height,0,b,Y0,u.data)}else if(z.isDataArrayTexture)if(H0){if(L0)Z.texStorage3D(J.TEXTURE_2D_ARRAY,f0,T,Q0.width,Q0.height,Q0.depth);if(z0)if(z.layerUpdates.size>0){let O0=PK(Q0.width,Q0.height,z.format,z.type);for(let WJ of z.layerUpdates){let g0=Q0.data.subarray(WJ*O0/Q0.data.BYTES_PER_ELEMENT,(WJ+1)*O0/Q0.data.BYTES_PER_ELEMENT);Z.texSubImage3D(J.TEXTURE_2D_ARRAY,0,0,0,WJ,Q0.width,Q0.height,1,b,Y0,g0)}z.clearLayerUpdates()}else Z.texSubImage3D(J.TEXTURE_2D_ARRAY,0,0,0,0,Q0.width,Q0.height,Q0.depth,b,Y0,Q0.data)}else Z.texImage3D(J.TEXTURE_2D_ARRAY,0,T,Q0.width,Q0.height,Q0.depth,0,b,Y0,Q0.data);else if(z.isData3DTexture)if(H0){if(L0)Z.texStorage3D(J.TEXTURE_3D,f0,T,Q0.width,Q0.height,Q0.depth);if(z0)Z.texSubImage3D(J.TEXTURE_3D,0,0,0,0,Q0.width,Q0.height,Q0.depth,b,Y0,Q0.data)}else Z.texImage3D(J.TEXTURE_3D,0,T,Q0.width,Q0.height,Q0.depth,0,b,Y0,Q0.data);else if(z.isFramebufferTexture){if(L0)if(H0)Z.texStorage2D(J.TEXTURE_2D,f0,T,Q0.width,Q0.height);else{let{width:O0,height:WJ}=Q0;for(let g0=0;g0<f0;g0++)Z.texImage2D(J.TEXTURE_2D,g0,T,O0,WJ,0,b,Y0,null),O0>>=1,WJ>>=1}}else if(z.isHTMLTexture){if(typeof J.texElementSubImage2D==="function"){let O0=J.canvas;if(O0.getAttribute("content")!=="drawable")O0.setAttribute("content","drawable");if(!Q0.hasAttribute("drawable"))Q0.setAttribute("drawable","");if(Q0.parentNode!==O0){O0.appendChild(Q0),G.add(z),O0.onpaint=(KJ)=>{let QJ=KJ.changedElements;for(let G9 of G)if(QJ.includes(G9.image))G9.needsUpdate=!0},O0.requestPaint();return}let WJ;try{WJ=O0.getElementImageDefaultSize(Q0)}catch(KJ){if(KJ.name!=="InvalidStateError")throw KJ;O0.requestPaint();return}let g0=Math.ceil(WJ.width),_0=Math.ceil(WJ.height);if(g0===0||_0===0)return;if(L0||w.__width!==g0||w.__height!==_0)Z.texImage2D(J.TEXTURE_2D,0,J.RGBA8,g0,_0,0,J.RGBA,J.UNSIGNED_BYTE,null),w.__width=g0,w.__height=_0;J.texElementSubImage2D(J.TEXTURE_2D,0,0,0,Q0,{width:g0,height:_0}),J.texParameteri(J.TEXTURE_2D,J.TEXTURE_MIN_FILTER,J.LINEAR),J.texParameteri(J.TEXTURE_2D,J.TEXTURE_WRAP_S,J.CLAMP_TO_EDGE),J.texParameteri(J.TEXTURE_2D,J.TEXTURE_WRAP_T,J.CLAMP_TO_EDGE)}}else if(a.length>0){if(H0&&L0){let O0=TJ(a[0]);Z.texStorage2D(J.TEXTURE_2D,f0,T,O0.width,O0.height)}for(let O0=0,WJ=a.length;O0<WJ;O0++)if(u=a[O0],H0){if(z0)Z.texSubImage2D(J.TEXTURE_2D,O0,0,0,b,Y0,u)}else Z.texImage2D(J.TEXTURE_2D,O0,T,b,Y0,u);z.generateMipmaps=!1}else if(H0){if(L0){let O0=TJ(Q0);Z.texStorage2D(J.TEXTURE_2D,f0,T,O0.width,O0.height)}if(z0)Z.texSubImage2D(J.TEXTURE_2D,0,0,0,b,Y0,Q0)}else Z.texImage2D(J.TEXTURE_2D,0,T,b,Y0,Q0);if(L(z)&&z.mipmapsAutoUpdate===!0)B(X0);if(E0.__version=F0.version,z.onUpdate)z.onUpdate(z)}w.__version=z.version}function v0(w,z,l){if(z.image.length!==6)return;let X0=K0(w,z),W0=z.source;Z.bindTexture(J.TEXTURE_CUBE_MAP,w.__webglTexture,J.TEXTURE0+l);let F0=$.get(W0);if(W0.version!==F0.__version||X0===!0){Z.activeTexture(J.TEXTURE0+l);let E0=NJ.getPrimaries(NJ.workingColorSpace),t=z.colorSpace===p9?null:NJ.getPrimaries(z.colorSpace),Q0=z.colorSpace===p9||E0===t?J.NONE:J.BROWSER_DEFAULT_WEBGL;Z.pixelStorei(J.UNPACK_FLIP_Y_WEBGL,z.flipY),Z.pixelStorei(J.UNPACK_PREMULTIPLY_ALPHA_WEBGL,z.premultiplyAlpha),Z.pixelStorei(J.UNPACK_ALIGNMENT,z.unpackAlignment),Z.pixelStorei(J.UNPACK_COLORSPACE_CONVERSION_WEBGL,Q0);let b=z.isCompressedTexture||z.image[0].isCompressedTexture,Y0=z.image[0]&&z.image[0].isDataTexture,T=[];for(let _0=0;_0<6;_0++){if(!b&&!Y0)T[_0]=V(z.image[_0],!0,W.maxCubemapSize);else T[_0]=Y0?z.image[_0].image:z.image[_0];T[_0]=r0(z,T[_0])}let u=T[0],a=K.convert(z.format,z.colorSpace),H0=K.convert(z.type),L0=k(z.internalFormat,a,H0,z.normalized,z.colorSpace),z0=z.isVideoTexture!==!0,f0=F0.__version===void 0||X0===!0,O0=W0.dataReady,WJ=I(z,u);UJ(J.TEXTURE_CUBE_MAP,z);let g0;if(z.isDepthTexture){if(L0=M(z.format===q8,z.type),f0)if(z0)Z.texStorage2D(J.TEXTURE_CUBE_MAP,1,L0,u.width,u.height);else for(let _0=0;_0<6;_0++)Z.texImage2D(J.TEXTURE_CUBE_MAP_POSITIVE_X+_0,0,L0,u.width,u.height,0,a,H0,null)}else if(b){if(z0&&f0)Z.texStorage2D(J.TEXTURE_CUBE_MAP,WJ,L0,u.width,u.height);for(let _0=0;_0<6;_0++){g0=T[_0].mipmaps;for(let KJ=0;KJ<g0.length;KJ++){let QJ=g0[KJ];if(z.format!==x9)if(a!==null)if(z0){if(O0)Z.compressedTexSubImage2D(J.TEXTURE_CUBE_MAP_POSITIVE_X+_0,KJ,0,0,QJ.width,QJ.height,a,QJ.data)}else Z.compressedTexImage2D(J.TEXTURE_CUBE_MAP_POSITIVE_X+_0,KJ,L0,QJ.width,QJ.height,0,QJ.data);else k0("WebGLRenderer: Attempt to load unsupported compressed texture format in .setTextureCube()");else if(z0){if(O0)Z.texSubImage2D(J.TEXTURE_CUBE_MAP_POSITIVE_X+_0,KJ,0,0,QJ.width,QJ.height,a,H0,QJ.data)}else Z.texImage2D(J.TEXTURE_CUBE_MAP_POSITIVE_X+_0,KJ,L0,QJ.width,QJ.height,0,a,H0,QJ.data)}}}else{if(g0=z.mipmaps,z0&&f0){if(g0.length>0)WJ++;let _0=TJ(T[0]);Z.texStorage2D(J.TEXTURE_CUBE_MAP,WJ,L0,_0.width,_0.height)}for(let _0=0;_0<6;_0++)if(Y0){if(z0){if(O0)Z.texSubImage2D(J.TEXTURE_CUBE_MAP_POSITIVE_X+_0,0,0,0,T[_0].width,T[_0].height,a,H0,T[_0].data)}else Z.texImage2D(J.TEXTURE_CUBE_MAP_POSITIVE_X+_0,0,L0,T[_0].width,T[_0].height,0,a,H0,T[_0].data);for(let KJ=0;KJ<g0.length;KJ++){let G9=g0[KJ].image[_0].image;if(z0){if(O0)Z.texSubImage2D(J.TEXTURE_CUBE_MAP_POSITIVE_X+_0,KJ+1,0,0,G9.width,G9.height,a,H0,G9.data)}else Z.texImage2D(J.TEXTURE_CUBE_MAP_POSITIVE_X+_0,KJ+1,L0,G9.width,G9.height,0,a,H0,G9.data)}}else{if(z0){if(O0)Z.texSubImage2D(J.TEXTURE_CUBE_MAP_POSITIVE_X+_0,0,0,0,a,H0,T[_0])}else Z.texImage2D(J.TEXTURE_CUBE_MAP_POSITIVE_X+_0,0,L0,a,H0,T[_0]);for(let KJ=0;KJ<g0.length;KJ++){let QJ=g0[KJ];if(z0){if(O0)Z.texSubImage2D(J.TEXTURE_CUBE_MAP_POSITIVE_X+_0,KJ+1,0,0,a,H0,QJ.image[_0])}else Z.texImage2D(J.TEXTURE_CUBE_MAP_POSITIVE_X+_0,KJ+1,L0,a,H0,QJ.image[_0])}}}if(L(z)&&z.mipmapsAutoUpdate===!0)B(J.TEXTURE_CUBE_MAP);if(F0.__version=W0.version,z.onUpdate)z.onUpdate(z)}w.__version=z.version}function d0(w,z,l,X0,W0,F0){let E0=K.convert(l.format,l.colorSpace),t=K.convert(l.type),Q0=k(l.internalFormat,E0,t,l.normalized,l.colorSpace),b=$.get(z),Y0=$.get(l);if(Y0.__renderTarget=z,!b.__hasExternalTextures){let T=Math.max(1,z.width>>F0),u=Math.max(1,z.height>>F0);if(W0===J.TEXTURE_3D||W0===J.TEXTURE_2D_ARRAY)Z.texImage3D(W0,F0,Q0,T,u,z.depth,0,E0,t,null);else Z.texImage2D(W0,F0,Q0,T,u,0,E0,t,null)}if(Z.bindFramebuffer(J.FRAMEBUFFER,w),RJ(z))X.framebufferTexture2DMultisampleEXT(J.FRAMEBUFFER,X0,W0,Y0.__webglTexture,0,V0(z));else if(W0===J.TEXTURE_2D||W0>=J.TEXTURE_CUBE_MAP_POSITIVE_X&&W0<=J.TEXTURE_CUBE_MAP_NEGATIVE_Z)J.framebufferTexture2D(J.FRAMEBUFFER,X0,W0,Y0.__webglTexture,F0);Z.bindFramebuffer(J.FRAMEBUFFER,null)}function y0(w,z,l){if(J.bindRenderbuffer(J.RENDERBUFFER,w),z.depthBuffer){let X0=z.depthTexture,W0=X0&&X0.isDepthTexture?X0.type:null,F0=M(z.stencilBuffer,W0),E0=z.stencilBuffer?J.DEPTH_STENCIL_ATTACHMENT:J.DEPTH_ATTACHMENT;if(RJ(z))X.renderbufferStorageMultisampleEXT(J.RENDERBUFFER,V0(z),F0,z.width,z.height);else if(l)J.renderbufferStorageMultisample(J.RENDERBUFFER,V0(z),F0,z.width,z.height);else J.renderbufferStorage(J.RENDERBUFFER,F0,z.width,z.height);J.framebufferRenderbuffer(J.FRAMEBUFFER,E0,J.RENDERBUFFER,w)}else{let X0=z.textures;for(let W0=0;W0<X0.length;W0++){let F0=X0[W0],E0=K.convert(F0.format,F0.colorSpace),t=K.convert(F0.type),Q0=k(F0.internalFormat,E0,t,F0.normalized,F0.colorSpace);if(RJ(z))X.renderbufferStorageMultisampleEXT(J.RENDERBUFFER,V0(z),Q0,z.width,z.height);else if(l)J.renderbufferStorageMultisample(J.RENDERBUFFER,V0(z),Q0,z.width,z.height);else J.renderbufferStorage(J.RENDERBUFFER,Q0,z.width,z.height)}}J.bindRenderbuffer(J.RENDERBUFFER,null)}function o0(w,z,l){let X0=z.isWebGLCubeRenderTarget===!0;if(Z.bindFramebuffer(J.FRAMEBUFFER,w),!(z.depthTexture&&z.depthTexture.isDepthTexture))throw Error("THREE.WebGLTextures: renderTarget.depthTexture must be an instance of THREE.DepthTexture.");let W0=$.get(z.depthTexture);W0.__renderTarget=z;let F0=X0?z.depthTexture.image[0]:z.depthTexture.image;if(!W0.__webglTexture||F0.width!==z.width||F0.height!==z.height)F0.width=z.width,F0.height=z.height,z.depthTexture.needsUpdate=!0;if(X0)A0(z.depthTexture,0);else R0(z.depthTexture,0);let E0=W0.__webglTexture,t=V0(z),Q0=X0?J.TEXTURE_CUBE_MAP_POSITIVE_X+l:J.TEXTURE_2D,b=z.depthTexture.format===q8?J.DEPTH_STENCIL_ATTACHMENT:J.DEPTH_ATTACHMENT;if(z.depthTexture.format===J6)if(RJ(z))X.framebufferTexture2DMultisampleEXT(J.FRAMEBUFFER,b,Q0,E0,0,t);else J.framebufferTexture2D(J.FRAMEBUFFER,b,Q0,E0,0);else if(z.depthTexture.format===q8)if(RJ(z))X.framebufferTexture2DMultisampleEXT(J.FRAMEBUFFER,b,Q0,E0,0,t);else J.framebufferTexture2D(J.FRAMEBUFFER,b,Q0,E0,0);else throw Error("THREE.WebGLTextures: Unknown depthTexture format.")}function $J(w){let z=$.get(w),l=w.isWebGLCubeRenderTarget===!0;if(z.__boundDepthTexture!==w.depthTexture){let X0=w.depthTexture;if(z.__depthDisposeCallback)z.__depthDisposeCallback();if(X0){let W0=()=>{delete z.__boundDepthTexture,delete z.__depthDisposeCallback,X0.removeEventListener("dispose",W0)};X0.addEventListener("dispose",W0),z.__depthDisposeCallback=W0}z.__boundDepthTexture=X0}if(w.depthTexture&&!z.__autoAllocateDepthBuffer)if(l)for(let X0=0;X0<6;X0++)o0(z.__webglFramebuffer[X0],w,X0);else if(w.texture.mipmaps.length>0)o0(z.__webglFramebuffer[0],w,0);else o0(z.__webglFramebuffer,w,0);else if(l){z.__webglDepthbuffer=[];for(let X0=0;X0<6;X0++)if(Z.bindFramebuffer(J.FRAMEBUFFER,z.__webglFramebuffer[X0]),z.__webglDepthbuffer[X0]===void 0)z.__webglDepthbuffer[X0]=J.createRenderbuffer(),y0(z.__webglDepthbuffer[X0],w,!1);else{let W0=w.stencilBuffer?J.DEPTH_STENCIL_ATTACHMENT:J.DEPTH_ATTACHMENT,F0=z.__webglDepthbuffer[X0];J.bindRenderbuffer(J.RENDERBUFFER,F0),J.framebufferRenderbuffer(J.FRAMEBUFFER,W0,J.RENDERBUFFER,F0)}}else{if(w.texture.mipmaps.length>0)Z.bindFramebuffer(J.FRAMEBUFFER,z.__webglFramebuffer[0]);else Z.bindFramebuffer(J.FRAMEBUFFER,z.__webglFramebuffer);if(z.__webglDepthbuffer===void 0)z.__webglDepthbuffer=J.createRenderbuffer(),y0(z.__webglDepthbuffer,w,!1);else{let W0=w.stencilBuffer?J.DEPTH_STENCIL_ATTACHMENT:J.DEPTH_ATTACHMENT,F0=z.__webglDepthbuffer;J.bindRenderbuffer(J.RENDERBUFFER,F0),J.framebufferRenderbuffer(J.FRAMEBUFFER,W0,J.RENDERBUFFER,F0)}}Z.bindFramebuffer(J.FRAMEBUFFER,null)}function OJ(w,z,l){let X0=$.get(w);if(z!==void 0)d0(X0.__webglFramebuffer,w,w.texture,J.COLOR_ATTACHMENT0,J.TEXTURE_2D,0);if(l!==void 0)$J(w)}function p(w){let z=w.texture,l=$.get(w),X0=$.get(z);w.addEventListener("dispose",v),A(w);let W0=w.textures,F0=w.isWebGLCubeRenderTarget===!0,E0=W0.length>1;if(!E0){if(X0.__webglTexture===void 0)X0.__webglTexture=J.createTexture();X0.__version=z.version,H.memory.textures++}if(F0){l.__webglFramebuffer=[];for(let t=0;t<6;t++)if(z.mipmaps.length>0){l.__webglFramebuffer[t]=[];for(let Q0=0;Q0<z.mipmaps.length;Q0++)l.__webglFramebuffer[t][Q0]=J.createFramebuffer()}else l.__webglFramebuffer[t]=J.createFramebuffer()}else{if(z.mipmaps.length>0){l.__webglFramebuffer=[];for(let t=0;t<z.mipmaps.length;t++)l.__webglFramebuffer[t]=J.createFramebuffer()}else l.__webglFramebuffer=J.createFramebuffer();if(E0)for(let t=0,Q0=W0.length;t<Q0;t++){let b=$.get(W0[t]);if(b.__webglTexture===void 0)b.__webglTexture=J.createTexture(),H.memory.textures++}if(w.samples>0&&RJ(w)===!1){l.__webglMultisampledFramebuffer=J.createFramebuffer(),l.__webglColorRenderbuffer=[],Z.bindFramebuffer(J.FRAMEBUFFER,l.__webglMultisampledFramebuffer);for(let t=0;t<W0.length;t++){let Q0=W0[t];l.__webglColorRenderbuffer[t]=J.createRenderbuffer(),J.bindRenderbuffer(J.RENDERBUFFER,l.__webglColorRenderbuffer[t]);let b=K.convert(Q0.format,Q0.colorSpace),Y0=K.convert(Q0.type),T=k(Q0.internalFormat,b,Y0,Q0.normalized,Q0.colorSpace,w.isXRRenderTarget===!0),u=V0(w);J.renderbufferStorageMultisample(J.RENDERBUFFER,u,T,w.width,w.height),J.framebufferRenderbuffer(J.FRAMEBUFFER,J.COLOR_ATTACHMENT0+t,J.RENDERBUFFER,l.__webglColorRenderbuffer[t])}if(J.bindRenderbuffer(J.RENDERBUFFER,null),w.depthBuffer)l.__webglDepthRenderbuffer=J.createRenderbuffer(),y0(l.__webglDepthRenderbuffer,w,!0);Z.bindFramebuffer(J.FRAMEBUFFER,null)}}if(F0){Z.bindTexture(J.TEXTURE_CUBE_MAP,X0.__webglTexture),UJ(J.TEXTURE_CUBE_MAP,z);for(let t=0;t<6;t++)if(z.mipmaps.length>0)for(let Q0=0;Q0<z.mipmaps.length;Q0++)d0(l.__webglFramebuffer[t][Q0],w,z,J.COLOR_ATTACHMENT0,J.TEXTURE_CUBE_MAP_POSITIVE_X+t,Q0);else d0(l.__webglFramebuffer[t],w,z,J.COLOR_ATTACHMENT0,J.TEXTURE_CUBE_MAP_POSITIVE_X+t,0);if(L(z))B(J.TEXTURE_CUBE_MAP);else if(z.mipmaps.length>0)J.texParameteri(J.TEXTURE_CUBE_MAP,J.TEXTURE_MAX_LEVEL,z.mipmaps.length-1);Z.unbindTexture()}else if(E0){for(let t=0,Q0=W0.length;t<Q0;t++){let b=W0[t],Y0=$.get(b),T=J.TEXTURE_2D;if(w.isWebGL3DRenderTarget||w.isWebGLArrayRenderTarget)T=w.isWebGL3DRenderTarget?J.TEXTURE_3D:J.TEXTURE_2D_ARRAY;if(Z.bindTexture(T,Y0.__webglTexture),UJ(T,b),d0(l.__webglFramebuffer,w,b,J.COLOR_ATTACHMENT0+t,T,0),L(b))B(T)}Z.unbindTexture()}else{let t=J.TEXTURE_2D;if(w.isWebGL3DRenderTarget||w.isWebGLArrayRenderTarget)t=w.isWebGL3DRenderTarget?J.TEXTURE_3D:J.TEXTURE_2D_ARRAY;if(Z.bindTexture(t,X0.__webglTexture),UJ(t,z),z.mipmaps.length>0)for(let Q0=0;Q0<z.mipmaps.length;Q0++)d0(l.__webglFramebuffer[Q0],w,z,J.COLOR_ATTACHMENT0,t,Q0);else d0(l.__webglFramebuffer,w,z,J.COLOR_ATTACHMENT0,t,0);if(L(z))B(t);else if(z.mipmaps.length>0)J.texParameteri(t,J.TEXTURE_MAX_LEVEL,z.mipmaps.length-1);Z.unbindTexture()}if(w.depthBuffer)$J(w)}function hJ(w){let z=w.textures;for(let l=0,X0=z.length;l<X0;l++){let W0=z[l];if(L(W0)&&W0.mipmapsAutoUpdate===!0){let F0=_(w),E0=$.get(W0).__webglTexture;Z.bindTexture(F0,E0),B(F0),Z.unbindTexture()}}}let w0=[];function PJ(w){if(w.samples>0){if(RJ(w)===!1){let{textures:z,width:l,height:X0}=w,W0=J.COLOR_BUFFER_BIT,F0=w.stencilBuffer?J.DEPTH_STENCIL_ATTACHMENT:J.DEPTH_ATTACHMENT,E0=$.get(w),t=z.length>1;if(t)for(let b=0;b<z.length;b++)Z.bindFramebuffer(J.FRAMEBUFFER,E0.__webglMultisampledFramebuffer),J.framebufferRenderbuffer(J.FRAMEBUFFER,J.COLOR_ATTACHMENT0+b,J.RENDERBUFFER,null),Z.bindFramebuffer(J.FRAMEBUFFER,E0.__webglFramebuffer),J.framebufferTexture2D(J.DRAW_FRAMEBUFFER,J.COLOR_ATTACHMENT0+b,J.TEXTURE_2D,null,0);if(Z.bindFramebuffer(J.READ_FRAMEBUFFER,E0.__webglMultisampledFramebuffer),w.texture.mipmaps.length>0)Z.bindFramebuffer(J.DRAW_FRAMEBUFFER,E0.__webglFramebuffer[0]);else Z.bindFramebuffer(J.DRAW_FRAMEBUFFER,E0.__webglFramebuffer);for(let b=0;b<z.length;b++){if(w.resolveDepthBuffer){if(w.depthBuffer)W0|=J.DEPTH_BUFFER_BIT;if(w.stencilBuffer&&w.resolveStencilBuffer)W0|=J.STENCIL_BUFFER_BIT}if(t){J.framebufferRenderbuffer(J.READ_FRAMEBUFFER,J.COLOR_ATTACHMENT0,J.RENDERBUFFER,E0.__webglColorRenderbuffer[b]);let Y0=$.get(z[b]).__webglTexture;J.framebufferTexture2D(J.DRAW_FRAMEBUFFER,J.COLOR_ATTACHMENT0,J.TEXTURE_2D,Y0,0)}if(J.blitFramebuffer(0,0,l,X0,0,0,l,X0,W0,J.NEAREST),Y===!0){if(w0.length=0,w0.push(J.COLOR_ATTACHMENT0+b),w.depthBuffer&&w.storeMultisampledDepthBuffer===!1)w0.push(F0);J.invalidateFramebuffer(J.READ_FRAMEBUFFER,w0)}}if(Z.bindFramebuffer(J.READ_FRAMEBUFFER,null),Z.bindFramebuffer(J.DRAW_FRAMEBUFFER,null),t)for(let b=0;b<z.length;b++){Z.bindFramebuffer(J.FRAMEBUFFER,E0.__webglMultisampledFramebuffer),J.framebufferRenderbuffer(J.FRAMEBUFFER,J.COLOR_ATTACHMENT0+b,J.RENDERBUFFER,E0.__webglColorRenderbuffer[b]);let Y0=$.get(z[b]).__webglTexture;Z.bindFramebuffer(J.FRAMEBUFFER,E0.__webglFramebuffer),J.framebufferTexture2D(J.DRAW_FRAMEBUFFER,J.COLOR_ATTACHMENT0+b,J.TEXTURE_2D,Y0,0)}Z.bindFramebuffer(J.DRAW_FRAMEBUFFER,E0.__webglMultisampledFramebuffer)}else if(w.depthBuffer&&w.storeMultisampledDepthBuffer===!1&&Y){let z=w.stencilBuffer?J.DEPTH_STENCIL_ATTACHMENT:J.DEPTH_ATTACHMENT;J.invalidateFramebuffer(J.DRAW_FRAMEBUFFER,[z])}}}function V0(w){return Math.min(W.maxSamples,w.samples)}function RJ(w){let z=$.get(w);return w.samples>0&&Q.has("WEBGL_multisampled_render_to_texture")===!0&&z.__useRenderToTexture!==!1}function s0(w){let z=H.render.frame;if(E.get(w)!==z)E.set(w,z),w.update()}function r0(w,z){let{colorSpace:l,format:X0,type:W0}=w;if(w.isCompressedTexture===!0||w.isVideoTexture===!0)return z;if(l!==C7&&l!==p9)if(NJ.getTransfer(l)===zJ){if(X0!==x9||W0!==h9)k0("WebGLTextures: sRGB encoded textures have to use RGBAFormat and UnsignedByteType.")}else m0("WebGLTextures: Unsupported texture color space:",l);return z}function TJ(w){if(typeof HTMLImageElement<"u"&&w instanceof HTMLImageElement)U.width=w.naturalWidth||w.width,U.height=w.naturalHeight||w.height;else if(typeof VideoFrame<"u"&&w instanceof VideoFrame)U.width=w.displayWidth,U.height=w.displayHeight;else U.width=w.width,U.height=w.height;return U}this.allocateTextureUnit=o,this.resetTextureUnits=i,this.getTextureUnits=G0,this.setTextureUnits=U0,this.setTexture2D=R0,this.setTexture2DArray=p0,this.setTexture3D=b0,this.setTextureCube=A0,this.rebindTextures=OJ,this.setupRenderTarget=p,this.updateRenderTargetMipmap=hJ,this.updateMultisampleRenderTarget=PJ,this.setupDepthRenderbuffer=$J,this.setupFrameBufferTexture=d0,this.useMultisampledRTT=RJ,this.dispose=m}function rN(J,Q){function Z($,W=p9){let K,H=NJ.getTransfer(W);if($===h9)return J.UNSIGNED_BYTE;if($===s$)return J.UNSIGNED_SHORT_4_4_4_4;if($===i$)return J.UNSIGNED_SHORT_5_5_5_1;if($===DX)return J.UNSIGNED_INT_5_9_9_9_REV;if($===OX)return J.UNSIGNED_INT_10F_11F_11F_REV;if($===FX)return J.BYTE;if($===qX)return J.SHORT;if($===k7)return J.UNSIGNED_SHORT;if($===n$)return J.INT;if($===e9)return J.UNSIGNED_INT;if($===C9)return J.FLOAT;if($===D9)return J.HALF_FLOAT;if($===MX)return J.ALPHA;if($===RX)return J.RGB;if($===x9)return J.RGBA;if($===J6)return J.DEPTH_COMPONENT;if($===q8)return J.DEPTH_STENCIL;if($===_Q)return J.RED;if($===o$)return J.RED_INTEGER;if($===Q6)return J.RG;if($===a$)return J.RG_INTEGER;if($===r$)return J.RGBA_INTEGER;if($===PQ||$===AQ||$===kQ||$===CQ)if(H===zJ)if(K=Q.get("WEBGL_compressed_texture_s3tc_srgb"),K!==null){if($===PQ)return K.COMPRESSED_SRGB_S3TC_DXT1_EXT;if($===AQ)return K.COMPRESSED_SRGB_ALPHA_S3TC_DXT1_EXT;if($===kQ)return K.COMPRESSED_SRGB_ALPHA_S3TC_DXT3_EXT;if($===CQ)return K.COMPRESSED_SRGB_ALPHA_S3TC_DXT5_EXT}else return null;else if(K=Q.get("WEBGL_compressed_texture_s3tc"),K!==null){if($===PQ)return K.COMPRESSED_RGB_S3TC_DXT1_EXT;if($===AQ)return K.COMPRESSED_RGBA_S3TC_DXT1_EXT;if($===kQ)return K.COMPRESSED_RGBA_S3TC_DXT3_EXT;if($===CQ)return K.COMPRESSED_RGBA_S3TC_DXT5_EXT}else return null;if($===t$||$===e$||$===JW||$===QW)if(K=Q.get("WEBGL_compressed_texture_pvrtc"),K!==null){if($===t$)return K.COMPRESSED_RGB_PVRTC_4BPPV1_IMG;if($===e$)return K.COMPRESSED_RGB_PVRTC_2BPPV1_IMG;if($===JW)return K.COMPRESSED_RGBA_PVRTC_4BPPV1_IMG;if($===QW)return K.COMPRESSED_RGBA_PVRTC_2BPPV1_IMG}else return null;if($===ZW||$===$W||$===WW||$===KW||$===HW||$===TQ||$===XW)if(K=Q.get("WEBGL_compressed_texture_etc"),K!==null){if($===ZW||$===$W)return H===zJ?K.COMPRESSED_SRGB8_ETC2:K.COMPRESSED_RGB8_ETC2;if($===WW)return H===zJ?K.COMPRESSED_SRGB8_ALPHA8_ETC2_EAC:K.COMPRESSED_RGBA8_ETC2_EAC;if($===KW)return K.COMPRESSED_R11_EAC;if($===HW)return K.COMPRESSED_SIGNED_R11_EAC;if($===TQ)return K.COMPRESSED_RG11_EAC;if($===XW)return K.COMPRESSED_SIGNED_RG11_EAC}else return null;if($===YW||$===UW||$===GW||$===NW||$===EW||$===FW||$===qW||$===DW||$===OW||$===MW||$===RW||$===VW||$===LW||$===BW)if(K=Q.get("WEBGL_compressed_texture_astc"),K!==null){if($===YW)return H===zJ?K.COMPRESSED_SRGB8_ALPHA8_ASTC_4x4_KHR:K.COMPRESSED_RGBA_ASTC_4x4_KHR;if($===UW)return H===zJ?K.COMPRESSED_SRGB8_ALPHA8_ASTC_5x4_KHR:K.COMPRESSED_RGBA_ASTC_5x4_KHR;if($===GW)return H===zJ?K.COMPRESSED_SRGB8_ALPHA8_ASTC_5x5_KHR:K.COMPRESSED_RGBA_ASTC_5x5_KHR;if($===NW)return H===zJ?K.COMPRESSED_SRGB8_ALPHA8_ASTC_6x5_KHR:K.COMPRESSED_RGBA_ASTC_6x5_KHR;if($===EW)return H===zJ?K.COMPRESSED_SRGB8_ALPHA8_ASTC_6x6_KHR:K.COMPRESSED_RGBA_ASTC_6x6_KHR;if($===FW)return H===zJ?K.COMPRESSED_SRGB8_ALPHA8_ASTC_8x5_KHR:K.COMPRESSED_RGBA_ASTC_8x5_KHR;if($===qW)return H===zJ?K.COMPRESSED_SRGB8_ALPHA8_ASTC_8x6_KHR:K.COMPRESSED_RGBA_ASTC_8x6_KHR;if($===DW)return H===zJ?K.COMPRESSED_SRGB8_ALPHA8_ASTC_8x8_KHR:K.COMPRESSED_RGBA_ASTC_8x8_KHR;if($===OW)return H===zJ?K.COMPRESSED_SRGB8_ALPHA8_ASTC_10x5_KHR:K.COMPRESSED_RGBA_ASTC_10x5_KHR;if($===MW)return H===zJ?K.COMPRESSED_SRGB8_ALPHA8_ASTC_10x6_KHR:K.COMPRESSED_RGBA_ASTC_10x6_KHR;if($===RW)return H===zJ?K.COMPRESSED_SRGB8_ALPHA8_ASTC_10x8_KHR:K.COMPRESSED_RGBA_ASTC_10x8_KHR;if($===VW)return H===zJ?K.COMPRESSED_SRGB8_ALPHA8_ASTC_10x10_KHR:K.COMPRESSED_RGBA_ASTC_10x10_KHR;if($===LW)return H===zJ?K.COMPRESSED_SRGB8_ALPHA8_ASTC_12x10_KHR:K.COMPRESSED_RGBA_ASTC_12x10_KHR;if($===BW)return H===zJ?K.COMPRESSED_SRGB8_ALPHA8_ASTC_12x12_KHR:K.COMPRESSED_RGBA_ASTC_12x12_KHR}else return null;if($===IW||$===zW||$===_W)if(K=Q.get("EXT_texture_compression_bptc"),K!==null){if($===IW)return H===zJ?K.COMPRESSED_SRGB_ALPHA_BPTC_UNORM_EXT:K.COMPRESSED_RGBA_BPTC_UNORM_EXT;if($===zW)return K.COMPRESSED_RGB_BPTC_SIGNED_FLOAT_EXT;if($===_W)return K.COMPRESSED_RGB_BPTC_UNSIGNED_FLOAT_EXT}else return null;if($===PW||$===AW||$===wQ||$===kW)if(K=Q.get("EXT_texture_compression_rgtc"),K!==null){if($===PW)return K.COMPRESSED_RED_RGTC1_EXT;if($===AW)return K.COMPRESSED_SIGNED_RED_RGTC1_EXT;if($===wQ)return K.COMPRESSED_RED_GREEN_RGTC2_EXT;if($===kW)return K.COMPRESSED_SIGNED_RED_GREEN_RGTC2_EXT}else return null;if($===e8)return J.UNSIGNED_INT_24_8;return J[$]!==void 0?J[$]:null}return{convert:Z}}var AR=`
void main() {

	gl_Position = vec4( position, 1.0 );

}`,kR=`
uniform sampler2DArray depthColor;
uniform float depthWidth;
uniform float depthHeight;

void main() {

	vec2 coord = vec2( gl_FragCoord.x / depthWidth, gl_FragCoord.y / depthHeight );

	if ( coord.x >= 1.0 ) {

		gl_FragDepth = texture( depthColor, vec3( coord.x - 1.0, coord.y, 1 ) ).r;

	} else {

		gl_FragDepth = texture( depthColor, vec3( coord.x, coord.y, 0 ) ).r;

	}

}`;class tN{constructor(){this.texture=null,this.mesh=null,this.depthNear=0,this.depthFar=0}init(J,Q){if(this.texture===null){let Z=new dQ(J.texture);if(J.depthNear!==Q.depthNear||J.depthFar!==Q.depthFar)this.depthNear=J.depthNear,this.depthFar=J.depthFar;this.texture=Z}}getMesh(J){if(this.texture!==null){if(this.mesh===null){let Q=J.cameras[0].viewport,Z=new rJ({vertexShader:AR,fragmentShader:kR,uniforms:{depthColor:{value:this.texture},depthWidth:{value:Q.z},depthHeight:{value:Q.w}}});this.mesh=new FJ(new n6(20,20),Z)}}return this.mesh}reset(){this.texture=null,this.mesh=null}getDepthTexture(){return this.texture}}class eN extends T9{constructor(J,Q){super();let Z=this,$=null,W=1,K=null,H="local-floor",X=1,Y=null,U=null,E=null,G=null,N=null,F=null,q=typeof XRWebGLBinding<"u",R=new tN,O={},D=Q.getContextAttributes(),V=null,L=null,B=[],_=[],k=new J0,M=null,I=null,A=new pJ;A.viewport=new HJ;let j=new pJ;j.viewport=new HJ;let S=[A,j],v=new RK,f=null,y=null;this.cameraAutoUpdate=!0,this.enabled=!1,this.isPresenting=!1,this.getController=function(o){let $0=B[o];if($0===void 0)$0=new v7,B[o]=$0;return $0.getTargetRaySpace()},this.getControllerGrip=function(o){let $0=B[o];if($0===void 0)$0=new v7,B[o]=$0;return $0.getGripSpace()},this.getHand=function(o){let $0=B[o];if($0===void 0)$0=new v7,B[o]=$0;return $0.getHandSpace()};function m(o){let $0=_.indexOf(o.inputSource);if($0===-1)return;let R0=B[$0];if(R0!==void 0)R0.update(o.inputSource,o.frame,Y||K),R0.dispatchEvent({type:o.type,data:o.inputSource})}function s(){$.removeEventListener("select",m),$.removeEventListener("selectstart",m),$.removeEventListener("selectend",m),$.removeEventListener("squeeze",m),$.removeEventListener("squeezestart",m),$.removeEventListener("squeezeend",m),$.removeEventListener("end",s),$.removeEventListener("inputsourceschange",h);for(let o=0;o<B.length;o++){let $0=_[o];if($0===null)continue;_[o]=null,B[o].disconnect($0)}f=null,y=null,R.reset();for(let o in O)delete O[o];if(J.setRenderTarget(V),N=null,G=null,E=null,$=null,L=null,U0.stop(),Z.isPresenting=!1,J.setPixelRatio(M),J.setSize(k.width,k.height,!1),I!==null){let o=I.camera;o.fov=I.fov,o.zoom=I.zoom,o.updateProjectionMatrix(),I=null}Z.dispatchEvent({type:"sessionend"})}this.setFramebufferScaleFactor=function(o){if(W=o,Z.isPresenting===!0)k0("WebXRManager: Cannot change framebuffer scale while presenting.")},this.setReferenceSpaceType=function(o){if(H=o,Z.isPresenting===!0)k0("WebXRManager: Cannot change reference space type while presenting.")},this.getReferenceSpace=function(){return Y||K},this.setReferenceSpace=function(o){Y=o},this.getBaseLayer=function(){return G!==null?G:N},this.getBinding=function(){if(E===null&&q)E=new XRWebGLBinding($,Q);return E},this.getFrame=function(){return F},this.getSession=function(){return $},this.setSession=async function(o){if($=o,$!==null){if(V=J.getRenderTarget(),$.addEventListener("select",m),$.addEventListener("selectstart",m),$.addEventListener("selectend",m),$.addEventListener("squeeze",m),$.addEventListener("squeezestart",m),$.addEventListener("squeezeend",m),$.addEventListener("end",s),$.addEventListener("inputsourceschange",h),D.xrCompatible!==!0)await Q.makeXRCompatible();if(M=J.getPixelRatio(),J.getSize(k),!(q&&("createProjectionLayer"in XRWebGLBinding.prototype))){let R0={antialias:D.antialias,alpha:!0,depth:D.depth,stencil:D.stencil,framebufferScaleFactor:W};N=new XRWebGLLayer($,Q,R0),$.updateRenderState({baseLayer:N}),J.setPixelRatio(1),J.setSize(N.framebufferWidth,N.framebufferHeight,!1),L=new CJ(N.framebufferWidth,N.framebufferHeight,{format:x9,type:h9,colorSpace:J.outputColorSpace,stencilBuffer:D.stencil,resolveDepthBuffer:N.ignoreDepthValues===!1,resolveStencilBuffer:N.ignoreDepthValues===!1,storeMultisampledDepthBuffer:N.ignoreDepthValues===!1,storeMultisampledStencilBuffer:N.ignoreDepthValues===!1})}else{let R0=null,p0=null,b0=null;if(D.depth)b0=D.stencil?Q.DEPTH24_STENCIL8:Q.DEPTH_COMPONENT24,R0=D.stencil?q8:J6,p0=D.stencil?e8:e9;let A0={colorFormat:Q.RGBA8,depthFormat:b0,scaleFactor:W};E=this.getBinding(),G=E.createProjectionLayer(A0),$.updateRenderState({layers:[G]}),J.setPixelRatio(1),J.setSize(G.textureWidth,G.textureHeight,!1),L=new CJ(G.textureWidth,G.textureHeight,{format:x9,type:h9,depthTexture:new Q8(G.textureWidth,G.textureHeight,p0,void 0,void 0,void 0,void 0,void 0,void 0,R0),stencilBuffer:D.stencil,colorSpace:J.outputColorSpace,samples:D.antialias?4:0,resolveDepthBuffer:G.ignoreDepthValues===!1,resolveStencilBuffer:G.ignoreDepthValues===!1,storeMultisampledDepthBuffer:G.ignoreDepthValues===!1,storeMultisampledStencilBuffer:G.ignoreDepthValues===!1})}L.isXRRenderTarget=!0,this.setFoveation(X),Y=null,K=await $.requestReferenceSpace(H),U0.setContext($),U0.start(),Z.isPresenting=!0,Z.dispatchEvent({type:"sessionstart"})}},this.getEnvironmentBlendMode=function(){if($!==null)return $.environmentBlendMode},this.getDepthTexture=function(){return R.getDepthTexture()};function h(o){for(let $0=0;$0<o.removed.length;$0++){let R0=o.removed[$0],p0=_.indexOf(R0);if(p0>=0)_[p0]=null,B[p0].disconnect(R0)}for(let $0=0;$0<o.added.length;$0++){let R0=o.added[$0],p0=_.indexOf(R0);if(p0===-1){for(let A0=0;A0<B.length;A0++)if(A0>=_.length){_.push(R0),p0=A0;break}else if(_[A0]===null){_[A0]=R0,p0=A0;break}if(p0===-1)break}let b0=B[p0];if(b0)b0.connect(R0)}}function e(o,$0){if($0===null)o.matrixWorld.copy(o.matrix);else o.matrixWorld.multiplyMatrices($0.matrixWorld,o.matrix);o.matrixWorldInverse.copy(o.matrixWorld).invert()}this.updateCamera=function(o){if($===null)return;let{near:$0,far:R0}=o;if(R.texture!==null){if(R.depthNear>0)$0=R.depthNear;if(R.depthFar>0)R0=R.depthFar}if(v.near=j.near=A.near=$0,v.far=j.far=A.far=R0,f!==v.near||y!==v.far)$.updateRenderState({depthNear:v.near,depthFar:v.far}),f=v.near,y=v.far;v.layers.mask=o.layers.mask|6,A.layers.mask=v.layers.mask&-5,j.layers.mask=v.layers.mask&-3;let p0=o.parent,b0=v.cameras;e(v,p0);for(let A0=0;A0<b0.length;A0++)e(b0[A0],p0);if(v.projectionMatrix.copy(A.projectionMatrix),v.projectionMatrixInverse.copy(A.projectionMatrixInverse),I===null&&o.isPerspectiveCamera)I={camera:o,fov:o.fov,zoom:o.zoom};c(o,v,p0)};function c(o,$0,R0){if(R0===null)o.matrix.copy($0.matrixWorld);else o.matrix.copy(R0.matrixWorld),o.matrix.invert(),o.matrix.multiply($0.matrixWorld);if(o.matrix.decompose(o.position,o.quaternion,o.scale),o.updateMatrixWorld(!0),o.projectionMatrix.copy($0.projectionMatrix),o.projectionMatrixInverse.copy($0.projectionMatrixInverse),o.isPerspectiveCamera)o.fov=v6*2*Math.atan(1/o.projectionMatrix.elements[5]),o.zoom=1}this.getCamera=function(){return v},this.getFoveation=function(){if(G===null&&N===null)return;return X},this.setFoveation=function(o){if(X=o,G!==null)G.fixedFoveation=o;if(N!==null&&N.fixedFoveation!==void 0)N.fixedFoveation=o},this.hasDepthSensing=function(){return R.texture!==null},this.getDepthSensingMesh=function(){return R.getMesh(v)},this.getCameraTexture=function(o){return O[o]};let i=null;function G0(o,$0){if(U=$0.getViewerPose(Y||K),F=$0,U!==null){let R0=U.views;if(N!==null)J.setRenderTargetFramebuffer(L,N.framebuffer),J.setRenderTarget(L);let p0=!1;if(R0.length!==v.cameras.length)v.cameras.length=0,p0=!0;for(let t0=0;t0<R0.length;t0++){let c0=R0[t0],UJ=null;if(N!==null)UJ=N.getViewport(c0);else{let N0=E.getViewSubImage(G,c0);if(UJ=N0.viewport,t0===0)J.setRenderTargetTextures(L,N0.colorTexture,N0.depthStencilTexture),J.setRenderTarget(L)}let K0=S[t0];if(K0===void 0)K0=new pJ,K0.layers.enable(t0),K0.viewport=new HJ,S[t0]=K0;if(K0.matrix.fromArray(c0.transform.matrix),K0.matrix.decompose(K0.position,K0.quaternion,K0.scale),K0.projectionMatrix.fromArray(c0.projectionMatrix),K0.projectionMatrixInverse.copy(K0.projectionMatrix).invert(),K0.viewport.set(UJ.x,UJ.y,UJ.width,UJ.height),t0===0)v.matrix.copy(K0.matrix),v.matrix.decompose(v.position,v.quaternion,v.scale);if(p0===!0)v.cameras.push(K0)}let b0=$.enabledFeatures;if(b0&&b0.includes("depth-sensing")&&$.depthUsage=="gpu-optimized"&&q){E=Z.getBinding();let t0=E.getDepthInformation(R0[0]);if(t0&&t0.isValid&&t0.texture)R.init(t0,$.renderState)}if(b0&&b0.includes("camera-access")&&q){J.state.unbindTexture(),E=Z.getBinding();for(let t0=0;t0<R0.length;t0++){let c0=R0[t0].camera;if(c0){let UJ=O[c0];if(!UJ)UJ=new dQ,O[c0]=UJ;let K0=E.getCameraImage(c0);UJ.sourceTexture=K0}}}}for(let R0=0;R0<B.length;R0++){let p0=_[R0],b0=B[R0];if(p0!==null&&b0!==void 0)b0.update(p0,$0,Y||K)}if(i)i(o,$0);if($0.detectedPlanes)Z.dispatchEvent({type:"planesdetected",data:$0});F=null}let U0=new yN;U0.setAnimationLoop(G0),this.setAnimationLoop=function(o){i=o},this.dispose=function(){}}}var CR=new u0,JE=new JJ;JE.set(-1,0,0,0,1,0,0,0,1);function TR(J,Q){function Z(O,D){if(O.matrixAutoUpdate===!0)O.updateMatrix();D.value.copy(O.matrix)}function $(O,D){if(D.color.getRGB(O.fogColor.value,uX(J)),D.isFog)O.fogNear.value=D.near,O.fogFar.value=D.far;else if(D.isFogExp2)O.fogDensity.value=D.density}function W(O,D,V,L,B){if(D.isNodeMaterial)D.uniformsNeedUpdate=!1;else if(D.isMeshBasicMaterial)K(O,D);else if(D.isMeshLambertMaterial){if(K(O,D),D.envMap)O.envMapIntensity.value=D.envMapIntensity}else if(D.isMeshToonMaterial)K(O,D),G(O,D);else if(D.isMeshPhongMaterial){if(K(O,D),E(O,D),D.envMap)O.envMapIntensity.value=D.envMapIntensity}else if(D.isMeshStandardMaterial){if(K(O,D),N(O,D),D.isMeshPhysicalMaterial)F(O,D,B)}else if(D.isMeshMatcapMaterial)K(O,D),q(O,D);else if(D.isMeshDepthMaterial)K(O,D);else if(D.isMeshDistanceMaterial)K(O,D),R(O,D);else if(D.isMeshNormalMaterial)K(O,D);else if(D.isLineBasicMaterial){if(H(O,D),D.isLineDashedMaterial)X(O,D)}else if(D.isPointsMaterial)Y(O,D,V,L);else if(D.isSpriteMaterial)U(O,D);else if(D.isShadowMaterial)O.color.value.copy(D.color),O.opacity.value=D.opacity;else if(D.isShaderMaterial)D.uniformsNeedUpdate=!1}function K(O,D){if(O.opacity.value=D.opacity,D.color)O.diffuse.value.copy(D.color);if(D.emissive)O.emissive.value.copy(D.emissive).multiplyScalar(D.emissiveIntensity);if(D.map)O.map.value=D.map,Z(D.map,O.mapTransform);if(D.alphaMap)O.alphaMap.value=D.alphaMap,Z(D.alphaMap,O.alphaMapTransform);if(D.bumpMap){if(O.bumpMap.value=D.bumpMap,Z(D.bumpMap,O.bumpMapTransform),O.bumpScale.value=D.bumpScale,D.side===eJ)O.bumpScale.value*=-1}if(D.normalMap){if(O.normalMap.value=D.normalMap,Z(D.normalMap,O.normalMapTransform),O.normalScale.value.copy(D.normalScale),D.side===eJ)O.normalScale.value.negate()}if(D.displacementMap)O.displacementMap.value=D.displacementMap,Z(D.displacementMap,O.displacementMapTransform),O.displacementScale.value=D.displacementScale,O.displacementBias.value=D.displacementBias;if(D.emissiveMap)O.emissiveMap.value=D.emissiveMap,Z(D.emissiveMap,O.emissiveMapTransform);if(D.specularMap)O.specularMap.value=D.specularMap,Z(D.specularMap,O.specularMapTransform);if(D.alphaTest>0)O.alphaTest.value=D.alphaTest;let V=Q.get(D),L=V.envMap,B=V.envMapRotation;if(L){if(O.envMap.value=L,O.envMapRotation.value.setFromMatrix4(CR.makeRotationFromEuler(B)).transpose(),L.isCubeTexture&&L.isRenderTargetTexture===!1)O.envMapRotation.value.premultiply(JE);O.reflectivity.value=D.reflectivity,O.ior.value=D.ior,O.refractionRatio.value=D.refractionRatio}if(D.lightMap)O.lightMap.value=D.lightMap,O.lightMapIntensity.value=D.lightMapIntensity,Z(D.lightMap,O.lightMapTransform);if(D.aoMap)O.aoMap.value=D.aoMap,O.aoMapIntensity.value=D.aoMapIntensity,Z(D.aoMap,O.aoMapTransform)}function H(O,D){if(O.diffuse.value.copy(D.color),O.opacity.value=D.opacity,D.map)O.map.value=D.map,Z(D.map,O.mapTransform)}function X(O,D){O.dashSize.value=D.dashSize,O.totalSize.value=D.dashSize+D.gapSize,O.scale.value=D.scale}function Y(O,D,V,L){if(O.diffuse.value.copy(D.color),O.opacity.value=D.opacity,O.size.value=D.size*V,O.scale.value=L*0.5,D.map)O.map.value=D.map,Z(D.map,O.uvTransform);if(D.alphaMap)O.alphaMap.value=D.alphaMap,Z(D.alphaMap,O.alphaMapTransform);if(D.alphaTest>0)O.alphaTest.value=D.alphaTest}function U(O,D){if(O.diffuse.value.copy(D.color),O.opacity.value=D.opacity,O.rotation.value=D.rotation,D.map)O.map.value=D.map,Z(D.map,O.mapTransform);if(D.alphaMap)O.alphaMap.value=D.alphaMap,Z(D.alphaMap,O.alphaMapTransform);if(D.alphaTest>0)O.alphaTest.value=D.alphaTest}function E(O,D){O.specular.value.copy(D.specular),O.shininess.value=Math.max(D.shininess,0.0001)}function G(O,D){if(D.gradientMap)O.gradientMap.value=D.gradientMap}function N(O,D){if(O.metalness.value=D.metalness,D.metalnessMap)O.metalnessMap.value=D.metalnessMap,Z(D.metalnessMap,O.metalnessMapTransform);if(O.roughness.value=D.roughness,D.roughnessMap)O.roughnessMap.value=D.roughnessMap,Z(D.roughnessMap,O.roughnessMapTransform);if(D.envMap)O.envMapIntensity.value=D.envMapIntensity}function F(O,D,V){if(O.ior.value=D.ior,D.diffuseRoughness>0){if(O.diffuseRoughness.value=D.diffuseRoughness,D.diffuseRoughnessMap)O.diffuseRoughnessMap.value=D.diffuseRoughnessMap,Z(D.diffuseRoughnessMap,O.diffuseRoughnessMapTransform)}if(D.sheen>0){if(O.sheenColor.value.copy(D.sheenColor).multiplyScalar(D.sheen),O.sheenRoughness.value=D.sheenRoughness,D.sheenColorMap)O.sheenColorMap.value=D.sheenColorMap,Z(D.sheenColorMap,O.sheenColorMapTransform);if(D.sheenRoughnessMap)O.sheenRoughnessMap.value=D.sheenRoughnessMap,Z(D.sheenRoughnessMap,O.sheenRoughnessMapTransform)}if(D.clearcoat>0){if(O.clearcoat.value=D.clearcoat,O.clearcoatRoughness.value=D.clearcoatRoughness,D.clearcoatMap)O.clearcoatMap.value=D.clearcoatMap,Z(D.clearcoatMap,O.clearcoatMapTransform);if(D.clearcoatRoughnessMap)O.clearcoatRoughnessMap.value=D.clearcoatRoughnessMap,Z(D.clearcoatRoughnessMap,O.clearcoatRoughnessMapTransform);if(D.clearcoatNormalMap){if(O.clearcoatNormalMap.value=D.clearcoatNormalMap,Z(D.clearcoatNormalMap,O.clearcoatNormalMapTransform),O.clearcoatNormalScale.value.copy(D.clearcoatNormalScale),D.side===eJ)O.clearcoatNormalScale.value.negate()}}if(D.dispersion>0)O.dispersion.value=D.dispersion;if(D.retroreflectivity>0)O.retroreflectivity.value=D.retroreflectivity;if(D.iridescence>0){if(O.iridescence.value=D.iridescence,O.iridescenceIOR.value=D.iridescenceIOR,O.iridescenceThicknessMinimum.value=D.iridescenceThicknessMinimum,O.iridescenceThicknessMaximum.value=D.iridescenceThicknessMaximum,D.iridescenceMap)O.iridescenceMap.value=D.iridescenceMap,Z(D.iridescenceMap,O.iridescenceMapTransform);if(D.iridescenceThicknessMap)O.iridescenceThicknessMap.value=D.iridescenceThicknessMap,Z(D.iridescenceThicknessMap,O.iridescenceThicknessMapTransform)}if(D.transmission>0){if(O.transmission.value=D.transmission,O.transmissionSamplerMap.value=V.texture,O.transmissionSamplerSize.value.set(V.width,V.height),D.transmissionMap)O.transmissionMap.value=D.transmissionMap,Z(D.transmissionMap,O.transmissionMapTransform);if(O.thickness.value=D.thickness,D.thicknessMap)O.thicknessMap.value=D.thicknessMap,Z(D.thicknessMap,O.thicknessMapTransform);O.attenuationDistance.value=D.attenuationDistance,O.attenuationColor.value.copy(D.attenuationColor)}if(D.anisotropy>0){if(O.anisotropyVector.value.set(D.anisotropy*Math.cos(D.anisotropyRotation),D.anisotropy*Math.sin(D.anisotropyRotation)),D.anisotropyMap)O.anisotropyMap.value=D.anisotropyMap,Z(D.anisotropyMap,O.anisotropyMapTransform)}if(O.specularIntensity.value=D.specularIntensity,O.specularColor.value.copy(D.specularColor),D.specularColorMap)O.specularColorMap.value=D.specularColorMap,Z(D.specularColorMap,O.specularColorMapTransform);if(D.specularIntensityMap)O.specularIntensityMap.value=D.specularIntensityMap,Z(D.specularIntensityMap,O.specularIntensityMapTransform)}function q(O,D){if(D.matcap)O.matcap.value=D.matcap}function R(O,D){let V=Q.get(D).light;O.referencePosition.value.setFromMatrixPosition(V.matrixWorld),O.nearDistance.value=V.shadow.camera.near,O.farDistance.value=V.shadow.camera.far}return{refreshFogUniforms:$,refreshMaterialUniforms:W}}function wR(J,Q,Z,$){let W={},K={};function H(V,L){let B=L.program;$.uniformBlockBinding(V,B,W[V.id])}function X(V,L){let B=W[V.id];if(B===void 0)q(V),B=Y(V),W[V.id]=B,V.addEventListener("dispose",O);let _=L.program;$.updateUBOMapping(V,_);let k=Q.render.frame;if(K[V.id]!==k)U(V),K[V.id]=k}function Y(V){let L=J.createBuffer(),B=V.__size,_=V.usage;return J.bindBuffer(J.UNIFORM_BUFFER,L),J.bufferData(J.UNIFORM_BUFFER,B,_),J.bindBuffer(J.UNIFORM_BUFFER,null),L}function U(V){let L=W[V.id],B=V.uniforms,_=V.__cache;J.bindBuffer(J.UNIFORM_BUFFER,L);for(let k=0,M=B.length;k<M;k++){let I=B[k];if(Array.isArray(I))for(let A=0,j=I.length;A<j;A++)E(I[A],k,A,_);else E(I,k,0,_)}J.bindBuffer(J.UNIFORM_BUFFER,null)}function E(V,L,B,_){if(N(V,L,B,_)===!0){let{__offset:k,value:M}=V;if(Array.isArray(M)){let I=0;for(let A=0;A<M.length;A++){let j=M[A],S=R(j,!0);G(j,V.__data,I),I+=S.storage/Float32Array.BYTES_PER_ELEMENT}}else G(M,V.__data,0);J.bufferSubData(J.UNIFORM_BUFFER,k,V.__data)}}function G(V,L,B){if(typeof V==="number"||typeof V==="boolean")L[B]=V;else if(V.isMatrix3)L[B]=V.elements[0],L[B+1]=V.elements[1],L[B+2]=V.elements[2],L[B+3]=0,L[B+4]=V.elements[3],L[B+5]=V.elements[4],L[B+6]=V.elements[5],L[B+7]=0,L[B+8]=V.elements[6],L[B+9]=V.elements[7],L[B+10]=V.elements[8],L[B+11]=0;else if(ArrayBuffer.isView(V))L.set(V.subarray(0,L.length-B),B);else V.toArray(L,B)}function N(V,L,B,_){let k=V.value,M=L+"_"+B;if(Array.isArray(k)){if(_[M]===void 0)_[M]=[];let I=_[M],A=!1;for(let j=0;j<k.length;j++)if(F(k[j],I,j)===!0)A=!0;return A}return F(k,_,M)}function F(V,L,B){if(L[B]===void 0){if(typeof V==="number"||typeof V==="boolean")L[B]=V;else if(ArrayBuffer.isView(V))L[B]=V.slice();else L[B]=V.clone();return!0}else{let _=L[B];if(typeof V==="number"||typeof V==="boolean"){if(_!==V)return L[B]=V,!0}else if(ArrayBuffer.isView(V))return!0;else if(_.equals(V)===!1)return _.copy(V),!0}return!1}function q(V){let L=V.uniforms,B=0,_=16;for(let M=0,I=L.length;M<I;M++){let A=Array.isArray(L[M])?L[M]:[L[M]];for(let j=0,S=A.length;j<S;j++){let v=A[j],f=Array.isArray(v.value)?v.value:[v.value],y=Array.isArray(L[M])||Array.isArray(v.value),m=B;for(let h=0,e=f.length;h<e;h++){let c=f[h],i=R(c,y),G0=B%_,U0=G0%i.boundary,o=G0+U0;if(B+=U0,o!==0&&_-o<i.storage)B+=_-o;if(h===0)m=B;B+=i.storage}let s=v.type==="int"?Int32Array:v.type==="uint"?Uint32Array:Float32Array;v.__data=new s((B-m)/Float32Array.BYTES_PER_ELEMENT),v.__offset=m}}let k=B%_;if(k>0)B+=_-k;return V.__size=B,V.__cache={},this}function R(V,L){let B={boundary:0,storage:0};if(typeof V==="number"||typeof V==="boolean")B.boundary=4,B.storage=4;else if(V.isVector2)B.boundary=8,B.storage=8;else if(V.isVector3||V.isColor)B.boundary=16,B.storage=12;else if(V.isVector4)B.boundary=16,B.storage=16;else if(V.isMatrix3)B.boundary=16,B.storage=48;else if(V.isMatrix4)B.boundary=16,B.storage=64;else if(V.isTexture)k0("WebGLRenderer: Texture samplers can not be part of an uniforms group.");else if(ArrayBuffer.isView(V))B.boundary=16,B.storage=V.byteLength;else k0("WebGLRenderer: Unsupported uniform value type.",V);if(L===!0)B.boundary=16,B.storage=Math.ceil(B.storage/16)*16;return B}function O(V){let L=V.target;L.removeEventListener("dispose",O),J.deleteBuffer(W[L.id]),delete W[L.id],delete K[L.id]}function D(){for(let V in W)J.deleteBuffer(W[V]);W={},K={}}return{bind:H,update:X,dispose:D}}var SR=new Uint16Array([12469,15057,12620,14925,13266,14620,13807,14376,14323,13990,14545,13625,14713,13328,14840,12882,14931,12528,14996,12233,15039,11829,15066,11525,15080,11295,15085,10976,15082,10705,15073,10495,13880,14564,13898,14542,13977,14430,14158,14124,14393,13732,14556,13410,14702,12996,14814,12596,14891,12291,14937,11834,14957,11489,14958,11194,14943,10803,14921,10506,14893,10278,14858,9960,14484,14039,14487,14025,14499,13941,14524,13740,14574,13468,14654,13106,14743,12678,14818,12344,14867,11893,14889,11509,14893,11180,14881,10751,14852,10428,14812,10128,14765,9754,14712,9466,14764,13480,14764,13475,14766,13440,14766,13347,14769,13070,14786,12713,14816,12387,14844,11957,14860,11549,14868,11215,14855,10751,14825,10403,14782,10044,14729,9651,14666,9352,14599,9029,14967,12835,14966,12831,14963,12804,14954,12723,14936,12564,14917,12347,14900,11958,14886,11569,14878,11247,14859,10765,14828,10401,14784,10011,14727,9600,14660,9289,14586,8893,14508,8533,15111,12234,15110,12234,15104,12216,15092,12156,15067,12010,15028,11776,14981,11500,14942,11205,14902,10752,14861,10393,14812,9991,14752,9570,14682,9252,14603,8808,14519,8445,14431,8145,15209,11449,15208,11451,15202,11451,15190,11438,15163,11384,15117,11274,15055,10979,14994,10648,14932,10343,14871,9936,14803,9532,14729,9218,14645,8742,14556,8381,14461,8020,14365,7603,15273,10603,15272,10607,15267,10619,15256,10631,15231,10614,15182,10535,15118,10389,15042,10167,14963,9787,14883,9447,14800,9115,14710,8665,14615,8318,14514,7911,14411,7507,14279,7198,15314,9675,15313,9683,15309,9712,15298,9759,15277,9797,15229,9773,15166,9668,15084,9487,14995,9274,14898,8910,14800,8539,14697,8234,14590,7790,14479,7409,14367,7067,14178,6621,15337,8619,15337,8631,15333,8677,15325,8769,15305,8871,15264,8940,15202,8909,15119,8775,15022,8565,14916,8328,14804,8009,14688,7614,14569,7287,14448,6888,14321,6483,14088,6171,15350,7402,15350,7419,15347,7480,15340,7613,15322,7804,15287,7973,15229,8057,15148,8012,15046,7846,14933,7611,14810,7357,14682,7069,14552,6656,14421,6316,14251,5948,14007,5528,15356,5942,15356,5977,15353,6119,15348,6294,15332,6551,15302,6824,15249,7044,15171,7122,15070,7050,14949,6861,14818,6611,14679,6349,14538,6067,14398,5651,14189,5311,13935,4958,15359,4123,15359,4153,15356,4296,15353,4646,15338,5160,15311,5508,15263,5829,15188,6042,15088,6094,14966,6001,14826,5796,14678,5543,14527,5287,14377,4985,14133,4586,13869,4257,15360,1563,15360,1642,15358,2076,15354,2636,15341,3350,15317,4019,15273,4429,15203,4732,15105,4911,14981,4932,14836,4818,14679,4621,14517,4386,14359,4156,14083,3795,13808,3437,15360,122,15360,137,15358,285,15355,636,15344,1274,15322,2177,15281,2765,15215,3223,15120,3451,14995,3569,14846,3567,14681,3466,14511,3305,14344,3121,14037,2800,13753,2467,15360,0,15360,1,15359,21,15355,89,15346,253,15325,479,15287,796,15225,1148,15133,1492,15008,1749,14856,1882,14685,1886,14506,1783,14324,1608,13996,1398,13702,1183]),V8=null;function jR(){if(V8===null)V8=new X9(SR,16,16,Q6,D9),V8.name="DFG_LUT",V8.minFilter=dJ,V8.magFilter=dJ,V8.wrapS=IQ,V8.wrapT=IQ,V8.generateMipmaps=!1,V8.needsUpdate=!0;return V8}class SK{constructor(J={}){let{canvas:Q=PX(),context:Z=null,depth:$=!0,stencil:W=!1,alpha:K=!1,antialias:H=!1,premultipliedAlpha:X=!0,preserveDrawingBuffer:Y=!1,powerPreference:U="default",failIfMajorPerformanceCaveat:E=!1,reversedDepthBuffer:G=!1,outputBufferType:N=h9}=J;this.isWebGLRenderer=!0;let F;if(Z!==null){if(typeof WebGLRenderingContext<"u"&&Z instanceof WebGLRenderingContext)throw Error("THREE.WebGLRenderer: WebGL 1 is not supported since r163.");F=Z.getContextAttributes().alpha}else F=K;let q=N,R=new Set([r$,a$,o$]),O=new Set([h9,e9,k7,e8,s$,i$]),D=new Uint32Array(4),V=new Int32Array(4),L={textures:[],min:[],max:[],resolution:[],intensity:[]},B=null,_=null,k=[],M=[],I=null;this.domElement=Q,this.debug={checkShaderErrors:!0,diagnostics:{keywords:!1},onShaderError:null},this.autoClear=!0,this.autoClearColor=!0,this.autoClearDepth=!0,this.autoClearStencil=!0,this.sortObjects=!0,this.clippingPlanes=[],this.localClippingEnabled=!1,this.toneMapping=k9,this.toneMappingExposure=1,this.transmissionResolutionScale=1;let A=this,j=!1,S=null,v=null,f=null,y=null;this._outputColorSpace=SQ;let m=0,s=0,h=null,e=-1,c=null,i=new HJ,G0=new HJ,U0=null,o=new S0(0),$0=0,R0=Q.width,p0=Q.height,b0=1,A0=null,XJ=null,t0=new HJ(0,0,R0,p0),c0=new HJ(0,0,R0,p0),UJ=!1,K0=new T8,N0=new y7,M0=!1,T0=!1,v0=new u0,d0=new C,y0=new HJ,o0={background:null,fog:null,environment:null,overrideMaterial:null,isScene:!0},$J=!1;function OJ(){return h===null?b0:1}let p=Z;function hJ(P,g){return Q.getContext(P,g)}let w0,PJ,V0,RJ,s0,r0,TJ,w,z,l,X0,W0,F0,E0,t,Q0,b,Y0,T,u,a,H0,L0;try{let P={alpha:!0,depth:$,stencil:W,antialias:H,premultipliedAlpha:X,preserveDrawingBuffer:Y,powerPreference:U,failIfMajorPerformanceCaveat:E};if("setAttribute"in Q)Q.setAttribute("data-engine",`three.js r${wH}`);if(Q.addEventListener("webglcontextlost",O0,!1),Q.addEventListener("webglcontextrestored",WJ,!1),Q.addEventListener("webglcontextcreationerror",g0,!1),p===null){if(p=hJ("webgl2",P),p===null)if(hJ("webgl2"))throw Error("THREE.WebGLRenderer: Error creating WebGL context with your selected attributes.");else throw Error("THREE.WebGLRenderer: Error creating WebGL context.")}z0()}catch(P){throw Q.removeEventListener("webglcontextlost",O0,!1),Q.removeEventListener("webglcontextrestored",WJ,!1),Q.removeEventListener("webglcontextcreationerror",g0,!1),m0("WebGLRenderer: "+P.message),P}function z0(){if(w0=new uO(p),w0.init(),a=new rN(p,w0),PJ=new vO(p,w0,J,a),V0=new _R(p,w0),PJ.reversedDepthBuffer&&G)V0.buffers.depth.setReversed(!0);v=p.createFramebuffer(),f=p.createFramebuffer(),y=p.createFramebuffer(),RJ=new sO(p),s0=new GR,r0=new PR(p,w0,V0,s0,PJ,a,RJ),TJ=new dO(A),w=new nq(p),H0=new SO(p,w),z=new cO(p,w,RJ,H0),l=new oO(p,z,w,H0,RJ),Y0=new iO(p,PJ,r0),t=new fO(s0),X0=new UR(A,TJ,w0,PJ,H0,t),W0=new TR(A,s0),F0=new ER,E0=new RR(w0),b=new wO(A,TJ,V0,l,F,X),Q0=new zR(A,l,PJ),L0=new wR(p,RJ,PJ,V0),T=new jO(p,w0,RJ),u=new nO(p,w0,RJ),RJ.programs=X0.programs,A.capabilities=PJ,A.extensions=w0,A.properties=s0,A.renderLists=F0,A.shadowMap=Q0,A.state=V0,A.info=RJ}if(q!==h9)I=new rO(q,Q.width,Q.height,H,$,W);let f0=new eN(A,p);this.xr=f0,this.getContext=function(){return p},this.getContextAttributes=function(){return p.getContextAttributes()},this.forceContextLoss=function(){let P=w0.get("WEBGL_lose_context");if(P)P.loseContext()},this.forceContextRestore=function(){let P=w0.get("WEBGL_lose_context");if(P)P.restoreContext()},this.getPixelRatio=function(){return b0},this.setPixelRatio=function(P){if(P===void 0||P===b0)return;b0=P,this.setSize(R0,p0,!1)},this.getSize=function(P){return P.set(R0,p0)},this.setSize=function(P,g,r=!0){if(f0.isPresenting){k0("WebGLRenderer: Can't change size while VR device is presenting.");return}if(R0=P,p0=g,Q.width=Math.floor(P*b0),Q.height=Math.floor(g*b0),r===!0)Q.style.width=P+"px",Q.style.height=g+"px";if(I!==null)I.setSize(Q.width,Q.height);this.setViewport(0,0,P,g)},this.getDrawingBufferSize=function(P){return P.set(R0*b0,p0*b0).floor()},this.setDrawingBufferSize=function(P,g,r){if(R0=P,p0=g,b0=r,Q.width=Math.floor(P*r),Q.height=Math.floor(g*r),I!==null)I.setSize(Q.width,Q.height);this.setViewport(0,0,P,g)},this.setEffects=function(P){if(q===h9){m0("WebGLRenderer: setEffects() requires outputBufferType set to HalfFloatType or FloatType.");return}if(P){for(let g=0;g<P.length;g++)if(P[g].isOutputPass===!0){k0("WebGLRenderer: OutputPass is not needed in setEffects(). Tone mapping and color space conversion are applied automatically.");break}}I.setEffects(P||[])},this.getCurrentViewport=function(P){return P.copy(i)},this.getViewport=function(P){return P.copy(t0)},this.setViewport=function(P,g,r,d){if(P.isVector4)t0.set(P.x,P.y,P.z,P.w);else t0.set(P,g,r,d);V0.viewport(i.copy(t0).multiplyScalar(OJ()).round())},this.getScissor=function(P){return P.copy(c0)},this.setScissor=function(P,g,r,d){if(P.isVector4)c0.set(P.x,P.y,P.z,P.w);else c0.set(P,g,r,d);V0.scissor(G0.copy(c0).multiplyScalar(OJ()).round())},this.getScissorTest=function(){return UJ},this.setScissorTest=function(P){V0.setScissorTest(UJ=P)},this.setOpaqueSort=function(P){A0=P},this.setTransparentSort=function(P){XJ=P},this.getClearColor=function(P){return P.copy(b.getClearColor())},this.setClearColor=function(){b.setClearColor(...arguments)},this.getClearAlpha=function(){return b.getClearAlpha()},this.setClearAlpha=function(){b.setClearAlpha(...arguments)},this.clear=function(P=!0,g=!0,r=!0){let d=0;if(P){let n=!1;if(h!==null){let B0=h.texture.format;n=R.has(B0)}if(n){let B0=h.texture.type,h0=O.has(B0),I0=b.getClearColor(),j0=b.getClearAlpha(),n0=I0.r,e0=I0.g,qJ=I0.b;if(h0)D[0]=n0,D[1]=e0,D[2]=qJ,D[3]=j0,p.clearBufferuiv(p.COLOR,0,D);else V[0]=n0,V[1]=e0,V[2]=qJ,V[3]=j0,p.clearBufferiv(p.COLOR,0,V)}else d|=p.COLOR_BUFFER_BIT}if(g)d|=p.DEPTH_BUFFER_BIT,this.state.buffers.depth.setMask(!0);if(r)d|=p.STENCIL_BUFFER_BIT,this.state.buffers.stencil.setMask(4294967295);if(d!==0)p.clear(d)},this.clearColor=function(){this.clear(!0,!1,!1)},this.clearDepth=function(){this.clear(!1,!0,!1)},this.clearStencil=function(){this.clear(!1,!1,!0)},this.setNodesHandler=function(P){P.setRenderer(this),S=P},this.dispose=function(){if(Q.removeEventListener("webglcontextlost",O0,!1),Q.removeEventListener("webglcontextrestored",WJ,!1),Q.removeEventListener("webglcontextcreationerror",g0,!1),I!==null)I.dispose();b.dispose(),F0.dispose(),E0.dispose(),r0.dispose(),s0.dispose(),TJ.dispose(),l.dispose(),z.dispose(),H0.dispose(),L0.dispose(),X0.dispose(),f0.dispose(),f0.removeEventListener("sessionstart",D6),f0.removeEventListener("sessionend",O6),H8.stop()};function O0(P){P.preventDefault(),B7("WebGLRenderer: Context Lost."),j=!0}function WJ(){B7("WebGLRenderer: Context Restored."),j=!1;let P=RJ.autoReset,g=Q0.enabled,r=Q0.autoUpdate,d=Q0.needsUpdate,n=Q0.type;z0(),RJ.autoReset=P,Q0.enabled=g,Q0.autoUpdate=r,Q0.needsUpdate=d,Q0.type=n}function g0(P){m0("WebGLRenderer: A WebGL context could not be created. Reason: ",P.statusMessage)}function _0(P){let g=P.target;g.removeEventListener("dispose",_0),KJ(g)}function KJ(P){QJ(P),s0.remove(P)}function QJ(P){let g=s0.get(P).programs;if(g!==void 0){if(g.forEach(function(r){X0.releaseProgram(r)}),P.isShaderMaterial||P.isNodeMaterial)X0.releaseShaderCache(P)}}this.renderBufferDirect=function(P,g,r,d,n,B0){if(g===null)g=o0;let h0=n.isMesh&&n.matrixWorld.determinantAffine()<0,I0=R9(P,g,r,d,n);V0.setMaterial(d,h0);let j0=r.index,n0=1;if(d.wireframe===!0){if(j0=z.getWireframeAttribute(r),j0===void 0)return;n0=2}let e0=r.drawRange,qJ=r.attributes.position,l0=e0.start*n0,GJ=(e0.start+e0.count)*n0;if(B0!==null)l0=Math.max(l0,B0.start*n0),GJ=Math.min(GJ,(B0.start+B0.count)*n0);if(j0!==null)l0=Math.max(l0,0),GJ=Math.min(GJ,j0.count);else if(qJ!==void 0&&qJ!==null)l0=Math.max(l0,0),GJ=Math.min(GJ,qJ.count);let yJ=GJ-l0;if(yJ<0||yJ===1/0)return;H0.setup(n,d,I0,r,j0);let AJ,_J=T;if(j0!==null)AJ=w.get(j0),_J=u,_J.setIndex(AJ);if(n.isMesh)if(d.wireframe===!0)V0.setLineWidth(d.wireframeLinewidth*OJ()),_J.setMode(p.LINES);else _J.setMode(p.TRIANGLES);else if(n.isLine){let Z9=d.linewidth;if(Z9===void 0)Z9=1;if(V0.setLineWidth(Z9*OJ()),n.isLineSegments)_J.setMode(p.LINES);else if(n.isLineLoop)_J.setMode(p.LINE_LOOP);else _J.setMode(p.LINE_STRIP)}else if(n.isPoints)_J.setMode(p.POINTS);else if(n.isSprite)_J.setMode(p.TRIANGLES);if(n.isBatchedMesh)if(!w0.get("WEBGL_multi_draw")){let{_multiDrawStarts:Z9,_multiDrawCounts:x0,_multiDrawCount:N9}=n,VJ=j0?w.get(j0).bytesPerElement:1,V6=s0.get(d).currentProgram.getUniforms();for(let $9=0;$9<N9;$9++)V6.setValue(p,"_gl_DrawID",$9),_J.render(Z9[$9]/VJ,x0[$9])}else _J.renderMultiDraw(n._multiDrawStarts,n._multiDrawCounts,n._multiDrawCount);else if(n.isInstancedMesh)_J.renderInstances(l0,yJ,n.count);else if(r.isInstancedBufferGeometry){let Z9=r._maxInstanceCount!==void 0?r._maxInstanceCount:1/0,x0=Math.min(r.instanceCount,Z9);_J.renderInstances(l0,yJ,x0)}else _J.render(l0,yJ)};function G9(P,g,r,d){if(S!==null&&P.isNodeMaterial)S.setObject(d,P);if(M0===!0)t.setState(P,r,!1);if(P.transparent===!0&&P.side===aJ&&P.forceSinglePass===!1)P.side=eJ,P.needsUpdate=!0,m8(P,g,d),P.side=p6,P.needsUpdate=!0,m8(P,g,d),P.side=aJ;else m8(P,g,d)}this.compile=function(P,g,r=null){if(r===null)r=P;if(S!==null)S.renderStart(P,g,r);if(_=E0.get(r),_.init(g),M.push(_),r.traverseVisible(function(n){if(n.isLight&&n.layers.test(g.layers)){if(_.pushLight(n),n.castShadow)_.pushShadow(n)}}),P!==r)P.traverseVisible(function(n){if(n.isLight&&n.layers.test(g.layers)){if(_.pushLight(n),n.castShadow)_.pushShadow(n)}});if(_.setupLights(),S!==null)S.updateLights(_.state.lightsArray);if(T0=this.localClippingEnabled,M0=t.init(this.clippingPlanes,T0),M0===!0)t.setGlobalState(this.clippingPlanes,g);if(S!==null)Q0.render(_.state.shadowsArray,r,g);let d=new Set;if(P.traverse(function(n){if(!(n.isMesh||n.isPoints||n.isLine||n.isSprite))return;let B0=n.material;if(B0)if(Array.isArray(B0))for(let h0=0;h0<B0.length;h0++){let I0=B0[h0];G9(I0,r,g,n),d.add(I0)}else G9(B0,r,g,n),d.add(B0)}),_=M.pop(),S!==null)S.renderEnd();return d},this.compileAsync=function(P,g,r=null){let d=this.compile(P,g,r);return new Promise((n)=>{function B0(){if(d.forEach(function(h0){let j0=s0.get(h0).currentProgram;if(j0===void 0||j0.isReady())d.delete(h0)}),d.size===0){n(P);return}setTimeout(B0,10)}if(w0.get("KHR_parallel_shader_compile")!==null)B0();else setTimeout(B0,10)})};let q6=null;function fZ(P){if(q6)q6(P)}function D6(){H8.stop()}function O6(){H8.start()}let H8=new yN;if(H8.setAnimationLoop(fZ),typeof self<"u")H8.setContext(self);this.setAnimationLoop=function(P){q6=P,f0.setAnimationLoop(P),P===null?H8.stop():H8.start()},f0.addEventListener("sessionstart",D6),f0.addEventListener("sessionend",O6),this.render=function(P,g){if(g!==void 0&&g.isCamera!==!0){m0("WebGLRenderer.render: camera is not an instance of THREE.Camera.");return}if(j===!0)return;if(S!==null)S.renderStart(P,g);let r=f0.enabled===!0&&f0.isPresenting===!0,d=I!==null&&(h===null||r)&&I.begin(A,h);if(P.matrixWorldAutoUpdate===!0)P.updateMatrixWorld();if(g.parent===null&&g.matrixWorldAutoUpdate===!0)g.updateMatrixWorld();if(f0.enabled===!0&&f0.isPresenting===!0&&(I===null||I.isCompositing()===!1)){if(f0.cameraAutoUpdate===!0)f0.updateCamera(g);g=f0.getCamera()}if(P.isScene===!0)P.onBeforeRender(A,P,g,h);if(_=E0.get(P,M.length),_.init(g),_.state.textureUnits=r0.getTextureUnits(),M.push(_),v0.multiplyMatrices(g.projectionMatrix,g.matrixWorldInverse),g.isArrayCamera)N0.setFromArrayCamera(g);else K0.setFromProjectionMatrix(v0,vW,g.reversedDepth);if(T0=this.localClippingEnabled,M0=t.init(this.clippingPlanes,T0),B=F0.get(P,k.length),B.init(),k.push(B),this.info.render.frame++,f0.enabled===!0&&f0.isPresenting===!0){let h0=A.xr.getDepthSensingMesh();if(h0!==null)g8(h0,g,-1/0,A.sortObjects)}if(g8(P,g,0,A.sortObjects),B.finish(),S!==null)S.updateLights(_.state.lightsArray);if(A.sortObjects===!0)B.sort(A0,XJ);if($J=f0.enabled===!1||f0.isPresenting===!1||f0.hasDepthSensing()===!1,$J)b.addToRenderList(B,P);if(this.info.autoReset===!0)this.info.reset();if(M0===!0)t.beginShadows();let n=_.state.shadowsArray;if(Q0.render(n,P,g),M0===!0)t.endShadows();if((d&&I.hasRenderPass())===!1){let{opaque:h0,transmissive:I0}=B;if(_.setupLights(),g.isArrayCamera){let j0=g.cameras;if(I0.length>0)for(let n0=0,e0=j0.length;n0<e0;n0++){let qJ=j0[n0];a6(h0,I0,P,qJ)}if($J)b.render(P);for(let n0=0,e0=j0.length;n0<e0;n0++){let qJ=j0[n0];M6(B,P,qJ,qJ.viewport)}}else{if(I0.length>0)a6(h0,I0,P,g);if($J)b.render(P);M6(B,P,g)}}if(h!==null&&s===0)r0.updateMultisampleRenderTarget(h),r0.updateRenderTargetMipmap(h);if(d)I.end(A);if(P.isScene===!0)P.onAfterRender(A,P,g);if(H0.resetDefaultState(),e=-1,c=null,M.pop(),M.length>0){if(_=M[M.length-1],r0.setTextureUnits(_.state.textureUnits),M0===!0)t.setGlobalState(A.clippingPlanes,_.state.camera)}else _=null;if(k.pop(),k.length>0)B=k[k.length-1];else B=null;if(S!==null)S.renderEnd()};function g8(P,g,r,d){if(P.visible===!1)return;if(P.layers.test(g.layers)){if(P.isGroup)r=P.renderOrder;else if(P.isLOD){if(P.autoUpdate===!0)P.update(g)}else if(P.isLight){if(_.pushLight(P),P.castShadow)_.pushShadow(P)}else if(P.isSprite){let h0=g.isArrayCamera?N0:K0;if(!P.frustumCulled||P.intersectsFrustum(h0)){if(d)y0.setFromMatrixPosition(P.matrixWorld).applyMatrix4(v0);let I0=l.update(P),j0=P.material;if(j0.visible)B.push(P,I0,j0,r,y0.z,null,g)}}else if(P.isMesh||P.isLine||P.isPoints){let h0=g.isArrayCamera?N0:K0;if(!P.frustumCulled||P.intersectsFrustum(h0)){let I0=l.update(P),j0=P.material;if(d){if(P.boundingSphere!==void 0){if(P.boundingSphere===null)P.computeBoundingSphere();y0.copy(P.boundingSphere.center)}else{if(I0.boundingSphere===null)I0.computeBoundingSphere();y0.copy(I0.boundingSphere.center)}y0.applyMatrix4(P.matrixWorld).applyMatrix4(v0)}if(Array.isArray(j0)){let n0=I0.groups;for(let e0=0,qJ=n0.length;e0<qJ;e0++){let l0=n0[e0],GJ=j0[l0.materialIndex];if(GJ&&GJ.visible)B.push(P,I0,GJ,r,y0.z,l0,g)}}else if(j0.visible)B.push(P,I0,j0,r,y0.z,null,g)}}}let B0=P.children;for(let h0=0,I0=B0.length;h0<I0;h0++)g8(B0[h0],g,r,d)}function M6(P,g,r,d){let{opaque:n,transmissive:B0,transparent:h0}=P;if(_.setupLightsView(r),M0===!0)t.setGlobalState(A.clippingPlanes,r);if(d)V0.viewport(i.copy(d));if(n.length>0)R6(n,g,r);if(B0.length>0)R6(B0,g,r);if(h0.length>0)R6(h0,g,r);V0.buffers.depth.setTest(!0),V0.buffers.depth.setMask(!0),V0.buffers.color.setMask(!0),V0.setPolygonOffset(!1)}function a6(P,g,r,d){if((r.isScene===!0?r.overrideMaterial:null)!==null)return;if(_.state.transmissionRenderTarget[d.id]===void 0){let l0=w0.has("EXT_color_buffer_half_float")||w0.has("EXT_color_buffer_float");_.state.transmissionRenderTarget[d.id]=new CJ(1,1,{generateMipmaps:!0,type:l0?D9:h9,minFilter:m6,samples:Math.max(4,PJ.samples),stencilBuffer:W,resolveDepthBuffer:!1,resolveStencilBuffer:!1,storeMultisampledDepthBuffer:!1,storeMultisampledStencilBuffer:!1,colorSpace:NJ.workingColorSpace})}let B0=_.state.transmissionRenderTarget[d.id],h0=d.viewport||i;B0.setSize(h0.z*A.transmissionResolutionScale,h0.w*A.transmissionResolutionScale);let I0=A.getRenderTarget(),j0=A.getActiveCubeFace(),n0=A.getActiveMipmapLevel();if(A.setRenderTarget(B0),A.getClearColor(o),$0=A.getClearAlpha(),$0<1)A.setClearColor(16777215,0.5);if(A.clear(),$J)b.render(r);let e0=A.toneMapping;A.toneMapping=k9;let qJ=d.viewport;if(d.viewport!==void 0)d.viewport=void 0;if(_.setupLightsView(d),M0===!0)t.setGlobalState(A.clippingPlanes,d);if(R6(P,r,d),r0.updateMultisampleRenderTarget(B0),r0.updateRenderTargetMipmap(B0),w0.has("WEBGL_multisampled_render_to_texture")===!1){let l0=!1;for(let GJ=0,yJ=g.length;GJ<yJ;GJ++){let AJ=g[GJ],{object:_J,geometry:Z9,material:x0,group:N9}=AJ;if(x0.side===aJ&&_J.layers.test(d.layers)){let VJ=x0.side;x0.side=eJ,x0.needsUpdate=!0,e7(_J,r,d,Z9,x0,N9),x0.side=VJ,x0.needsUpdate=!0,l0=!0}}if(l0===!0)r0.updateMultisampleRenderTarget(B0),r0.updateRenderTargetMipmap(B0)}if(A.setRenderTarget(I0,j0,n0),A.setClearColor(o,$0),qJ!==void 0)d.viewport=qJ;A.toneMapping=e0}function R6(P,g,r){let d=g.isScene===!0?g.overrideMaterial:null;for(let n=0,B0=P.length;n<B0;n++){let h0=P[n],{object:I0,geometry:j0,group:n0}=h0,e0=h0.material;if(e0.allowOverride===!0&&d!==null)e0=d;if(I0.layers.test(r.layers))e7(I0,g,r,j0,e0,n0)}}function e7(P,g,r,d,n,B0){if(S!==null&&n.isNodeMaterial)S.setObject(P,n);if(P.onBeforeRender(A,g,r,d,n,B0),P.modelViewMatrix.multiplyMatrices(r.matrixWorldInverse,P.matrixWorld),P.normalMatrix.getNormalMatrix(P.modelViewMatrix),n.onBeforeRender(A,g,r,d,P,B0),n.transparent===!0&&n.side===aJ&&n.forceSinglePass===!1)n.side=eJ,n.needsUpdate=!0,A.renderBufferDirect(r,g,d,n,P,B0),n.side=p6,n.needsUpdate=!0,A.renderBufferDirect(r,g,d,n,P,B0),n.side=aJ;else A.renderBufferDirect(r,g,d,n,P,B0);P.onAfterRender(A,g,r,d,n,B0)}function JQ(P){let g=0;for(let r of P)if(r.texture!==null)g++;return g}function m8(P,g,r){if(g.isScene!==!0)g=o0;let d=s0.get(P),n=_.state.lights,B0=_.state.shadowsArray,h0=n.state.version,I0=X0.getParameters(P,n.state,B0,g,r,_.state.lightProbeGridArray),j0=X0.getProgramCacheKey(I0),n0=d.programs;d.environment=P.isMeshStandardMaterial||P.isMeshLambertMaterial||P.isMeshPhongMaterial?g.environment:null,d.fog=g.fog;let e0=P.isMeshStandardMaterial||P.isMeshLambertMaterial&&!P.envMap||P.isMeshPhongMaterial&&!P.envMap;if(d.envMap=TJ.get(P.envMap||d.environment,e0),d.envMapRotation=d.environment!==null&&P.envMap===null?g.environmentRotation:P.envMapRotation,n0===void 0)P.addEventListener("dispose",_0),n0=new Map,d.programs=n0,d.programVariants=new Map;let qJ=n0.get(j0);if(qJ!==void 0){if(d.currentProgram===qJ&&d.lightsStateVersion===h0)return l8(P,I0),qJ}else{if(I0.uniforms=X0.getUniforms(P),S!==null&&P.isNodeMaterial)S.build(P,r,I0);P.onBeforeCompile(I0,A),qJ=X0.acquireProgram(I0,j0),n0.set(j0,qJ),d.uniforms=I0.uniforms}let l0=d.uniforms;if(!P.isShaderMaterial&&!P.isRawShaderMaterial||P.clipping===!0)l0.clippingPlanes=t.uniform;if(l8(P,I0),d.needsLights=nE(P),d.lightsStateVersion=h0,d.needsLights)l0.ambientLightColor.value=n.state.ambient,l0.sunLights.value=n.state.sun,l0.sunLightShadows.value=n.state.sunShadow,l0.directionalLights.value=n.state.directional,l0.directionalLightShadows.value=n.state.directionalShadow,l0.spotLights.value=n.state.spot,l0.spotLightShadows.value=n.state.spotShadow,l0.rectAreaLights.value=n.state.rectArea,l0.ltc_1.value=n.state.rectAreaLTC1,l0.ltc_2.value=n.state.rectAreaLTC2,l0.pointLights.value=n.state.point,l0.pointLightShadows.value=n.state.pointShadow,l0.hemisphereLights.value=n.state.hemi,l0.sunShadowMatrix.value=n.state.sunShadowMatrix,l0.sunShadowCascade.value=n.state.sunShadowCascade,l0.directionalShadowMatrix.value=n.state.directionalShadowMatrix,l0.spotLightMatrix.value=n.state.spotLightMatrix,l0.spotLightMap.value=n.state.spotLightMap,l0.pointShadowMatrix.value=n.state.pointShadowMatrix;return d.numLightProbeGrids=JQ(_.state.lightProbeGridArray),d.currentProgram=qJ,d.uniformsList=null,qJ}function QQ(P,g,r,d,n){let B0=s0.get(P),h0=B0.currentProgram.id+","+d+","+n,I0=B0.programVariants.get(h0);if(I0===void 0)I0=m8(P,g,r),B0.programVariants.set(h0,I0);else B0.currentProgram=I0,B0.uniformsList=null,B0.outputColorSpace=d,B0.toneMapping=n;return I0}function X8(P){if(P.uniformsList===null){let g=P.currentProgram.getUniforms();P.uniformsList=BZ.seqWithValue(g.seq,P.uniforms)}return P.uniformsList}function l8(P,g){let r=s0.get(P);r.outputColorSpace=g.outputColorSpace,r.batching=g.batching,r.batchingColor=g.batchingColor,r.instancing=g.instancing,r.instancingColor=g.instancingColor,r.instancingMorph=g.instancingMorph,r.skinning=g.skinning,r.morphTargets=g.morphTargets,r.morphNormals=g.morphNormals,r.morphColors=g.morphColors,r.morphTargetsCount=g.morphTargetsCount,r.numClippingPlanes=g.numClippingPlanes,r.numIntersection=g.numClipIntersection,r.vertexAlphas=g.vertexAlphas,r.vertexTangents=g.vertexTangents,r.toneMapping=g.toneMapping}function R9(P,g,r,d,n){if(g.isScene!==!0)g=o0;r0.resetTextureUnits();let B0=g.fog,h0=d.isMeshStandardMaterial||d.isMeshLambertMaterial||d.isMeshPhongMaterial?g.environment:null,I0=h===null?A.outputColorSpace:h.isXRRenderTarget===!0?h.texture.colorSpace:NJ.workingColorSpace,j0=d.isMeshStandardMaterial||d.isMeshLambertMaterial&&!d.envMap||d.isMeshPhongMaterial&&!d.envMap,n0=TJ.get(d.envMap||h0,j0),e0=d.vertexColors===!0&&!!r.attributes.color&&r.attributes.color.itemSize===4,qJ=!!r.attributes.tangent&&(!!d.normalMap||d.anisotropy>0),l0=!!r.morphAttributes.position,GJ=!!r.morphAttributes.normal,yJ=!!r.morphAttributes.color,AJ=k9;if(d.toneMapped){if(h===null||h.isXRRenderTarget===!0)AJ=A.toneMapping}let _J=r.morphAttributes.position||r.morphAttributes.normal||r.morphAttributes.color,Z9=_J!==void 0?_J.length:0,x0=s0.get(d),N9=_.state.lights;if(M0===!0){if(T0===!0||P!==c){let kJ=P===c&&d.id===e;t.setState(d,P,kJ)}}let VJ=!1,V6=!1;if(d.version===x0.__version){if(x0.needsLights&&x0.lightsStateVersion!==N9.state.version)VJ=!0;else if(n.isBatchedMesh&&x0.batching===!1)VJ=!0;else if(!n.isBatchedMesh&&x0.batching===!0)VJ=!0;else if(n.isBatchedMesh&&x0.batchingColor===!0&&n._colorsTexture===null)VJ=!0;else if(n.isBatchedMesh&&x0.batchingColor===!1&&n._colorsTexture!==null)VJ=!0;else if(n.isInstancedMesh&&x0.instancing===!1)VJ=!0;else if(!n.isInstancedMesh&&x0.instancing===!0)VJ=!0;else if(n.isSkinnedMesh&&x0.skinning===!1)VJ=!0;else if(!n.isSkinnedMesh&&x0.skinning===!0)VJ=!0;else if(n.isInstancedMesh&&x0.instancingColor===!0&&n.instanceColor===null)VJ=!0;else if(n.isInstancedMesh&&x0.instancingColor===!1&&n.instanceColor!==null)VJ=!0;else if(n.isInstancedMesh&&x0.instancingMorph===!0&&n.morphTexture===null)VJ=!0;else if(n.isInstancedMesh&&x0.instancingMorph===!1&&n.morphTexture!==null)VJ=!0;else if(x0.envMap!==n0)VJ=!0;else if(d.fog===!0&&x0.fog!==B0)VJ=!0;else if(x0.numClippingPlanes!==void 0&&(x0.numClippingPlanes!==t.numPlanes||x0.numIntersection!==t.numIntersection))VJ=!0;else if(x0.vertexAlphas!==e0)VJ=!0;else if(x0.vertexTangents!==qJ)VJ=!0;else if(x0.morphTargets!==l0)VJ=!0;else if(x0.morphNormals!==GJ)VJ=!0;else if(x0.morphColors!==yJ)VJ=!0;else if(x0.morphTargetsCount!==Z9)VJ=!0;else if(x0.numLightProbeGrids!==JQ(_.state.lightProbeGridArray))VJ=!0;else if(x0.outputColorSpace!==I0||x0.toneMapping!==AJ)V6=!0}else VJ=!0,x0.__version=d.version;let $9=x0.currentProgram;if(VJ===!0||V6===!0){if($9=V6===!0?QQ(d,g,n,I0,AJ):m8(d,g,n),S&&d.isNodeMaterial)S.onUpdateProgram(d,$9,x0)}let yZ=!1,u8=!1,L6=!1,MJ=$9.getUniforms(),iJ=x0.uniforms;if(V0.useProgram($9.program))yZ=!0,u8=!0,L6=!0;if(d.id!==e)e=d.id,u8=!0;if(yZ||c!==P){if(V0.buffers.depth.getReversed()&&P.reversedDepth!==!0)P._reversedDepth=!0,P.updateProjectionMatrix();MJ.setValue(p,"projectionMatrix",P.projectionMatrix),MJ.setValue(p,"viewMatrix",P.matrixWorldInverse);let uJ=MJ.map.cameraPosition;if(uJ!==void 0)uJ.setValue(p,d0.setFromMatrixPosition(P.matrixWorld));if(PJ.logarithmicDepthBuffer)MJ.setValue(p,"logDepthBufFC",2/(Math.log(P.far+1)/Math.LN2));if(d.isMeshPhongMaterial||d.isMeshToonMaterial||d.isMeshLambertMaterial||d.isMeshBasicMaterial||d.isMeshStandardMaterial||d.isShaderMaterial)MJ.setValue(p,"isOrthographic",P.isOrthographicCamera===!0);if(c!==P)c=P,u8=!0,L6=!0}if(x0.needsLights){if(N9.state.sunShadowMap.length>0)MJ.setValue(p,"sunShadowMap",N9.state.sunShadowMap,r0);if(N9.state.directionalShadowMap.length>0)MJ.setValue(p,"directionalShadowMap",N9.state.directionalShadowMap,r0);if(N9.state.spotShadowMap.length>0)MJ.setValue(p,"spotShadowMap",N9.state.spotShadowMap,r0);if(N9.state.pointShadowMap.length>0)MJ.setValue(p,"pointShadowMap",N9.state.pointShadowMap,r0)}if(n.isSkinnedMesh){MJ.setOptional(p,n,"bindMatrix"),MJ.setOptional(p,n,"bindMatrixInverse");let kJ=n.skeleton;if(kJ){if(kJ.boneTexture===null)kJ.computeBoneTexture();MJ.setValue(p,"boneTexture",kJ.boneTexture,r0)}}if(n.isBatchedMesh){if(MJ.setOptional(p,n,"batchingTexture"),MJ.setValue(p,"batchingTexture",n._matricesTexture,r0),MJ.setOptional(p,n,"batchingIdTexture"),MJ.setValue(p,"batchingIdTexture",n._indirectTexture,r0),MJ.setOptional(p,n,"batchingColorTexture"),n._colorsTexture!==null)MJ.setValue(p,"batchingColorTexture",n._colorsTexture,r0)}let c9=r.morphAttributes;if(c9.position!==void 0||c9.normal!==void 0||c9.color!==void 0)Y0.update(n,r,$9);if(u8||x0.receiveShadow!==n.receiveShadow)x0.receiveShadow=n.receiveShadow,MJ.setValue(p,"receiveShadow",n.receiveShadow);if((d.isMeshStandardMaterial||d.isMeshLambertMaterial||d.isMeshPhongMaterial)&&d.envMap===null&&g.environment!==null)iJ.envMapIntensity.value=g.environmentIntensity;if(iJ.dfgLUT!==void 0)iJ.dfgLUT.value=jR();if(u8){if(MJ.setValue(p,"toneMappingExposure",A.toneMappingExposure),x0.needsLights)d8(iJ,L6);if(B0&&d.fog===!0)W0.refreshFogUniforms(iJ,B0);if(W0.refreshMaterialUniforms(iJ,d,b0,p0,_.state.transmissionRenderTarget[P.id]),x0.needsLights&&x0.numLightProbeGrids>0){let kJ=L,uJ=0;for(let Y8 of _.state.lightProbeGridArray){if(Y8.texture===null)continue;kJ.textures[uJ]=Y8.texture,kJ.min[uJ]=Y8.boundingBox.min,kJ.max[uJ]=Y8.boundingBox.max,kJ.resolution[uJ]=Y8.resolution,kJ.intensity[uJ]=Y8.intensity,uJ++}for(let Y8 in kJ)kJ[Y8].length=uJ;iJ.probesSH.value=kJ.textures,iJ.probesMin.value=kJ.min,iJ.probesMax.value=kJ.max,iJ.probesResolution.value=kJ.resolution,iJ.probesIntensity.value=kJ.intensity}BZ.upload(p,X8(x0),iJ,r0)}if(d.isShaderMaterial&&d.uniformsNeedUpdate===!0)BZ.upload(p,X8(x0),iJ,r0),d.uniformsNeedUpdate=!1;if(d.isSpriteMaterial)MJ.setValue(p,"center",n.center);if(MJ.setValue(p,"modelViewMatrix",n.modelViewMatrix),MJ.setValue(p,"normalMatrix",n.normalMatrix),MJ.setValue(p,"modelMatrix",n.matrixWorld),d.uniformsGroups!==void 0){let kJ=d.uniformsGroups;for(let uJ=0,Y8=kJ.length;uJ<Y8;uJ++){let EU=kJ[uJ];L0.update(EU,$9),L0.bind(EU,$9)}}return $9}function d8(P,g){P.ambientLightColor.needsUpdate=g,P.sunLights.needsUpdate=g,P.sunLightShadows.needsUpdate=g,P.directionalLights.needsUpdate=g,P.directionalLightShadows.needsUpdate=g,P.pointLights.needsUpdate=g,P.pointLightShadows.needsUpdate=g,P.spotLights.needsUpdate=g,P.spotLightShadows.needsUpdate=g,P.rectAreaLights.needsUpdate=g,P.hemisphereLights.needsUpdate=g}function nE(P){return P.isMeshLambertMaterial||P.isMeshToonMaterial||P.isMeshPhongMaterial||P.isMeshStandardMaterial||P.isShadowMaterial||P.isShaderMaterial&&P.lights===!0}this.getActiveCubeFace=function(){return m},this.getActiveMipmapLevel=function(){return s},this.getRenderTarget=function(){return h},this.setRenderTargetTextures=function(P,g,r){let d=s0.get(P);if(d.__autoAllocateDepthBuffer=P.resolveDepthBuffer===!1,d.__autoAllocateDepthBuffer===!1)d.__useRenderToTexture=!1;s0.get(P.texture).__webglTexture=g,s0.get(P.depthTexture).__webglTexture=d.__autoAllocateDepthBuffer?void 0:r,d.__hasExternalTextures=!0},this.setRenderTargetFramebuffer=function(P,g){let r=s0.get(P);r.__webglFramebuffer=g,r.__useDefaultFramebuffer=g===void 0},this.setRenderTarget=function(P,g=0,r=0){h=P,m=g,s=r;let d=null,n=!1,B0=!1;if(P){let I0=s0.get(P);if(I0.__useDefaultFramebuffer!==void 0){V0.bindFramebuffer(p.FRAMEBUFFER,I0.__webglFramebuffer),i.copy(P.viewport),G0.copy(P.scissor),U0=P.scissorTest,V0.viewport(i),V0.scissor(G0),V0.setScissorTest(U0),e=-1;return}else if(I0.__webglFramebuffer===void 0)r0.setupRenderTarget(P);else if(I0.__hasExternalTextures)r0.rebindTextures(P,s0.get(P.texture).__webglTexture,s0.get(P.depthTexture).__webglTexture);else if(P.depthBuffer){let e0=P.depthTexture;if(I0.__boundDepthTexture!==e0){if(e0!==null&&s0.has(e0)&&(P.width!==e0.image.width||P.height!==e0.image.height))throw Error("THREE.WebGLRenderer: Attached DepthTexture is initialized to the incorrect size.");r0.setupDepthRenderbuffer(P)}}let j0=P.texture;if(j0.isData3DTexture||j0.isDataArrayTexture||j0.isCompressedArrayTexture)B0=!0;let n0=s0.get(P).__webglFramebuffer;if(P.isWebGLCubeRenderTarget){if(Array.isArray(n0[g]))d=n0[g][r];else d=n0[g];n=!0}else if(P.samples>0&&r0.useMultisampledRTT(P)===!1)d=s0.get(P).__webglMultisampledFramebuffer;else if(Array.isArray(n0))d=n0[r];else d=n0;i.copy(P.viewport),G0.copy(P.scissor),U0=P.scissorTest}else i.copy(t0).multiplyScalar(b0).round(),G0.copy(c0).multiplyScalar(b0).round(),U0=UJ;if(r!==0)d=v;if(V0.bindFramebuffer(p.FRAMEBUFFER,d))V0.drawBuffers(P,d);if(V0.viewport(i),V0.scissor(G0),V0.setScissorTest(U0),n){let I0=s0.get(P.texture);p.framebufferTexture2D(p.FRAMEBUFFER,p.COLOR_ATTACHMENT0,p.TEXTURE_CUBE_MAP_POSITIVE_X+g,I0.__webglTexture,r)}else if(B0){let I0=g;for(let j0=0;j0<P.textures.length;j0++){let n0=s0.get(P.textures[j0]);p.framebufferTextureLayer(p.FRAMEBUFFER,p.COLOR_ATTACHMENT0+j0,n0.__webglTexture,r,I0)}}else if(P!==null&&r!==0){let I0=s0.get(P.texture);p.framebufferTexture2D(p.FRAMEBUFFER,p.COLOR_ATTACHMENT0,p.TEXTURE_2D,I0.__webglTexture,r)}e=-1};function NU(P){let g=s0.get(P);if(g.__readFormat!==P.format||g.__readType!==P.type)g.__readFormat=P.format,g.__readType=P.type,g.__formatReadable=PJ.textureFormatReadable(P.format),g.__typeReadable=PJ.textureTypeReadable(P.type);return g}if(this.readRenderTargetPixels=function(P,g,r,d,n,B0,h0,I0=0){if(!(P&&P.isWebGLRenderTarget)){m0("WebGLRenderer.readRenderTargetPixels: renderTarget is not THREE.WebGLRenderTarget.");return}let j0=s0.get(P).__webglFramebuffer;if(P.isWebGLCubeRenderTarget&&h0!==void 0)j0=j0[h0];if(Array.isArray(j0))j0=j0[0];if(j0){let n0=V0.getBoundFramebuffer(p.READ_FRAMEBUFFER);V0.bindFramebuffer(p.READ_FRAMEBUFFER,j0);try{let e0=P.textures[I0],qJ=e0.format,l0=e0.type;if(P.textures.length>1)p.readBuffer(p.COLOR_ATTACHMENT0+I0);let GJ=NU(e0);if(GJ.__formatReadable===!1){m0("WebGLRenderer.readRenderTargetPixels: renderTarget is not in RGBA or implementation defined format.");return}if(GJ.__typeReadable===!1){m0("WebGLRenderer.readRenderTargetPixels: renderTarget is not in UnsignedByteType or implementation defined type.");return}if(g>=0&&g<=P.width-d&&(r>=0&&r<=P.height-n))p.readPixels(g,r,d,n,a.convert(qJ),a.convert(l0),B0)}finally{V0.bindFramebuffer(p.READ_FRAMEBUFFER,n0)}}},this.readRenderTargetPixelsAsync=async function(P,g,r,d,n,B0,h0,I0=0){if(!(P&&P.isWebGLRenderTarget))throw Error("THREE.WebGLRenderer.readRenderTargetPixels: renderTarget is not THREE.WebGLRenderTarget.");let j0=s0.get(P).__webglFramebuffer;if(P.isWebGLCubeRenderTarget&&h0!==void 0)j0=j0[h0];if(Array.isArray(j0))j0=j0[0];if(j0)if(g>=0&&g<=P.width-d&&(r>=0&&r<=P.height-n)){let n0=V0.getBoundFramebuffer(p.READ_FRAMEBUFFER);V0.bindFramebuffer(p.READ_FRAMEBUFFER,j0);let e0=P.textures[I0],qJ=e0.format,l0=e0.type;if(P.textures.length>1)p.readBuffer(p.COLOR_ATTACHMENT0+I0);let GJ=NU(e0);if(GJ.__formatReadable===!1)throw Error("THREE.WebGLRenderer.readRenderTargetPixelsAsync: renderTarget is not in RGBA or implementation defined format.");if(GJ.__typeReadable===!1)throw Error("THREE.WebGLRenderer.readRenderTargetPixelsAsync: renderTarget is not in UnsignedByteType or implementation defined type.");let yJ=p.createBuffer();p.bindBuffer(p.PIXEL_PACK_BUFFER,yJ),p.bufferData(p.PIXEL_PACK_BUFFER,B0.byteLength,p.STREAM_READ),p.readPixels(g,r,d,n,a.convert(qJ),a.convert(l0),0),p.bindBuffer(p.PIXEL_PACK_BUFFER,null),V0.bindFramebuffer(p.READ_FRAMEBUFFER,n0);let AJ=p.fenceSync(p.SYNC_GPU_COMMANDS_COMPLETE,0);return p.flush(),await oG(p,AJ,4),p.bindBuffer(p.PIXEL_PACK_BUFFER,yJ),p.getBufferSubData(p.PIXEL_PACK_BUFFER,0,B0),p.bindBuffer(p.PIXEL_PACK_BUFFER,null),p.deleteBuffer(yJ),p.deleteSync(AJ),B0}else throw Error("THREE.WebGLRenderer.readRenderTargetPixelsAsync: requested read bounds are out of range.")},this.copyFramebufferToTexture=function(P,g=null,r=0){let d=Math.pow(2,-r),n=Math.floor(P.image.width*d),B0=Math.floor(P.image.height*d),h0=g!==null?g.x:0,I0=g!==null?g.y:0;r0.setTexture2D(P,0),V0.activeTexture(p.TEXTURE0),p.copyTexSubImage2D(p.TEXTURE_2D,r,0,0,h0,I0,n,B0),V0.unbindTexture()},this.copyTextureToTexture=function(P,g,r=null,d=null,n=0,B0=0){let h0,I0,j0,n0,e0,qJ,l0,GJ,yJ,AJ=P.isCompressedTexture?P.mipmaps[B0]:P.image;if(r!==null)h0=r.max.x-r.min.x,I0=r.max.y-r.min.y,j0=r.isBox3?r.max.z-r.min.z:1,n0=r.min.x,e0=r.min.y,qJ=r.isBox3?r.min.z:0;else{let MJ=Math.pow(2,-n);if(h0=Math.floor(P.width*MJ),I0=Math.floor(P.height*MJ),P.isDataArrayTexture)j0=AJ.depth;else if(P.isData3DTexture)j0=Math.floor(AJ.depth*MJ);else j0=1;n0=0,e0=0,qJ=0}if(d!==null)l0=d.x,GJ=d.y,yJ=d.z;else l0=0,GJ=0,yJ=0;let _J=a.convert(g.format),Z9=a.convert(g.type),x0;if(g.isData3DTexture)r0.setTexture3D(g,0),x0=p.TEXTURE_3D;else if(g.isDataArrayTexture||g.isCompressedArrayTexture)r0.setTexture2DArray(g,0),x0=p.TEXTURE_2D_ARRAY;else r0.setTexture2D(g,0),x0=p.TEXTURE_2D;V0.activeTexture(p.TEXTURE0),V0.pixelStorei(p.UNPACK_FLIP_Y_WEBGL,g.flipY),V0.pixelStorei(p.UNPACK_PREMULTIPLY_ALPHA_WEBGL,g.premultiplyAlpha),V0.pixelStorei(p.UNPACK_ALIGNMENT,g.unpackAlignment);let N9=V0.getParameter(p.UNPACK_ROW_LENGTH),VJ=V0.getParameter(p.UNPACK_IMAGE_HEIGHT),V6=V0.getParameter(p.UNPACK_SKIP_PIXELS),$9=V0.getParameter(p.UNPACK_SKIP_ROWS),yZ=V0.getParameter(p.UNPACK_SKIP_IMAGES);V0.pixelStorei(p.UNPACK_ROW_LENGTH,AJ.width),V0.pixelStorei(p.UNPACK_IMAGE_HEIGHT,AJ.height),V0.pixelStorei(p.UNPACK_SKIP_PIXELS,n0),V0.pixelStorei(p.UNPACK_SKIP_ROWS,e0),V0.pixelStorei(p.UNPACK_SKIP_IMAGES,qJ);let u8=P.isDataArrayTexture||P.isData3DTexture,L6=g.isDataArrayTexture||g.isData3DTexture;if(P.isDepthTexture){let MJ=s0.get(P),iJ=s0.get(g),c9=s0.get(MJ.__renderTarget),kJ=s0.get(iJ.__renderTarget);V0.bindFramebuffer(p.READ_FRAMEBUFFER,c9.__webglFramebuffer),V0.bindFramebuffer(p.DRAW_FRAMEBUFFER,kJ.__webglFramebuffer);for(let uJ=0;uJ<j0;uJ++){if(u8)p.framebufferTextureLayer(p.READ_FRAMEBUFFER,p.COLOR_ATTACHMENT0,s0.get(P).__webglTexture,n,qJ+uJ),p.framebufferTextureLayer(p.DRAW_FRAMEBUFFER,p.COLOR_ATTACHMENT0,s0.get(g).__webglTexture,B0,yJ+uJ);p.blitFramebuffer(n0,e0,n0+h0,e0+I0,l0,GJ,l0+h0,GJ+I0,p.DEPTH_BUFFER_BIT,p.NEAREST)}V0.bindFramebuffer(p.READ_FRAMEBUFFER,null),V0.bindFramebuffer(p.DRAW_FRAMEBUFFER,null)}else if(n!==0||P.isRenderTargetTexture||s0.has(P)){let MJ=s0.get(P),iJ=s0.get(g);V0.bindFramebuffer(p.READ_FRAMEBUFFER,f),V0.bindFramebuffer(p.DRAW_FRAMEBUFFER,y);for(let c9=0;c9<j0;c9++){if(u8)p.framebufferTextureLayer(p.READ_FRAMEBUFFER,p.COLOR_ATTACHMENT0,MJ.__webglTexture,n,qJ+c9);else p.framebufferTexture2D(p.READ_FRAMEBUFFER,p.COLOR_ATTACHMENT0,p.TEXTURE_2D,MJ.__webglTexture,n);if(L6)p.framebufferTextureLayer(p.DRAW_FRAMEBUFFER,p.COLOR_ATTACHMENT0,iJ.__webglTexture,B0,yJ+c9);else p.framebufferTexture2D(p.DRAW_FRAMEBUFFER,p.COLOR_ATTACHMENT0,p.TEXTURE_2D,iJ.__webglTexture,B0);if(n!==0)p.blitFramebuffer(n0,e0,n0+h0,e0+I0,l0,GJ,l0+h0,GJ+I0,p.COLOR_BUFFER_BIT,p.NEAREST);else if(L6)p.copyTexSubImage3D(x0,B0,l0,GJ,yJ+c9,n0,e0,h0,I0);else p.copyTexSubImage2D(x0,B0,l0,GJ,n0,e0,h0,I0)}V0.bindFramebuffer(p.READ_FRAMEBUFFER,null),V0.bindFramebuffer(p.DRAW_FRAMEBUFFER,null)}else if(L6)if(P.isDataTexture||P.isData3DTexture)p.texSubImage3D(x0,B0,l0,GJ,yJ,h0,I0,j0,_J,Z9,AJ.data);else if(g.isCompressedArrayTexture)p.compressedTexSubImage3D(x0,B0,l0,GJ,yJ,AJ.width,AJ.height,j0,_J,AJ.data);else p.texSubImage3D(x0,B0,l0,GJ,yJ,h0,I0,j0,_J,Z9,AJ);else if(P.isDataTexture)p.texSubImage2D(p.TEXTURE_2D,B0,l0,GJ,h0,I0,_J,Z9,AJ.data);else if(P.isCompressedTexture)p.compressedTexSubImage2D(p.TEXTURE_2D,B0,l0,GJ,AJ.width,AJ.height,_J,AJ.data);else p.texSubImage2D(p.TEXTURE_2D,B0,l0,GJ,h0,I0,_J,Z9,AJ);if(V0.pixelStorei(p.UNPACK_ROW_LENGTH,N9),V0.pixelStorei(p.UNPACK_IMAGE_HEIGHT,VJ),V0.pixelStorei(p.UNPACK_SKIP_PIXELS,V6),V0.pixelStorei(p.UNPACK_SKIP_ROWS,$9),V0.pixelStorei(p.UNPACK_SKIP_IMAGES,yZ),B0===0&&g.generateMipmaps===!0&&g.mipmapsAutoUpdate===!0)p.generateMipmap(x0);V0.unbindTexture()},this.initRenderTarget=function(P){if(s0.get(P).__webglFramebuffer===void 0)r0.setupRenderTarget(P)},this.initTexture=function(P){if(P.isCubeTexture)r0.setTextureCube(P,0);else if(P.isData3DTexture)r0.setTexture3D(P,0);else if(P.isDataArrayTexture||P.isCompressedArrayTexture)r0.setTexture2DArray(P,0);else r0.setTexture2D(P,0);V0.unbindTexture()},this.resetState=function(){m=0,s=0,h=null,V0.reset(),H0.reset()},typeof __THREE_DEVTOOLS__<"u")__THREE_DEVTOOLS__.dispatchEvent(new CustomEvent("observe",{detail:this}))}get coordinateSystem(){return vW}get outputColorSpace(){return this._outputColorSpace}set outputColorSpace(J){this._outputColorSpace=J;let Q=this.getContext();Q.drawingBufferColorSpace=NJ._getDrawingBufferColorSpace(J),Q.unpackColorSpace=NJ._getUnpackColorSpace()}}var $8=(J=0,Q=0,Z=0)=>({value:new C(J,Q,Z)}),b8=(J=0)=>({value:J}),LJ={uTime:b8(),uSun:$8(0.4,0.5,0.6),uSunCol:$8(),uSkyA:$8(),uSkyB:$8(),uSkyC:$8(),uGlow:$8(),uBounce:$8(),uAmb:b8(1),uFog:b8(0.012),uFogNear:b8(0),uDisc:b8(0),uBox:b8(1),uBack:$8(),uLampPos:$8(0,6,10),uLampAt:$8(),uLampCol:$8(),uShadow:{value:null},uShadowM:{value:new u0},uShadowR:b8(0.0016),uShadowBias:b8(0.05),uShadowOn:b8(1)},PZ=(J)=>new S0(J),AZ=PZ("#2f2a27"),hY=PZ("#d4dec6"),xY=PZ("#fdebd9"),pY=PZ("#fd8c2c"),vR=PZ("#cd5e15"),_Z=(J)=>`vec3(${J.r.toFixed(4)},${J.g.toFixed(4)},${J.b.toFixed(4)})`,fR=`
precision highp float;
precision highp int;
precision highp sampler2DShadow;
#define INK ${_Z(AZ)}
#define SAGE ${_Z(hY)}
#define CREAM ${_Z(xY)}
#define ORANGE ${_Z(pY)}
#define EARC ${_Z(vR)}
uniform float uTime, uAmb, uFog, uFogNear, uDisc, uBox, uShadowR, uShadowBias, uShadowOn;
uniform vec3 uSun, uSunCol, uSkyA, uSkyB, uSkyC, uGlow, uBounce, uBack, uLampPos, uLampAt, uLampCol;
uniform sampler2DShadow uShadow;
uniform mat4 uShadowM;

float sat(float x){ return clamp(x, 0., 1.); }
float ign(vec2 p){ return fract(52.9829189 * fract(dot(p, vec2(.06711056, .00583715)))); }

vec3 skyCol(vec3 d, float r){
  float h = d.y;
  vec3 c = mix(uSkyC, uSkyB, smoothstep(-.03 - .5*r, .20 + .45*r, h));
  c = mix(c, uSkyA, smoothstep(.10 - .35*r, .72 + .45*r, h));
  c = mix(c, uBounce, smoothstep(.02 + .35*r, -.22 - .55*r, h));
  float s = max(dot(d, uSun), 0.);
  c += uGlow * (pow(s, mix(42., 3., sqrt(r))) * mix(1., .3, r) + .22 * pow(s, 5.) + .3 * pow(s, 2.2));
  return c;
}

// 摄影棚的两块柔光箱：搪胶表面上那道长高光来自这里
float softbox(vec3 d, float r){
  const vec3 c1 = vec3(-.50, .62, .604), u1 = vec3(.770, 0., .637), v1 = vec3(-.395, -.783, .478);
  float b = .04 + r * .9, k = 0.;
  float t = dot(d, c1);
  if (t > 0.) { vec2 q = abs(vec2(dot(d, u1), dot(d, v1)) / t) - vec2(.34, .20); k += smoothstep(b, -b, length(max(q, 0.)) + min(max(q.x, q.y), 0.) - .05); }
  const vec3 c2 = vec3(.80, .34, .494), u2 = vec3(.525, 0., -.851), v2 = vec3(.289, -.94, .178);
  t = dot(d, c2);
  if (t > 0.) { vec2 q = abs(vec2(dot(d, u2), dot(d, v2)) / t) - vec2(.07, .42); k += .55 * smoothstep(b, -b, length(max(q, 0.)) + min(max(q.x, q.y), 0.) - .03); }
  return k;
}

float shadowAt(vec3 wp, vec3 n){
  if (uShadowOn < .5) return 1.;
  vec3 q = (uShadowM * vec4(wp + n * uShadowBias, 1.)).xyz;
  vec2 e = smoothstep(vec2(0.), vec2(.07), q.xy) * smoothstep(vec2(1.), vec2(.93), q.xy);
  float fade = e.x * e.y;
  if (fade <= 0. || q.z >= 1.) return 1.;
  float a = ign(gl_FragCoord.xy) * 6.2832, s = 0.;
  for (int i = 0; i < SHADOW_TAPS; i++) {
    float r = sqrt((float(i) + .5) / float(SHADOW_TAPS)), t = float(i) * 2.399963 + a;
    s += texture(uShadow, vec3(q.xy + vec2(cos(t), sin(t)) * r * uShadowR, q.z));
  }
  return mix(1., s / float(SHADOW_TAPS), fade);
}

float ggx(float ndh, float r){ float a = r * r, a2 = a * a, d = ndh * ndh * (a2 - 1.) + 1.; return a2 / (3.14159 * d * d + 1e-5); }

struct Mat { vec3 alb; float rough; float coat; float ao; float sss; vec3 emit; };

// 搪胶：漫反射带一点透光（明暗交界偏暖）+ 哑光底层 + 清漆层
vec3 lit(Mat m, vec3 N, vec3 V, vec3 wp, float sh){
  // 法线在一个像素里变化太快时把高光抹宽，边缘不闪
  vec3 nx = dFdx(N), ny = dFdy(N); float nv = min((dot(nx, nx) + dot(ny, ny)) * .5, .3), coatR = min(sqrt(.0256 + nv), .7);
  m.rough = min(sqrt(m.rough * m.rough + nv), 1.);
  float ndv = sat(dot(N, V)), ndl = dot(N, uSun);
  vec3 sc = m.sss * m.alb;
  vec3 wrap = clamp((ndl + sc) / ((1. + sc) * (1. + sc)), 0., 1.);
  vec3 amb = skyCol(N, 1.) * uAmb;
  vec3 c = m.alb * (uSunCol * wrap * sh + amb * m.ao);
  // 逆光时边缘透出来的颜色
  c += m.alb * m.alb * uSunCol * m.sss * .5 * pow(sat(dot(V, -normalize(uSun - N * .35))), 3.) * mix(.35, 1., sh);

  vec3 H = normalize(uSun + V), R = reflect(-V, N);
  float ndh = sat(dot(N, H)), fr = pow(1. - ndv, 5.), nl = sat(ndl);
  float occ = m.ao * mix(.55, 1., sh);
  c += (skyCol(R, m.rough) * uAmb + uBox * softbox(R, m.rough) * .8) * (.035 + .5 * fr * (1. - m.rough)) * occ;
  c += uSunCol * ggx(ndh, m.rough) * .04 * nl * sh;
  if (m.coat > 0.) {
    float F = (.04 + .96 * fr) * m.coat;
    c = mix(c, (skyCol(R, .06 + nv) * uAmb + uBox * softbox(R, .05 + nv) * 2.2) * occ, F * .85);
    c += uSunCol * ggx(ndh, coatR) * F * nl * sh;
  }

  // 查隐私那一幕的手电
  if (uLampCol.x + uLampCol.y > .001) {
    vec3 l = uLampPos - wp; float d2 = dot(l, l); l /= sqrt(d2);
    float cone = smoothstep(.955, .992, dot(-l, normalize(uLampAt - uLampPos)));
    c += m.alb * uLampCol * cone * sat(dot(N, l) * .85 + .15) * (90. / (d2 + 6.));
    vec3 h2 = normalize(l + V);
    c += uLampCol * cone * ggx(sat(dot(N, h2)), max(m.rough, .25)) * .012 * (90. / (d2 + 6.));
  }
  return c + m.emit;
}

vec3 fogged(vec3 c, vec3 wp){
  vec3 d = wp - cameraPosition; float L = length(d); d /= L;
  float k = 1. - exp(-pow(max(L - uFogNear, 0.) * uFog, 1.5));
  return mix(c, skyCol(normalize(vec3(d.x, max(d.y, 0.) * .6 + .015, d.z)), .25), k);
}
`,O9=(J)=>new rJ({glslVersion:J8,...J,defines:{SHADOW_TAPS:8,...J.defines||{}},uniforms:{...LJ,...J.uniforms||{}},vertexShader:`precision highp float;
`+J.vertexShader,fragmentShader:fR+J.fragmentShader});class gY{constructor(J){this.cam=new M8(-1,1,1,-1,1,160);let Q=new Q8(J,J,e9);Q.compareFunction=T7,Q.minFilter=Q.magFilter=dJ,this.rt=new CJ(J,J,{depthTexture:Q,colorSpace:p9}),this.size=J,LJ.uShadow.value=Q,this.bias=new u0().set(0.5,0,0,0.5,0,0.5,0,0.5,0,0,0.5,0.5,0,0,0,1),this.casters=[]}add(J,Q){this.casters.push([J,Q])}render(J,Q,Z,$){let W=this.cam;W.left=W.bottom=-$,W.right=W.top=$,W.updateProjectionMatrix();let K=LJ.uSun.value;W.up.set(0,1,0),W.position.copy(Z).addScaledVector(K,80),W.lookAt(Z),W.updateMatrixWorld();let H=2*$/this.size,X=Z.clone().applyMatrix4(W.matrixWorldInverse),Y=X.x-Math.round(X.x/H)*H,U=new C().setFromMatrixColumn(W.matrixWorld,0);W.position.addScaledVector(U,Y),W.updateMatrixWorld(),LJ.uShadowM.value.copy(this.bias).multiply(W.projectionMatrix).multiply(W.matrixWorldInverse);let E=[],G=[],N=new Set(this.casters.map((F)=>F[0]));Q.traverseVisible((F)=>{if((F.isMesh||F.isPoints||F.isLine)&&!N.has(F))G.push(F)});for(let F of G)F.visible=!1;for(let[F,q]of this.casters)E.push([F,F.material]),F.material=q;LJ.uShadow.value=null,J.setRenderTarget(this.rt),J.clear(),J.render(Q,W),J.setRenderTarget(null),LJ.uShadow.value=this.rt.depthTexture;for(let[F,q]of E)F.material=q;for(let F of G)F.visible=!0}}var W8=(J,Q={},Z={})=>new rJ({glslVersion:J8,uniforms:{uTime:LJ.uTime,...Q},vertexShader:`precision highp float;
`+J,fragmentShader:Z.fragmentShader||"precision mediump float; out vec4 o; void main(){ o = vec4(1.); }",side:Z.side??aJ,defines:Z.defines||{}});var jK=0.2,$E=0.018,yR=[[0,-1.6],[0,0.26],[0.012,0.325],[0.042,0.365],[0.074,0.368]],bR=[[0.076,0.32],[0.082,0.47],[0.098,0.545],[0.135,0.592],[0.19,0.612],[0.27,0.612],[0.38,0.6],[null,0.594]],hR=[[0,-1.6],[0.01,0.33],[0.07,0.36]],xR=[[0.076,0.33],[0.11,0.57],[0.2,0.606],[null,0.6]],pR=[[0.03,-0.5],[0.06,0.4],[0.17,0.6],[null,0.6]];function mY(J,Q){let Z=[],$=[],W=[],K=[],H=[];J.forEach((Y,U)=>{let E=Z.length/3,G=4*(Q+1);Y.forEach(([N,F],q)=>{let R=0,O=0;for(let[_,k]of[[q-1,q],[q,q+1]]){if(!Y[_]||!Y[k]||Y[_][0]===null||Y[k][0]===null)continue;let M=Y[k][0]-Y[_][0],I=Y[k][1]-Y[_][1],A=Math.hypot(M,I)||1;R+=I/A,O+=M/A}let D=Math.hypot(R,O)||1;R/=D,O/=D;let V=N===null;if(V||N>0.25)R=0,O=1;let L=V?0:Math.max(jK-N,0.02),B=V?0:N-(jK-L);for(let _=0;_<4;_++){let k=_===0||_===3?1:-1,M=_<2?1:-1;for(let I=0;I<=Q;I++){let A=(_+(Q?I/Q:0.5))*(Math.PI/2),j=Math.cos(A),S=Math.sin(A);Z.push(j*L-k*B,F,S*L-M*B),$.push(j*R,O,S*R),W.push(V?0:k,V?0:M),K.push(J.length>1&&U===0?1:0)}}if(q){let _=E+(q-1)*G,k=E+q*G;for(let M=0;M<G;M++){let I=(M+1)%G;H.push(_+M,k+M,_+I,k+M,k+I,_+I)}}})});let X=new R8;return X.setAttribute("position",new q0(Z,3)),X.setAttribute("normal",new q0($,3)),X.setAttribute("aSign",new q0(W,2)),X.setAttribute("aInk",new q0(K,1)),X.setIndex(H),X}var WE=["` 1 2 3 4 5 6 7 8 9 0 - =|2:delete","1.5:tab|Q W E R T Y U I O P [ ]|1.5:\\","1.75:caps|A S D F G H J K L ; '|2.25:return","2.25:shift|Z X C V B N M , . /|2.75:shift","1.25:ctrl|1.25:opt|1.25:cmd|6.25:|1.25:cmd|1.25:opt|1.25:fn|1.25:ctrl"].map((J)=>J.split("|").flatMap((Q)=>/^\d/.test(Q)&&Q.includes(":")?[[+Q.split(":")[0],Q.split(":")[1]]]:Q.split(" ").map((Z)=>[1,Z]))),KE=[...new Set(WE.flat().map((J)=>J[1]).filter(Boolean))],vK=`
uniform vec4 uRip[8];
float h21(vec2 p){ p = fract(p * vec2(123.34, 456.21)); p += dot(p, p + 45.32); return fract(p.x * p.y); }
float vn(vec2 p){ vec2 i = floor(p), f = fract(p); f = f*f*(3.-2.*f);
  return mix(mix(h21(i), h21(i+vec2(1,0)), f.x), mix(h21(i+vec2(0,1)), h21(i+vec2(1,1)), f.x), f.y); }
// 主场景沿 A→B 是平地，离开这条线才起伏成山
float hills(vec2 p){
  const vec2 A = vec2(-2., 5.), B = vec2(50., 4.);
  vec2 pa = p - A, ba = B - A;
  float d = length(pa - ba * clamp(dot(pa, ba) / dot(ba, ba), 0., 1.));
  float k = smoothstep(23., 66., d);
  float h = vn(p * .045 + 7.3) * .62 + vn(p * .11 + 1.7) * .2 + pow(vn(p * .021 + 3.1), 1.6) * 1.1;
  return k * h * 13. - k * 2.2;
}
float swell(vec2 p){ return (sin(p.x * .33 + uTime * .55) * sin(p.y * .27 - uTime * .42)) * .055 + sin(p.x * .11 - p.y * .13 + uTime * .3) * .045; }
float ripple(vec2 p){
  float y = 0.;
  for (int i = 0; i < 8; i++) {
    float a = uTime - uRip[i].z; if (a < 0. || a > 6. || uRip[i].w == 0.) continue;
    float r = length(p - uRip[i].xy), front = a * 11.;
    float x = r - front;
    y += uRip[i].w * exp(-x * x * .09) * cos(x * 1.05) * exp(-a * .85) * smoothstep(0., 1.5, r + a * 6.) / (1. + r * .035);
  }
  return y;
}
float ground(vec2 p){ return hills(p) + swell(p) + ripple(p); }
`,QE=`
in vec2 aSign; in float aInk;
in vec4 iPos; in vec4 iDat; in float iPress;
uniform float uTime;
out vec3 vW, vN, vL; out vec2 vUv; out float vInk; flat out vec4 vDat; flat out vec2 vHalf; out float vPress;
${vK}
void main(){
  float bs = 1. + iDat.w; vec2 c = iPos.xy, h = iPos.zw - ${$E.toFixed(3)} - ${jK.toFixed(3)} * bs;
  vec3 p = vec3(aSign.x * h.x + position.x * bs, position.y, aSign.y * h.y + position.z * bs);
  float y = ground(c), e = .6;
  vec2 g = vec2(ground(c + vec2(e, 0.)) - y, ground(c + vec2(0., e)) - y) / e * .8;
  vL = p; vInk = aInk; vDat = iDat; vHalf = iPos.zw; vPress = iPress;
  vec3 n = normalize(vec3(normal.x - g.x * normal.y, normal.y, normal.z - g.y * normal.y));
  p.y += y + dot(g, p.xz) - iPress;
  p.xz += c;
  vUv = p.xz - c;
  vW = p; vN = n;
  gl_Position = projectionMatrix * viewMatrix * vec4(p, 1.);
}`,ZE=`
centroid in vec3 vW, vN, vL; centroid in vec2 vUv; centroid in float vInk; flat in vec4 vDat; flat in vec2 vHalf; centroid in float vPress;
uniform sampler2D uAtlas; uniform float uLegend, uFar, uFocusK; uniform vec3 uFocus;
out vec4 o;
void main(){
  vec3 N = normalize(vN), V = normalize(cameraPosition - vW);
  Mat m; m.emit = vec3(0.); m.sss = .3; m.coat = .35; m.rough = .46;
  float id = vDat.x;
  vec3 face = id < .5 ? SAGE : id < 1.5 ? CREAM : id < 2.5 ? ORANGE : SAGE * vec3(.86, .93, .86);
  face *= .93 + .12 * vDat.z;
  float dist = length(cameraPosition - vW);
  // 俯看时只让功能键那一块清楚，四周退成一片安静的底
  float quiet = uFocusK * smoothstep(uFocus.z, uFocus.z + 1.6, max(abs(vW.x - uFocus.x), abs(vW.z - uFocus.y)));
  face = mix(face, SAGE * .97, quiet);
  if (vInk > .5) {
    m.alb = mix(INK * 1.15, SAGE * .5, quiet * .86); m.rough = .38; m.coat = .5; m.sss = 0.;
    m.ao = smoothstep(-.55, .36, vL.y);
    m.emit = uBack * exp(-max(vL.y + .05, 0.) * 5.2) * 1.5;
  } else {
    m.alb = face;
    m.ao = mix(.35, 1., smoothstep(.30, .58, vL.y)) * (1. - .45 * sat(vPress * 2.2));
    if (vL.y < .4) m.alb = mix(mix(INK, SAGE * .5, quiet * .86), m.alb, smoothstep(.34, .42, vL.y));
    #ifdef LEGEND
    if (vDat.y >= 0. && vL.y > .55) {
      float col = mod(vDat.y, 8.), row = floor(vDat.y / 8.);
      float s = .92; vec2 q = vec2(vUv.x, vUv.y) / s + .5;
      if (q.x > 0. && q.x < 1. && q.y > 0. && q.y < 1.) {
        float a = texture(uAtlas, (vec2(col, row) + q) / 8.).r;
        a *= uLegend * (1. - .86 * quiet);
        m.alb = mix(m.alb, INK, a * .92);
        m.emit += uBack * a * 1.1;
      }
    }
    #endif
    m.emit += uBack * face * .05 * smoothstep(.58, .3, vL.y);
  }
  m.rough = mix(m.rough, .75, smoothstep(14., 60., dist)); m.coat *= 1. - smoothstep(16., 50., dist);
  float sh = shadowAt(vW, N);
  vec3 c = lit(m, N, V, vW, sh);
  o = vec4(fogged(c, vW), 0.);
}`,gR=`
in vec2 aSign; in vec4 iPos, iDat; in float iPress; uniform float uTime;
${vK}
void main(){
  float bs = 1. + iDat.w; vec2 c = iPos.xy, h = iPos.zw - ${$E.toFixed(3)} - ${jK.toFixed(3)} * bs;
  vec3 p = vec3(aSign.x * h.x + position.x * bs, position.y, aSign.y * h.y + position.z * bs);
  p.y += ground(c) - iPress; p.xz += c;
  gl_Position = projectionMatrix * viewMatrix * vec4(p, 1.);
}`;function mR(J){let Q=document.createElement("canvas");Q.width=Q.height=2048;let Z=Q.getContext("2d");Z.fillStyle="#fff",Z.textAlign="center",Z.textBaseline="middle",KE.forEach((W,K)=>{let H=K%8*256+128,X=Math.floor(K/8)*256+132;Z.font=`900 ${W.length>1?58:112}px ${J}`,Z.fillText(W,H,X)});let $=new u6(Q);return $.anisotropy=8,$.flipY=!1,$}class lY{constructor({font:J,holes:Q,special:Z,area:$,far:W=1}){this.group=new gJ,this.rip=Array.from({length:8},()=>new HJ(0,0,-99,0)),this.ripAt=0;let K=[],H=7,X=()=>(H=H*16807%2147483647)/2147483647,[Y,U,E,G]=$;for(let L=U;L<G;L++){let B=(L%5+5+3)%5,_=Math.floor((L+3)/5),k=Y-15+_*37%15;while(k<E)for(let[M,I]of WE[B]){let A=[[k,k+M]];for(let[j,S,v,f]of Q){if(L+0.5<=S||L+0.5>=f)continue;for(let y=A.length-1;y>=0;y--){let[m,s]=A[y];if(s<=j||m>=v)continue;if(A.splice(y,1),m<j)A.push([m,j]);if(s>v)A.push([v,s])}}for(let[j,S]of A){if(S-j<0.5||S<Y||j>E)continue;let v=X();K.push({x:(j+S)/2,z:L+0.5,w:S-j,d:1,color:v<0.035?1:v<0.05?2:v<0.2?3:0,glyph:S-j>0.95?KE.indexOf(I):-1})}k+=M}}this.special=Z.map((L)=>{let B={glyph:-1,color:2,...L};return K.push(B),B});let N=16,F=10,q=new Map;K.forEach((L)=>{let B=Math.floor(L.x/N)+","+Math.floor(L.z/F);if(!q.has(B))q.set(B,[]);q.get(B).push(L)});let R=mY([yR,bR],5),O=mY([hR,xR],2),D=mY([pR],0),V={uAtlas:{value:mR(J)},uLegend:{value:1},uFar:{value:W},uRip:{value:this.rip},uFocus:{value:new C},uFocusK:{value:0}};this.uniforms=V,this.matHi=O9({vertexShader:QE,fragmentShader:ZE,uniforms:V,defines:{LEGEND:1}}),this.matLo=O9({vertexShader:QE,fragmentShader:ZE,uniforms:V,defines:{SHADOW_TAPS:4}}),this.depth=W8(gR,{uRip:V.uRip}),this.chunks=[];for(let L of q.values()){let B=L.length,_=new Float32Array(B*4),k=new Float32Array(B*4),M=new Float32Array(B),I=0,A=0;L.forEach((y,m)=>{_.set([y.x,y.z,y.w/2,y.d/2],m*4),k.set([y.color,y.glyph,X(),y.big||0],m*4),I+=y.x/B,A+=y.z/B});let j={iPos:new L9(_,4),iDat:new L9(k,4),iPress:new L9(M,1).setUsage(jW)},S=[R,O,D].map((y)=>{let m=new R8;for(let s of["position","normal","aSign","aInk"])m.setAttribute(s,y.attributes[s]);m.setIndex(y.index);for(let s in j)m.setAttribute(s,j[s]);return m.instanceCount=B,m.boundingSphere=new mJ(new C(I,4,A),15),m}),v=new FJ(S[0],this.matHi);this.group.add(v);let f={mesh:v,geos:S,list:L,press:M,vel:new Float32Array(B),attr:j.iPress,cx:I,cz:A,live:!1};L.forEach((y,m)=>(y.chunk=f,y.i=m)),this.chunks.push(f)}}ripple(J,Q,Z,$){this.rip[this.ripAt].set(J,Q,$,Z),this.ripAt=(this.ripAt+1)%8}update(J,Q,Z,$){J=Math.min(J,0.025);for(let H of this.chunks){let X=Math.hypot(H.cx-Q.x,H.cz-Q.z,Q.y*0.6),Y=X<$;H.mesh.geometry=H.geos[Y?0:X<$*1.5?1:2],H.mesh.material=Y?this.matHi:this.matLo,H.near=Y;let U=Z&&Math.hypot(H.cx-Z.x,H.cz-Z.z)<16;if(!U&&!H.live&&!H.list.held)continue;let E=!1;for(let G=0;G<H.list.length;G++){let N=H.list[G],F=N.hold||0;if(U&&!N.fixed){let R=Math.max(Math.abs(N.x-Z.x)-N.w/2+0.5,0),O=Math.max(Math.abs(N.z-Z.z)-N.d/2+0.5,0);F=Math.max(F,0.34*Math.exp(-(R*R+O*O)*0.62)*Z.force)}let q=(F-H.press[G])*260-H.vel[G]*17;if(H.vel[G]+=q*J,H.press[G]+=H.vel[G]*J,Math.abs(H.vel[G])>0.001||Math.abs(F-H.press[G])>0.001)E=!0}H.live=E||U,H.attr.needsUpdate=!0}}shadowPass(J){for(let Q of this.chunks)if(J)Q.g=Q.mesh.geometry,Q.mesh.geometry=Q.geos[Q.near?1:2];else Q.mesh.geometry=Q.g}pressOf(J){return J.chunk.press[J.i]}}var h8=0.012867132867132865,XE=452,YE=936,lR={sage:hY,cream:xY,orange:pY,ink:AZ},dR=`
in float aAo, aSide; in vec3 aPx;
uniform vec4 uUv; uniform vec3 uBend; uniform float uJig, uTime, uTail; uniform vec2 uBlink;
centroid out vec3 vW, vN, vT, vB, vP; centroid out vec2 vUv; centroid out float vAo, vSide;
void main(){
  vec3 p = position, n = normal;
  // 尾巴：越往上摆得越多
  if (uTail != 0.) { float k = clamp((p.y - 1.2) / 6., 0., 1.); p.x += sin(k * 2.4) * uTail * k; p.z += sin(uTime * .9 + k * 2.) * .12 * k; }
  if (uJig != 0.) { float w = uJig * sin(p.y * 1.4 + uTime * 21.); p.x += w * .12 * p.y * .12; p.z += n.z * w * .22; }
  vP = aPx; vUv = aPx.xy * uUv.xy + uUv.zw; vAo = aAo; vSide = aSide;
  mat3 r = mat3(modelMatrix);
  vN = normalize(r * n); vT = normalize(r * vec3(1., 0., 0.)); vB = normalize(r * vec3(0., -1., 0.));
  vec4 w = modelMatrix * vec4(p, 1.); vW = w.xyz;
  gl_Position = projectionMatrix * viewMatrix * w;
}`,uR=`
centroid in vec3 vW, vN, vT, vB, vP; centroid in vec2 vUv; centroid in float vAo, vSide;
uniform sampler2D uTex; uniform vec3 uBase; uniform float uGlowUp, uPlain; uniform vec2 uTexel;
out vec4 o;
float ds(vec2 uv, int c){ return texture(uTex, uv)[c]; }
void main(){
  vec3 N = normalize(vN), V = normalize(cameraPosition - vW);
  Mat m; m.emit = vec3(0.); m.sss = .55; m.coat = .55; m.rough = .42; m.ao = vAo;
  vec3 t = texture(uTex, vUv).rgb;
  float s = t.r * 40. - 24., c = t.g * 40. - 20., e = t.b * 40. - 20.;
  float w = min(fwidth(s) * .75 + .02, 6.), inkK = uPlain > .5 ? 1. : 1. - smoothstep(-w, w, s);
  float wc = fwidth(c) * .75 + .02, we = fwidth(e) * .75 + .02;
  float ck = smoothstep(-wc, wc, c), ek = smoothstep(-we, we, e);
  vec3 face = mix(uBase, CREAM, ck);
  face = mix(face, EARC, ek);
  if (vSide > .5) { m.alb = INK; m.rough = .36; m.coat = .6; m.sss = 0.; }
  else {
    // 墨线是一根圆胶条，色面在胶条之间鼓起来：法线由距离场的坡度决定
    float h = 1.6 * uTexel.x;
    vec2 g = vec2(ds(vUv + vec2(h, 0.), 0) - ds(vUv - vec2(h, 0.), 0), ds(vUv + vec2(0., h * uTexel.y / uTexel.x), 0) - ds(vUv - vec2(0., h * uTexel.y / uTexel.x), 0));
    vec2 gc = vec2(ds(vUv + vec2(h, 0.), 1) - ds(vUv - vec2(h, 0.), 1), ds(vUv + vec2(0., h * uTexel.y / uTexel.x), 1) - ds(vUv - vec2(0., h * uTexel.y / uTexel.x), 1));
    float gl = length(g), glc = length(gc);
    vec2 dir = gl > 1e-4 ? g / gl : vec2(0.);
    float live = smoothstep(.01, .04, gl) * (1. - uPlain);
    float q = clamp((s + 10.) / 10., -1., 1.);
    float cord = -q / sqrt(max(1.04 - q * q, .04)) * .62;     // 胶条截面
    float pillow = 1.15 * exp(-max(s, 0.) / 5.5);              // 色面边缘
    float slope = mix(pillow, cord, inkK) * live;
    N = normalize(N - (vT * dir.x + vB * dir.y) * slope);
    if (glc > .01) N = normalize(N - (vT * gc.x + vB * gc.y) / glc * .34 * exp(-c * c * .06) * (1. - inkK));
    m.alb = mix(face, INK, inkK);
    m.ao *= mix(1. - .5 * exp(-max(s, 0.) / 3.2) * live, 1., inkK);
    m.coat = mix(.42, .75, inkK); m.rough = mix(.44, .30, inkK); m.sss = mix(.55, 0., inkK);
  }
  float sh = shadowAt(vW, normalize(vN));
  vec3 col = lit(m, N, V, vW, sh);
  col += uGlowUp * ORANGE * .6 * inkK;
  o = vec4(fogged(col, vW), 0.);
}`,HE=`
uniform float uTail, uTime;
void main(){ vec3 p = position;
  if (uTail != 0.) { float k = clamp((p.y - 1.2) / 6., 0., 1.); p.x += sin(k * 2.4) * uTail * k; }
  gl_Position = projectionMatrix * viewMatrix * modelMatrix * vec4(p, 1.); }`,H6=(J,Q,Z)=>new C((J-XE)*h8,(YE-Q)*h8,Z*h8);class dY{constructor(J,Q,Z){Q.colorSpace=p9,Q.flipY=!1,Q.anisotropy=8,this.group=new gJ;let $=new DataView(J),W=$.getUint32(0,!0),K=JSON.parse(new TextDecoder().decode(new Uint8Array(J,4,W))),H=4+W,X={uTex:{value:Q},uTexel:{value:new J0(0.0009765625,1/Q.image.height)},uJig:{value:0}};this.jig=X.uJig,this.tail={value:0};let Y={body:H6(445,783,100),arm:H6(262,700,80),tail:H6(822,800,-110),bubble:H6(262,338,60),eyeL:H6(318,520,66),eyeR:H6(469,556,66),nose:H6(379,571,66)};this.parts={};let U=(L,B)=>{let _=new gJ;if(_.position.copy(Y[L]),_.userData.pivot=Y[L].clone(),B)_.position.sub(B.userData.pivot);return(B||this.group).add(_),this.parts[L]=_};U("body"),U("arm"),U("tail"),U("bubble");for(let L of["eyeL","eyeR","nose"])U(L,this.parts.body);let E={body:"body",arm:"arm",held:"arm",tail:"tail",bubble:"bubble",eyeL:"eyeL",eyeR:"eyeR",nose:"nose"},G=W8(HE,{uTail:{value:0}});this.meshes={};for(let L of K){let B=new Int16Array(J,H,L.nv*8);H+=L.nv*16;let _=new Uint16Array(J,H,L.nt*3);H+=Math.ceil(L.nt*6/4)*4;let k=new Float32Array(L.nv*3),M=new Float32Array(L.nv*3),I=new Float32Array(L.nv*3),A=new Float32Array(L.nv),j=new Float32Array(L.nv),S=E[L.name]?this.parts[E[L.name]]:this.group,v=S.userData.pivot||new C;for(let h=0;h<L.nv;h++){let e=B[h*8]/16,c=B[h*8+1]/16,i=B[h*8+2]/16;I.set([e,c,i],h*3),k.set([(e-XE)*h8-v.x,(YE-c)*h8-v.y,i*h8-v.z],h*3),A[h]=B[h*8+3]/255,j[h]=B[h*8+4],M.set([B[h*8+5]/32767,B[h*8+6]/32767,B[h*8+7]/32767],h*3)}let f=new i0;f.setAttribute("position",new EJ(k,3)),f.setAttribute("normal",new EJ(M,3)),f.setAttribute("aPx",new EJ(I,3)),f.setAttribute("aAo",new EJ(A,1)),f.setAttribute("aSide",new EJ(j,1)),f.setIndex(new EJ(_,1)),f.computeBoundingSphere(),f.boundingSphere.radius+=1;let y=L.name==="tail",m=O9({vertexShader:dR,fragmentShader:uR,uniforms:{...X,uUv:{value:new HJ(...L.uv)},uBase:{value:lR[L.base]},uPlain:{value:L.base==="ink"?1:0},uGlowUp:{value:0},uTail:y?this.tail:{value:0}}}),s=new FJ(f,m);if(S.add(s),this.meshes[L.name]=s,!/^(mark|eye|nose)/.test(L.name))Z.add(s,y?W8(HE,{uTail:this.tail}):G)}let N=new D8(1,1,1,1,1,1),F=560*h8,q=20*h8,R=200*h8,O=new c6(cR(F,q),{depth:R-0.12,bevelEnabled:!0,bevelSize:0.05,bevelThickness:0.06,bevelSegments:4,curveSegments:12});O.translate(0,0,0.06),N.dispose();let D=O.attributes.position.count;O.setAttribute("aPx",new EJ(new Float32Array(D*3),3)),O.setAttribute("aAo",new EJ(new Float32Array(D).fill(0.9),1)),O.setAttribute("aSide",new EJ(new Float32Array(D).fill(1),1));let V=new FJ(O,this.meshes.markA.material);V.position.copy(H6(483,783,0)),this.group.add(V),Z.add(V,G),this.look=new J0,this.lookV=new J0,this.jigV=0,this.jigX=0,this.blinkAt=2,this.wave=0,this.happy=0}boop(){this.jigV+=9,this.happy=1.1}update(J,Q,Z,$){Q=Math.min(Q,0.03333333333333333);for(let V of["x","y"]){let L=(Z[V]-this.look[V])*46-this.lookV[V]*10;this.lookV[V]+=L*Q,this.look[V]+=this.lookV[V]*Q}this.jigV+=(-this.jigX*190-this.jigV*7.5)*Q,this.jigX+=this.jigV*Q,this.wave=Math.max(0,this.wave-Q*0.9),this.happy=Math.max(0,this.happy-Q);let{body:W,arm:K,bubble:H,eyeL:X,eyeR:Y,nose:U}=this.parts,E=this.look.x,G=this.look.y,N=$?0:1,F=Math.sin(J*1.7)*0.011*N;W.rotation.set(-G*0.1,E*0.2,-E*0.045+Math.sin(J*0.8)*0.008*N),W.scale.set(1-F*0.6-this.jigX*0.05,1+F+this.jigX*0.09,1+F+this.jigX*0.02),K.rotation.set(0,E*0.1,Math.sin(J*1.3)*0.03*N+Math.sin(J*9)*0.16*this.wave+G*0.03),this.tail.value=(Math.sin(J*1.15)*0.2+Math.sin(J*2.7+1)*0.05)*N+E*-0.12+this.jigX*0.3,H.rotation.set(Math.sin(J*0.9)*0.03*N,E*0.12,Math.sin(J*1.1)*0.025*N),H.position.y=H.userData.pivot.y+Math.sin(J*1.4)*0.05*N;for(let[V,L]of[[X,1],[Y,1],[U,1.5]]){let B=V.userData.pivot,_=W.userData.pivot;V.position.set(B.x-_.x+E*0.13*L,B.y-_.y+G*0.1*L,B.z-_.z-Math.abs(E)*0.05)}if(J>this.blinkAt)this.blinkAt=J+2.2+Math.random()*3.4;let q=this.blinkAt-J,R=q<0.16?Math.abs(q-0.08)/0.08:1,O=this.happy>0?0.16:1,D=Math.max(0.1,Math.min(R,O));X.scale.y=Y.scale.y=D,this.jig.value=this.jigX*0.6}}function cR(J,Q){let Z=new v8,$=Q/2-0.05,W=J/2-Q/2;return Z.absarc(W,0,$,-Math.PI/2,Math.PI/2),Z.absarc(-W,0,$,Math.PI/2,3*Math.PI/2),Z.closePath(),Z}var nR=new M8(-1,1,1,-1,0,1),UE=new Z6,GE=new i0;GE.setAttribute("position",new q0([-1,-1,0,3,-1,0,-1,3,0],3));var uY=new FJ(GE);uY.frustumCulled=!1;UE.add(uY);function fK(J,Q,Z){uY.material=Q,J.setRenderTarget(Z),J.render(UE,nR),J.setRenderTarget(null)}var sR="out vec2 vUv; void main(){ vUv = position.xy * .5 + .5; gl_Position = vec4(position.xy, 0., 1.); }",kZ=(J,Q,Z={})=>new rJ({glslVersion:J8,vertexShader:sR,fragmentShader:`precision highp float; in vec2 vUv; out vec4 o;
`+J,uniforms:Q,depthTest:!1,depthWrite:!1,blending:b9,...Z});class cY{constructor(J){let Q={type:D9,minFilter:dJ,magFilter:dJ};this.main=new CJ(4,4,{...Q,samples:J}),this.down=Array.from({length:4},()=>new CJ(4,4,{...Q,depthBuffer:!1})),this.up=Array.from({length:3},()=>new CJ(4,4,{...Q,depthBuffer:!1})),this.shaft=[0,1].map(()=>new CJ(4,4,{...Q,depthBuffer:!1})),this.bright=kZ("uniform sampler2D t; uniform vec2 px; void main(){ vec3 c = vec3(0.); for (int i = 0; i < 4; i++) { vec2 d = vec2(float(i & 1), float(i >> 1)) * 2. - 1.; vec3 s = texture(t, vUv + d * px).rgb; s = min(s, 12.); c += s / (1. + max(s.r, max(s.g, s.b)) * .25); } c *= .25; float l = max(c.r, max(c.g, c.b)); o = vec4(c * smoothstep(.82, 1.5, l), 1.); }",{t:{value:null},px:{value:new J0}}),this.dn=kZ("uniform sampler2D t; uniform vec2 px; void main(){ vec3 c = texture(t, vUv).rgb * .25; for (int i = 0; i < 4; i++) { vec2 d = vec2(float(i & 1), float(i >> 1)) * 2. - 1.; c += texture(t, vUv + d * px * 1.5).rgb * .1875; } o = vec4(c, 1.); }",{t:{value:null},px:{value:new J0}}),this.upm=kZ("uniform sampler2D t, b; uniform vec2 px; void main(){ vec3 c = vec3(0.); for (int y = -1; y <= 1; y++) for (int x = -1; x <= 1; x++) { float w = (2. - abs(float(x))) * (2. - abs(float(y))) / 16.; c += texture(t, vUv + vec2(x, y) * px).rgb * w; } o = vec4(texture(b, vUv).rgb + c * .85, 1.); }",{t:{value:null},b:{value:null},px:{value:new J0}}),this.sh=kZ(`uniform sampler2D t; uniform vec2 sun; uniform float len; float ign(vec2 p){ return fract(52.9829189 * fract(dot(p, vec2(.06711056, .00583715)))); }
       void main(){ vec2 d = (sun - vUv) * len / 20.; vec2 p = vUv + d * ign(gl_FragCoord.xy); vec3 c = vec3(0.); float w = 1., tw = 0.; for (int i = 0; i < 20; i++) { vec4 s = texture(t, clamp(p, .001, .999)); c += min(max(s.rgb - vec3(.85), 0.), 2.5) * s.a * w; tw += w; w *= .94; p += d; } o = vec4(c / tw, 1.); }`,{t:{value:null},sun:{value:new J0},len:{value:0.7}}),this.final=kZ(`uniform sampler2D t, bl, sf; uniform float bloom, shaft, expo, vig, grain, time, sat, dim; uniform vec3 lift, gain, sunc; uniform vec2 res;
       vec3 neutral(vec3 c){ const float S = .8 - .04, D = .15; float x = min(c.r, min(c.g, c.b)); float f = x < .08 ? x - 6.25 * x * x : .04; c -= f; float p = max(c.r, max(c.g, c.b)); if (p < S) return c; float d = 1. - S; float n = 1. - d * d / (p + d - S); c *= n / p; float g = 1. - 1. / (D * (p - n) + 1.); return mix(c, vec3(n), g); }
       float h(vec2 p){ vec3 q = fract(vec3(p.xyx) * .1031); q += dot(q, q.yzx + 33.33); return fract((q.x + q.y) * q.z); }
       void main(){
         vec2 c2 = vUv - .5; float r2 = dot(c2, c2);
         vec2 ca = c2 * r2 * .0022;
         vec3 c = vec3(texture(t, vUv - ca).r, texture(t, vUv).g, texture(t, vUv + ca).b);
         c += texture(bl, vUv).rgb * bloom + texture(sf, vUv).rgb * sunc * shaft;
         c *= expo; c = c * gain + lift;
         float l = dot(c, vec3(.2126, .7152, .0722)); c = max(mix(vec3(l), c, sat), 0.);
         c = neutral(c);
         c *= 1. - vig * smoothstep(.12, .75, r2 * 1.7);
         c *= dim;
         c = mix(c * 12.92, 1.055 * pow(max(c, 1e-5), vec3(1. / 2.4)) - .055, step(.0031308, c));
         float g = h(gl_FragCoord.xy + fract(time) * 517.) + h(gl_FragCoord.xy * 1.3 - fract(time * 1.7) * 311.) - 1.;
         c += g * grain * (.35 + .65 * (1. - l));
         o = vec4(c, 1.);
       }`,{t:{value:null},bl:{value:null},sf:{value:null},bloom:{value:0.3},shaft:{value:0},expo:{value:1},vig:{value:0.18},grain:{value:0.022},time:{value:0},sat:{value:1.14},dim:{value:1},lift:{value:new C},gain:{value:new C(1,1,1)},sunc:{value:new C(1,1,1)},res:{value:new J0}})}resize(J,Q){this.main.setSize(J,Q);let Z=J/2,$=Q/2;this.down.forEach((W,K)=>{if(Z=Math.max(2,Math.ceil(Z/2)),$=Math.max(2,Math.ceil($/2)),W.setSize(Z,$),K<3)this.up[K].setSize(Z,$)}),this.shaft.forEach((W)=>W.setSize(Math.ceil(J/4),Math.ceil(Q/4))),this.final.uniforms.res.value.set(J,Q)}render(J,Q){let Z=(K,H,X)=>(K.uniforms.t.value=H.texture,K.uniforms.px&&K.uniforms.px.value.set(1/H.width,1/H.height),fK(J,K,X));Z(this.bright,this.main,this.down[0]);for(let K=1;K<4;K++)Z(this.dn,this.down[K-1],this.down[K]);let $=this.down[3];for(let K=2;K>=0;K--)this.upm.uniforms.b.value=this.down[K].texture,Z(this.upm,$,this.up[K]),$=this.up[K];let W=this.final.uniforms;if(W.shaft.value>0.002&&Q)this.sh.uniforms.sun.value.copy(Q),this.sh.uniforms.len.value=0.75,Z(this.sh,this.main,this.shaft[0]),W.sf.value=this.shaft[0].texture;else W.shaft.value=0;W.t.value=this.main.texture,W.bl.value=$.texture,W.sf.value=this.shaft[0].texture,fK(J,this.final,null)}}var EE=`
vec4 h4(float n){ vec4 p = fract(vec4(n) * vec4(.1031, .1030, .0973, .1099)); p += dot(p, p.wzxy + 33.33); return fract((p.xxyz + p.yzzw) * p.zywx); }
`,iR=`
precision highp float;
uniform sampler2D uPos, uVel;
uniform float uTime, uDt, uMix, uWind, uCalm, uSpeed;
uniform int uA, uB;
uniform vec3 uP[5], uRayO, uRayD, uRayV, uCamR, uCamU;
uniform mat4 uVP; uniform vec4 uClear; uniform float uClearK;
uniform vec4 uBurst, uSpin, uFront; uniform vec3 uPack; uniform float uFly; uniform vec3 uTilt, uHand; uniform float uFrontW, uPop;
layout(location = 0) out vec4 oPos; layout(location = 1) out vec4 oVel;
${EE}
vec2 gauss(vec2 u){ return sqrt(-2. * log(u.x * .98 + .01)) * vec2(cos(6.2832 * u.y), sin(6.2832 * u.y)); }

vec3 swarm(vec4 r, vec4 q, float t){ // 一条螺旋长带：从天边转进来，越转越紧，最后落进松鼠手里那张卡
  float arm = r.w < .62 ? 0. : r.w < .9 ? 1. : 2.;
  float u = pow(fract(r.x + t * (.016 + .004 * arm) * uSpeed), .86), e = pow(u, .9);
  float R = mix(uSpin.x, uSpin.y, e), th = uSpin.z + (1. - u) * (uSpin.w + arm * 2.35);
  vec2 g = gauss(r.yz) * mix(1.9, .22, e) * (.45 + .55 * sin(u * 19. + arm * 2.) * sin(u * 7. - t * .1) + .35);
  if (arm > 1.5) g *= 2.6;
  vec3 c = vec3(cos(th) * (R + g.x), 0., sin(th) * (R + g.x) * .92);
  c.y = -c.z * uTilt.x + c.x * uTilt.y + g.y * .75 + sin(th * 2. + t * .2) * .5;
  vec3 end = uHand - uP[0] - vec3(0., uTilt.z, 0.);
  c = mix(c, end, smoothstep(.86, 1., u));
  return uP[0] + vec3(0., uTilt.z, 0.) + c;
}
vec3 stream(vec4 r, vec4 q, float t){ // 从四面八方流进松鼠怀里
  float k = floor(r.w * 6.), u = fract(r.x + t * .05 * uSpeed), a = k * 1.05 + 1.9;
  vec3 far = vec3(cos(a) * 34., 9. + 5. * sin(k * 2.3), sin(a) * 24. - 6.);
  vec3 mid = vec3(cos(a + .9) * 13., 11. + sin(k) * 3., sin(a + .9) * 10. + 2.);
  vec3 end = vec3(-3.6, 1.2, 1.8);
  float e = u * u * (3. - 2. * u);
  vec3 c = mix(mix(far, mid, e), mix(mid, end, e), e);
  vec2 g = gauss(r.yz) * (1.6 * (1. - e) + .12);
  return uP[0] + c + vec3(g.x, g.y, g.x * .5);
}
vec3 lattice(vec4 r, vec4 q, float id, float t){ // 排好队：一个方阵立在键盘上，一直排到天边
  float n = mod(id, 80.), m = floor(id / 80.);
  vec3 c = vec3((n - 39.5) * 1.55, 0., -7. - m * 2.7);
  c.y = 1.75 + max(0., sin(c.x * .16 + c.z * .1 - t * 1.1)) * 1.1;
  return vec3(uP[1].x, 0., uP[1].z) + c;
}
vec3 launch(vec4 r, vec4 q, float t){ // 送出去：大多数在落日前盘旋，一小串跟着消息钻进输入框
  if (q.w > .03) {
    float k = floor(r.w * 5.), th = r.x * 6.2832 + t * (.035 + .01 * k) * uSpeed, R = 30. + k * 7.; vec2 g = gauss(r.yz) * 1.3;
    return uP[2] + vec3(cos(th) * R * 1.35 - 8. + g.x, 12. + k * 2.4 + sin(th * 2. + k * 1.3 + t * .12) * 5. + g.y, -26. - sin(th) * R * .5 + g.x);
  }
  vec3 B = uP[2] + vec3(-1., -3.6, .8), M = mix(uPack, B, .45) + vec3(0., 5.5, 5.);
  float u = clamp(uFly * 1.7 - .12 - r.x * .55, 0., 1.); u = u * u * (3. - 2. * u);
  vec3 c = mix(mix(uPack, M, u), mix(M, B, u), u);
  return c + (vec3(r.y, r.z, r.w) - .5) * sin(u * 3.1416) * 3.4 - vec3(0., .3, 1.6) * (1. - u);
}
// 沿圆角方框走：l 是走过的路程，内核方块半边长 4.8
vec2 track(float l, float r){
  const float K = 4.8; float L = 2. * K, C = 1.5708 * r, k = floor(l / (L + C)), u = l - k * (L + C); vec2 p;
  if (u < L) p = vec2(K + r, u - K); else { float t = (u - L) / r; p = vec2(K, K) + vec2(cos(t), sin(t)) * r; }
  float c = cos(k * 1.5708), n = sin(k * 1.5708); return mat2(c, n, -n, c) * p;
}
vec3 sunk(vec4 r){ return uP[4] + vec3((r.x - .5) * 60., -9., (r.y - .5) * 50.); }
vec3 away(vec4 r){ return uP[4] + vec3((r.x - .5) * 170., -9., -58. - r.y * 70.); } // 功能键盘那两章：从远处沉下去，不从键盘前面穿过
vec3 halo(vec4 r, float id, float t){ // 结尾：两圈卡片绕着功能键走，里外方向相反
  if (id < 34.) { float P = 38.4 + 6.2832 * 2.2; vec2 p = track(mod(id / 34. * P + t * 1.25 * uSpeed, P), 2.2); return uP[4] + vec3(p.x, 1.9, p.y); }
  if (id < 74.) { float P = 38.4 + 6.2832 * 3.55; vec2 p = track(P - mod((id - 34.) / 40. * P + t * 1.05 * uSpeed, P) - 1e-3, 3.55); return uP[4] + vec3(p.x, 1.7, p.y); }
  return away(r);
}
vec3 around(vec4 r, vec4 q, float t){ // 融合：退到远处，像天边的鸟群
  float k = floor(r.w * 4.), th = r.x * 6.2832 + t * (.03 + .008 * k) * uSpeed;
  float R = 46. + k * 6.; vec2 g = gauss(r.yz) * 1.5;
  return uP[3] + vec3(cos(th) * R * 1.2 + g.x, 13. + sin(th * 2. + k + t * .1) * 6. + k * 2.6 + g.y, sin(th) * R * .7 - 22. + g.x);
}
vec3 form(int k, vec4 r, vec4 q, float id, float t){
  vec3 T0;
  if (k == 0) return swarm(r, q, t);
  if (k == 1) return stream(r, q, t);
  if (k == 2) return lattice(r, q, id, t);
  if (k == 3) return launch(r, q, t);
  if (k == 4) return around(r, q, t);
  if (k == 5) return halo(r, id, t);
  T0 = halo(r, id, t); if (id < 74.) T0.y = -2.6; return T0;
}
vec3 curl(vec3 p, float t){
  p *= .23;
  return vec3(sin(p.y * 1.7 + t) + cos(p.z * 1.3 - t * .7), sin(p.z * 1.9 + t * .8) + cos(p.x * 1.1 + t * .5), sin(p.x * 1.5 - t * .6) + cos(p.y * 1.4 + t));
}
void main(){
  ivec2 ij = ivec2(gl_FragCoord.xy);
  vec4 P = texelFetch(uPos, ij, 0), S = texelFetch(uVel, ij, 0);
  float id = float(ij.x + ij.y * textureSize(uPos, 0).x);
  vec4 r = h4(id + 1.7), q = h4(id * 1.37 + 91.2);
  float mk = smoothstep(q.x * .55, q.x * .55 + .45, uMix);
  vec3 a = form(uA, r, q, id, uTime), T = a;
  if (uA != uB) T = mix(a, form(uB, r, q, id, uTime), mk);
  vec3 p = P.xyz, v = S.xyz;
  float pt = uTime - uPop; bool pop = pt > 0. && pt < 4. && uB == 5 && id >= 74.;
  if (pop && pt < .06 && distance(p, uP[4]) > 40.) { p = sunk(r); v = vec3(0.); } // 喷之前先挪到键盘底下
  if (pop) T = sunk(r);
  float ordA = uA == 2 ? 1. : uA == 5 && id < 74. ? -1. : 0., ordB = uB == 2 ? 1. : uB == 5 && id < 74. ? -1. : 0., ord = mix(ordA, ordB, mk), oa = abs(ord); // 1 排队，-1 平放着转圈
  float fast = mix(uA == 3 ? 1. : 0., uB == 3 ? 1. : 0., mk);
  if (P.w < .5) { oPos = vec4(T, 1.); oVel = vec4(0., 0., 0., ord); return; }
  // 循环队形从终点跳回起点时直接搬过去，不拉一条长线
  if (distance(T, p) > 14. && uA == uB) { oPos = vec4(T, 1.); oVel = vec4(v * .2, ord); return; }
  float ks = mix(5.5, 14., max(oa, fast)), kd = mix(3.2, 6., max(oa, fast));
  vec3 acc = (T - p) * ks - v * kd + curl(p, uTime * .6) * (1. - oa) * 2.6 * uCalm;

  // 鼠标是一阵风：沿视线推开，跟着手势带走
  vec3 d = p - uRayO; float along = dot(d, uRayD); vec3 off = d - uRayD * along;
  float rad = .055 * along + .8, k = exp(-dot(off, off) / (rad * rad));
  acc += (normalize(off + 1e-4) * (14. + 10. * length(uRayV)) + uRayV * 26.) * k * uWind;
  // 结尾点下载：卡片从键盘底下一起喷上来
  if (pop) { float k2 = smoothstep(q.y * .35, q.y * .35 + .12, pt) * (1. - smoothstep(1.2 + q.y, 2.6 + q.y, pt)); T += vec3((r.x - .5) * 26., 11. + 26. * r.w, (r.y - .5) * 22.) * k2; acc = (T - p) * 16. - v * 5.; }
  // 点一下：冲击波
  float bt = uTime - uBurst.w;
  if (bt > 0. && bt < 1.4) { vec3 b = p - uBurst.xyz; float br = length(b); acc += b / (br + .3) * 210. * exp(-pow(br - bt * 22., 2.) * .06) * exp(-bt * 2.2); }

  // 标题是风里的礁石：卡片从它四周绕过去
  if (uClearK > 0. && ord > -.5) {
    vec4 c = uVP * vec4(p, 1.);
    if (c.w > 0.) {
      vec2 s = c.xy / c.w, h = uClear.zw, m = s - uClear.xy;
      vec2 e = h - abs(m);
      if (e.x > -.12 && e.y > -.12) {
        float u = smoothstep(-.12, .18, min(e.x, e.y));
        float up = m.y > 0. ? 1. : -1.;
        acc += (uCamU * up + uCamR * .25 * sign(m.x)) * u * 26. * uClearK * c.w * .09;
      }
    }
  }
  if (uFrontW > 0.) {
    vec4 c = uVP * vec4(p, 1.);
    if (c.w > 0. && c.w < uFrontW) {
      vec2 m = c.xy / c.w - uFront.xy, e = uFront.zw - abs(m);
      if (min(e.x, e.y) > -.1) acc += (e.x < e.y ? uCamR * sign(m.x) : uCamU * -1.) * smoothstep(-.1, .1, min(e.x, e.y)) * 60.;
    }
  }
  v += acc * uDt;
  float sp = length(v), lim = mix(16. + distance(T, p) * 1.1, 60., fast); if (sp > lim) v *= lim / sp;
  p += v * uDt;
  oPos = vec4(p, 1.); oVel = vec4(v, pop ? -.66 : ord); // 喷上来的多数正面朝上，从正上方看才像卡片
}`,FE=`
float bar(vec2 p, vec2 c, vec2 h, float w){ vec2 q = abs(p - c) - h + h.y; float d = length(max(q, 0.)) + min(max(q.x, q.y), 0.) - h.y; return smoothstep(w, -w, d); }
float rbox(vec2 p, vec2 h, float r){ vec2 q = abs(p) - h + r; return length(max(q, 0.)) + min(max(q.x, q.y), 0.) - r; }
// p：卡面坐标（半宽 .5 × 半高 .36）
vec4 face(vec2 p, vec4 r, float w){
  float d = rbox(p, vec2(.5, .36), .1);
  float inkK = smoothstep(-w, w, d + .052);
  vec3 paper = r.x < .10 ? ORANGE : r.x < .24 ? SAGE : CREAM;
  vec3 c = paper; float det = smoothstep(.09, .03, w), t = 0.;
  if (r.y < .62) { for (int i = 0; i < 4; i++) { float f = fract(r.z * 7.31 * float(i + 2) + r.w); float hw = i == 3 ? .1 + .1 * f : .24 + .12 * f; t = max(t, bar(p, vec2(-.37 + hw, .19 - float(i) * .125), vec2(hw, .026), w)); } c = mix(c, INK, t * (r.z < .4 ? .55 : .34) * det); }
  else if (r.y < .82) { float b = smoothstep(w, -w, rbox(p - vec2(0., .02), vec2(.37, .22), .05)); vec3 im = mix(SAGE * .8, ORANGE, smoothstep(w, -w, length(p - vec2(.17, .09)) - .075)); im = mix(im, SAGE * .45, smoothstep(w, -w, p.y + .06 - .12 * sin(p.x * 9. + r.z * 6.))); c = mix(c, im, b * det); }
  else { for (int i = 0; i < 4; i++) { float f = fract(r.z * 5.17 * float(i + 3)); float x0 = -.37 + (i == 1 || i == 2 ? .1 : 0.); float hw = .08 + .15 * f; t = bar(p, vec2(x0 + hw, .19 - float(i) * .125), vec2(hw, .026), w); c = mix(c, i == 1 ? ORANGE * .9 : INK, t * .6 * det); } }
  return vec4(mix(c, INK, inkK), smoothstep(w, -w, d));
}`,NE=`
in vec2 aSign; in float aFace;
uniform highp sampler2D uPos, uVel; uniform float uSize, uTime, uShow, uFrontW; uniform vec4 uClear, uFront; uniform float uClearK; uniform vec3 uHand, uRing; uniform float uFly, uFlyK;
out vec3 vW, vN; out vec2 vP; flat out vec4 vR; out float vF;
${EE}
void main(){
  int W = textureSize(uPos, 0).x; ivec2 ij = ivec2(gl_InstanceID % W, gl_InstanceID / W);
  vec4 P = texelFetch(uPos, ij, 0), S = texelFetch(uVel, ij, 0); float id = float(gl_InstanceID);
  vec4 r = h4(id + 1.7), q = h4(id * 1.37 + 91.2); vR = vec4(q.y, q.z, r.x, q.w);
  float ord = max(S.w, 0.), ring = max(-S.w, 0.);
  vec3 v = S.xyz; float sp = length(v);
  vec3 f = normalize(v + vec3(.001, 0., .001) + (r.yzw - .5) * .9), up = normalize(vec3(0., 1., 0.) + (q.xyz - .5) * 1.5);
  vec3 s = normalize(cross(up, f)), n = cross(f, s);
  float fl = sin(uTime * (2.2 + r.y * 2.6) + r.z * 6.28) * .75 + (q.x - .5) * 1.4;
  vec3 n2 = n * cos(fl) + s * sin(fl), s2 = s * cos(fl) - n * sin(fl);
  // 排队时统一朝前
  f = normalize(mix(f, vec3(1., 0., 0.), ord)); n2 = normalize(mix(n2, vec3(0., .04, 1.), ord));
  if (ring > 0.) { vec2 w = P.xz - uRing.xz, e = max(abs(w) - 4.8, 0.); e = e.x + e.y > 1e-3 ? normalize(e) * sign(w) : vec2(1., 0.); f = normalize(mix(f, vec3(e.y, 0., -e.x), ring)); n2 = normalize(mix(n2, vec3(0., 1., 0.), ring)); }
  n2 = normalize(n2 - f * dot(n2, f)); s2 = cross(n2, f);
  float size = uSize * mix(.72 + .56 * r.y, 1.9, max(ord, ring * (id < 74. ? 1. : .5))) * uShow;
  vec4 c = projectionMatrix * viewMatrix * vec4(P.xyz, 1.);
  if (uClearK > 0. && c.w > 0. && (ring < .5 || id >= 74.)) { vec2 e = uClear.zw - abs(c.xy / c.w - uClear.xy); size *= 1. - uClearK * smoothstep(-.02, .12, min(e.x, e.y)); }
  if (c.w > 0. && c.w < uFrontW) { vec2 e = uFront.zw - abs(c.xy / c.w - uFront.xy); size *= 1. - smoothstep(-.03, .05, min(e.x, e.y)); }
  if (uFlyK > 0. && q.w <= .03) size *= .62 * smoothstep(.02, .2, uFly) * smoothstep(1., .94, uFly);
  size *= smoothstep(1.2, 4., c.w) * smoothstep(.8, 5.5, distance(P.xyz, uHand));
  vec3 p = P.xyz + (f * position.x + s2 * position.y + n2 * position.z) * size;
  vP = position.xy; vF = aFace; vW = p; vN = normalize(f * normal.x + s2 * normal.y + n2 * normal.z);
  gl_Position = projectionMatrix * viewMatrix * vec4(p, 1.);
}`,oR=`
in vec3 vW, vN; in vec2 vP; flat in vec4 vR; in float vF;
out vec4 o;
${FE}
void main(){
  vec3 N = normalize(vN), V = normalize(cameraPosition - vW);
  Mat m; m.emit = vec3(0.); m.coat = .12; m.rough = .55; m.ao = .95; m.sss = .7;
  if (vF > .5) { float w = max(fwidth(vP.x), fwidth(vP.y)) * .8 + .004; m.alb = face(vP, vR, w).rgb; } else { m.alb = INK; m.sss = 0.; }
  float sh = shadowAt(vW, N);
  vec3 c = lit(m, N, V, vW, sh);
  // 纸背着光会透亮
  c += m.alb * uSunCol * .3 * sat(-dot(N, uSun)) * sh * step(.5, vF);
  o = vec4(fogged(c, vW), 0.);
}`;function aR(){let W=[];for(let N=0;N<4;N++)for(let F=0;F<=3;F++){let q=(N+F/3)*Math.PI/2;W.push([(N===0||N===3?1:-1)*0.4+Math.cos(q)*0.1,(N<2?1:-1)*0.26+Math.sin(q)*0.1,Math.cos(q),Math.sin(q)])}let K=[],H=[],X=[],Y=[],U=W.length;for(let N of[1,-1]){let F=K.length/3;W.forEach((q)=>(K.push(q[0],q[1],N*0.028),H.push(0,0,N),X.push(1)));for(let q=1;q<U-1;q++)N>0?Y.push(F,F+q,F+q+1):Y.push(F,F+q+1,F+q)}let E=K.length/3;W.forEach((N)=>(K.push(N[0],N[1],0.028,N[0],N[1],-0.028),H.push(N[2],N[3],0,N[2],N[3],0),X.push(0,0)));for(let N=0;N<U;N++){let F=E+N*2,q=E+(N+1)%U*2;Y.push(F,F+1,q,q,F+1,q+1)}let G=new R8;return G.setAttribute("position",new q0(K,3)),G.setAttribute("normal",new q0(H,3)),G.setAttribute("aFace",new q0(X,1)),G.setIndex(Y),G}class nY{constructor(J,Q,Z){let $={type:C9,format:x9,minFilter:J9,magFilter:J9,depthBuffer:!1,count:2};this.a=new CJ(J,Q,$),this.b=new CJ(J,Q,$);let W=()=>new C;this.sim=new rJ({glslVersion:J8,vertexShader:"void main(){ gl_Position = vec4(position.xy, 0., 1.); }",fragmentShader:iR,depthTest:!1,depthWrite:!1,blending:b9,uniforms:{uPos:{value:null},uVel:{value:null},uTime:LJ.uTime,uDt:{value:0.016},uMix:{value:0},uWind:{value:0},uCalm:{value:1},uSpeed:{value:1},uA:{value:0},uB:{value:0},uP:{value:[W(),W(),W(),W(),W()]},uRayO:{value:W()},uRayD:{value:new C(0,0,-1)},uRayV:{value:W()},uCamR:{value:W()},uCamU:{value:W()},uVP:{value:new u0},uClear:{value:new HJ},uClearK:{value:0},uBurst:{value:new HJ(0,0,0,-9)},uSpin:{value:new HJ(34,7.5,-3.3,9.2)},uTilt:{value:new C(0.52,0.07,3.6)},uHand:{value:new C(-3.7,4.9,1.9)},uPack:{value:new C},uFly:{value:0},uPop:{value:-9},uFront:{value:new HJ},uFrontW:{value:0}}});let K=this.sim.uniforms,H={uPos:{value:null},uVel:{value:null},uSize:{value:0.62},uShow:{value:1},uClear:K.uClear,uClearK:K.uClearK,uFront:K.uFront,uFrontW:K.uFrontW,uHand:K.uHand,uFly:K.uFly,uFlyK:{value:0},uRing:{value:K.uP.value[4]}};this.uniforms=H;let X=aR();X.instanceCount=J*Q,this.mesh=new FJ(X,O9({vertexShader:NE,fragmentShader:oR,uniforms:H,defines:{SHADOW_TAPS:4}})),this.mesh.frustumCulled=!1,Z.add(this.mesh,W8(NE,H));let Y=9,U=new Float32Array(Y*4),E=5,G=()=>(E=E*16807%2147483647)/2147483647;for(let F=0;F<Y*4;F++)U[F]=G();let N=new R8;N.setAttribute("position",new q0([-1,-1,0,1,-1,0,1,1,0,-1,1,0],3)),N.setIndex([0,1,2,0,2,3]),N.setAttribute("aSeed",new L9(U,4)),N.instanceCount=Y,this.near=new FJ(N,O9({transparent:!0,depthWrite:!1,side:aJ,uniforms:{uAmount:{value:1},uOff:{value:new J0}},vertexShader:`
          in vec4 aSeed; uniform float uTime, uAmount; uniform vec2 uOff; out vec2 vP; flat out vec4 vR; flat out float vB; out vec3 vN;
          void main(){
            vec4 r = aSeed; float t = uTime * (.02 + .025 * r.x) + r.y;
            float z = -mix(2.6, 6.2, r.z), asp = projectionMatrix[1][1] / projectionMatrix[0][0];
            float side = r.w < .3 ? -1. : 1.;
            vec2 s = vec2(side > 0. ? mix(.98, 1.2, fract(r.x * 5.3 + r.z)) : -mix(1.12, 1.24, fract(r.x * 5.3)), fract(t) * 2.9 - 1.45) + uOff * (1. + r.z);
            vec3 c = vec3((s.x + projectionMatrix[2][0]) * -z / projectionMatrix[0][0], (s.y + projectionMatrix[2][1]) * -z / projectionMatrix[1][1], z);
            float a = uTime * (.35 + .4 * r.y) + r.x * 6.28, b = uTime * (.25 + .3 * r.w) + r.z * 6.28;
            mat3 M = mat3(cos(a), sin(a), 0., -sin(a), cos(a), 0., 0., 0., 1.) * mat3(1., 0., 0., 0., cos(b), sin(b), 0., -sin(b), cos(b));
            vB = mix(.17, .045, r.z); vP = position.xy * (vec2(.5, .36) + vB); vR = r.zwxy;
            vec3 p = c + M * vec3(vP, 0.) * .5 * uAmount; vN = mat3(inverse(viewMatrix)) * (M * vec3(0., 0., 1.));
            gl_Position = projectionMatrix * vec4(p, 1.);
          }`,fragmentShader:FE+`
          in vec2 vP; flat in vec4 vR; flat in float vB; in vec3 vN; out vec4 o;
          void main(){
            vec4 f = face(vP, vR, vB); vec3 N = normalize(vN); if (!gl_FrontFacing) N = -N;
            Mat m; m.alb = f.rgb; m.rough = .6; m.coat = 0.; m.ao = 1.; m.sss = .8; m.emit = vec3(0.);
            vec3 c = lit(m, N, vec3(0., 0., 1.), cameraPosition, 1.);
            o = vec4(c, f.a * .96);
          }`})),this.near.frustumCulled=!1,this.near.renderOrder=50,this.fresh=!0}step(J,Q){let Z=this.sim.uniforms;Z.uPos.value=this.a.textures[0],Z.uVel.value=this.a.textures[1],Z.uDt.value=Math.min(Q,0.03333333333333333),fK(J,this.sim,this.b),[this.a,this.b]=[this.b,this.a],this.uniforms.uPos.value=this.a.textures[0],this.uniforms.uVel.value=this.a.textures[1]}reset(J){J.setRenderTarget(this.a),J.clear(),J.setRenderTarget(null)}}var rR=new S0("#fff0dc"),CZ=128,Y6=84,sY=10,X6=CZ*sY,iY=0.056,TZ=100000000000000000000;function qE(J,Q,Z,$,W,K,H){K[0]=0,H[0]=-TZ,H[1]=TZ;let X=new Float64Array($);for(let Y=0;Y<$;Y++)X[Y]=J[Q+Y*Z];for(let Y=1,U=0,E=0;Y<$;Y++){do{let G=K[U];E=(X[Y]-X[G]+Y*Y-G*G)/(Y-G)/2}while(E<=H[U]&&--U>-1);U++,K[U]=Y,H[U]=E,H[U+1]=TZ}for(let Y=0,U=0;Y<$;Y++){while(H[U+1]<Y)U++;let E=K[U];J[Q+Y*Z]=X[E]+(Y-E)*(Y-E)}}var DE=(J,Q)=>{let Z=new Uint16Array(Q),$=new Float64Array(Q+1);for(let W=0;W<Q;W++)qE(J,W,Q,Q,0,Z,$);for(let W=0;W<Q;W++)qE(J,W*Q,1,Q,0,Z,$)},OE={"⇧":(J,Q)=>{J.lineWidth=Q*0.13,J.lineJoin=J.lineCap="round",J.beginPath();for(let[Z,$]of[[0,-0.36],[0.34,0],[0.16,0],[0.16,0.32],[-0.16,0.32],[-0.16,0],[-0.34,0]])J.lineTo(Z*Q,$*Q);J.closePath(),J.stroke()},"⌘":(J,Q)=>{J.lineWidth=Q*0.115,J.beginPath();let Z=0.13*Q,$=0.115*Q;for(let[W,K,H]of[[-1,-1,0],[1,-1,1],[1,1,2],[-1,1,3]])J.moveTo(W*Z,K*(Z+$)-K*$),J.arc(W*(Z+$),K*(Z+$),$,0,7);J.moveTo(-Z,-Z-$),J.rect(-Z,-Z,2*Z,2*Z),J.stroke()},"⏎":(J,Q)=>{J.lineWidth=Q*0.125,J.lineJoin=J.lineCap="round",J.beginPath(),J.moveTo(0.33*Q,-0.27*Q),J.lineTo(0.33*Q,0.1*Q),J.lineTo(-0.32*Q,0.1*Q),J.moveTo(-0.12*Q,-0.12*Q),J.lineTo(-0.34*Q,0.1*Q),J.lineTo(-0.12*Q,0.32*Q),J.stroke()},clip:(J,Q)=>i6(J,Q,()=>{J.arc(0.02*Q,0.02*Q,0.31*Q,-2.5,2.75)},[[-0.37,-0.32],[-0.25,-0.14],[-0.05,-0.2]],[[0.02,-0.14],[0.02,0.05],[0.14,0.12]]),crop:(J,Q)=>i6(J,Q,null,[[-0.2,-0.38],[-0.2,0.2],[0.38,0.2]],[[-0.38,-0.2],[0.2,-0.2],[0.2,0.38]]),task:(J,Q)=>i6(J,Q,()=>J.roundRect(-0.32*Q,-0.32*Q,0.64*Q,0.64*Q,0.15*Q),[[-0.15,0.01],[-0.03,0.13],[0.17,-0.12]]),tmpl:(J,Q)=>i6(J,Q,()=>J.roundRect(-0.27*Q,-0.36*Q,0.54*Q,0.72*Q,0.12*Q),[[-0.1,-0.14],[0.1,-0.14]],[[-0.1,0.03],[0.1,0.03]],[[-0.1,0.19],[0,0.19]]),paste:(J,Q)=>i6(J,Q,()=>{for(let Z of[-1,1]){let $=(K)=>Z*K*Q,W=(K)=>K*Q;J.moveTo($(0.14),W(-0.34)),J.bezierCurveTo($(0.3),W(-0.34),$(0.22),W(-0.06),$(0.36),W(0)),J.bezierCurveTo($(0.22),W(0.06),$(0.3),W(0.34),$(0.14),W(0.34))}},[[-0.07,0],[-0.07,0.001]],[[0.07,0],[0.07,0.001]]),eye:(J,Q)=>i6(J,Q,()=>{J.arc(0,0,0.1*Q,0,7)},[[-0.36,-0.17],[-0.36,-0.36],[-0.17,-0.36]],[[0.17,-0.36],[0.36,-0.36],[0.36,-0.17]],[[0.36,0.17],[0.36,0.36],[0.17,0.36]],[[-0.17,0.36],[-0.36,0.36],[-0.36,0.17]]),lock:(J,Q)=>i6(J,Q,()=>{J.roundRect(-0.3*Q,-0.08*Q,0.6*Q,0.44*Q,0.12*Q),J.moveTo(-0.18*Q,-0.08*Q),J.lineTo(-0.18*Q,-0.18*Q),J.arc(0,-0.18*Q,0.18*Q,Math.PI,0),J.lineTo(0.18*Q,-0.08*Q)},[[0,0.1],[0,0.18]])};function i6(J,Q,Z,...$){if(J.lineWidth=Q*0.075,J.lineJoin=J.lineCap="round",J.beginPath(),Z)Z();for(let W of $)W.forEach(([K,H],X)=>X?J.lineTo(K*Q,H*Q):J.moveTo(K*Q,H*Q));J.stroke()}class oY{constructor(J,Q){this.font=J,this.sun=Q,this.map=new Map,this.data=new Uint16Array(X6*X6).fill(n7.toHalfFloat(-40));let Z=new X9(this.data,X6,X6,_Q,D9);Z.minFilter=Z.magFilter=dJ,Z.needsUpdate=!0,this.tex=Z;let $=document.createElement("canvas");$.width=$.height=CZ,this.g=$.getContext("2d",{willReadFrequently:!0}),this.depth=W8("void main(){ gl_Position = projectionMatrix * viewMatrix * modelMatrix * vec4(position, 1.); }"),this.titles=[]}glyph(J){if(this.map.has(J))return this.map.get(J);let Q=this.map.size,Z=Q%sY*CZ,$=Math.floor(Q/sY)*CZ,W=this.g,K=CZ;if(W.clearRect(0,0,K,K),W.fillStyle=W.strokeStyle="#000",W.save(),OE[J])W.translate(K/2,K/2),OE[J](W,Y6);else W.font=`900 ${Y6}px ${this.font}, "PingFang SC", sans-serif`,W.textAlign="center",W.textBaseline="alphabetic",W.fillText(J,K/2,K/2+Y6*0.38);W.restore();let H=W.getImageData(0,0,K,K).data,X=new Float64Array(K*K),Y=new Float64Array(K*K),U=new Float32Array(K*K);for(let G=0;G<K*K;G++){let N=H[G*4+3]/255;if(N===0)X[G]=TZ,Y[G]=0;else if(N===1)X[G]=0,Y[G]=TZ;else{let F=0.5-N;X[G]=F>0?F*F:0,Y[G]=F<0?F*F:0}}DE(X,K),DE(Y,K);for(let G=0;G<K*K;G++)U[G]=Math.sqrt(Y[G])-Math.sqrt(X[G]),this.data[($+Math.floor(G/K))*X6+Z+G%K]=n7.toHalfFloat(U[G]);this.tex.needsUpdate=!0;let E={geo:tR(U,K,-iY*Y6,Z,$)};return this.map.set(J,E),E}stamp(J,Q,Z,$,W=AZ){let K=new FJ(this.glyph(J).geo,O9({vertexShader:`uniform vec4 uKey; uniform float uPress; uniform float uTime; ${vK}`+ME.replace("mat3 r = mat3(modelMatrix);","mat3 r = mat3(1., 0., 0., 0., 0., -1., 0., 1., 0.);").replace("vec4 w = modelMatrix * vec4(position, 1.);","vec3 q = vec3(position.x, position.z * .18, -position.y) * uKey.w; float e = .6, y = ground(uKey.xy); vec2 g = vec2(ground(uKey.xy + vec2(e, 0.)) - y, ground(uKey.xy + vec2(0., e)) - y) / e * .8; vec4 w = vec4(q.x + uKey.x, q.y + uKey.z + y + dot(g, q.xz) - uPress, q.z + uKey.y, 1.);"),fragmentShader:RE,side:aJ,uniforms:{uSdf:{value:this.tex},uFace:{value:W},uLit:{value:0},uRelief:{value:0.3},uRip:{value:$},uKey:{value:new HJ(Q.x+(Q.dx||0),Q.z+(Q.dz||0),0.6,Z)},uPress:{value:0}}}));return K.frustumCulled=!1,K.key=Q,K}title(J,Q={}){let Z={el:J,group:new gJ,items:[],opt:Q,shown:0},$=O9({vertexShader:ME,fragmentShader:RE,side:aJ,uniforms:{uSdf:{value:this.tex},uFace:{value:Q.color||rR},uLit:{value:0.16},uRelief:{value:1}}});Z.mat=$;let W=document.createTreeWalker(J,NodeFilter.SHOW_TEXT);while(W.nextNode()){let K=W.currentNode;for(let H=0;H<K.length;H++){let X=K.data[H];if(!X.trim())continue;let Y=new FJ(this.glyph(X).geo,$),U=new gJ;U.add(Y),Z.group.add(U),this.sun.add(Y,this.depth),Z.items.push({node:K,i:H,m:U,k:0,vk:0,rx:0,ry:0,z:0,vx:0,vy:0,vz:0,sx:0,sy:0})}}return this.titles.push(Z),Z}layout(J,Q,Z,$){let W=parseFloat(getComputedStyle(J.el).fontSize),K=document.createRange(),H=J.opt.dist||16,X=J.el.closest(".pin").getBoundingClientRect().top,Y=Q.projectionMatrix.elements,[U,E]=Q.userData.shift,G=2*H/Y[5]/$;J.fs=W,J.group.position.copy(Q.position),J.group.quaternion.copy(Q.quaternion);for(let N of J.items){K.setStart(N.node,N.i),K.setEnd(N.node,N.i+1);let F=K.getBoundingClientRect();N.sx=F.left+F.width/2,N.sy=F.top-X+F.height/2,N.m.position.set((N.sx/Z*2-1-U)*H/Y[0],(1-N.sy/$*2-E)*H/Y[5],-H),N.s0=W*G,N.z0=-H}}update(J,Q,Z,$,W,K,H){if(K!==J.show)J.show=K,J.at=0;J.at+=Q,Q=Math.min(Q,0.025);let X=J.fs,Y=Math.min(0.03,0.32/J.items.length)*(K?1:0.5),U=!1;for(let E=0;E<J.items.length;E++){let G=J.items[E],N=K===J.at>E*Y?1:0;if(H)G.k=K?1:0,G.vk=0;else{if(G.kick&&J.at>0.25+E*0.045)G.vk=7,G.kick=!1;G.vk+=((N-G.k)*(N?240:320)-G.vk*(N?17:36))*Q,G.k=Math.max(0,G.k+G.vk*Q)}if(!K&&G.k<0.004)G.k=G.vk=0;U||=G.k>0,G.m.visible=G.k>0,G.m.scale.setScalar(G.s0*Math.max(G.k,0.0001));let F=(Z-G.sx)/X,q=($-G.sy)/X,R=W?Math.exp(-(F*F+q*q)*1.1):0,O=(D,V,L)=>(L-V)*170-D*11;G.vx+=O(G.vx,G.rx,q*R*1.5)*Q,G.vy+=O(G.vy,G.ry,F*R*1.5)*Q,G.vz+=O(G.vz,G.z,R*0.42)*Q,G.rx+=G.vx*Q,G.ry+=G.vy*Q,G.z+=G.vz*Q,G.m.rotation.set(G.rx,G.ry,0),G.m.position.z=G.z0-G.z*G.s0}J.group.visible=U}}var ME=`
in vec2 aUv; in float aSide; centroid out vec3 vW, vN, vT, vB; centroid out vec2 vUv; centroid out float vSide;
void main(){ mat3 r = mat3(modelMatrix); vN = normalize(r * normal); vT = normalize(r[0]); vB = -normalize(r[1]); vUv = aUv; vSide = aSide;
  vec4 w = modelMatrix * vec4(position, 1.); vW = w.xyz; gl_Position = projectionMatrix * viewMatrix * w; }`,RE=`
centroid in vec3 vW, vN, vT, vB; centroid in vec2 vUv; centroid in float vSide; out vec4 o; uniform sampler2D uSdf; uniform vec3 uFace; uniform float uLit, uRelief;
void main(){
  vec3 V = normalize(cameraPosition - vW), N = normalize(vN); if (dot(N, V) < 0. && vSide > .5) N = -N;
  Mat m; m.emit = vec3(0.); m.ao = 1.; m.sss = 0.; m.alb = INK; m.rough = .34; m.coat = .7;
  if (vSide < .5) {
    const float T = 1. / ${X6}.;
    float s = texture(uSdf, vUv).r, w = min(fwidth(s) * .7 + .01, 2.), k = smoothstep(-w, w, s);
    vec2 g = vec2(texture(uSdf, vUv + vec2(1.5 * T, 0.)).r - texture(uSdf, vUv - vec2(1.5 * T, 0.)).r, texture(uSdf, vUv + vec2(0., 1.5 * T)).r - texture(uSdf, vUv - vec2(0., 1.5 * T)).r);
    float gl = length(g); vec2 d = gl > 1e-4 ? g / gl : vec2(0.); float live = smoothstep(.3, 2.2, gl);
    float q = clamp((s + ${(iY*Y6/2).toFixed(2)}) / ${(iY*Y6/2).toFixed(2)}, -1., 1.);
    float cord = -q / sqrt(max(1.05 - q * q, .05)) * .6, pillow = .62 * exp(-max(s, 0.) / 1.7);
    N = normalize(N - (vT * d.x + vB * d.y) * mix(cord, pillow * live, k) * uRelief);
    m.alb = mix(INK, uFace, k); m.sss = .5 * k; m.rough = mix(.32, .42, k); m.coat = mix(.75, .5, k);
    m.ao = mix(1., 1. - .3 * exp(-max(s, 0.) / 1.1), k);
    m.emit = uFace * uLit * k;
  }
  float sh = shadowAt(vW, normalize(vN));
  o = vec4(fogged(lit(m, N, V, vW, sh), vW), 0.);
}`;function tR(J,Q,Z,$,W){let K=new Map,H=new Map,X=(v,f,y)=>(f*Q+v)*2+y,Y=(v,f)=>J[f*Q+v]-Z,U=(v,f,y)=>{let m=X(v,f,y);if(!H.has(m)){let s=Y(v,f),h=y?Y(v+1,f):Y(v,f+1),e=s/(s-h);H.set(m,y?[v+e,f]:[v,f+e])}return m};for(let v=0;v<Q-1;v++)for(let f=0;f<Q-1;f++){let y=Y(f,v)>0,m=Y(f+1,v)>0,s=Y(f+1,v+1)>0,h=Y(f,v+1)>0,e=y|m<<1|s<<2|h<<3;if(e===0||e===15)continue;let c=()=>U(f,v,1),i=()=>U(f+1,v,0),G0=()=>U(f,v+1,1),U0=()=>U(f,v,0),o=($0,R0)=>K.set($0,R0);switch(e){case 1:o(c(),U0());break;case 2:o(i(),c());break;case 3:o(i(),U0());break;case 4:o(G0(),i());break;case 5:o(c(),i()),o(G0(),U0());break;case 6:o(G0(),c());break;case 7:o(G0(),U0());break;case 8:o(U0(),G0());break;case 9:o(c(),G0());break;case 10:o(i(),G0()),o(U0(),c());break;case 11:o(i(),G0());break;case 12:o(U0(),i());break;case 13:o(c(),i());break;case 14:o(U0(),c());break}}let E=[];while(K.size){let v=K.keys().next().value,f=[],y=v;while(K.has(y)){f.push(H.get(y));let m=K.get(y);K.delete(y),y=m}if(f.length>6)E.push(eR(f,0.12))}let G=(v)=>v.reduce((f,y,m)=>{let s=v[(m+1)%v.length];return f+y[0]*s[1]-s[0]*y[1]},0)/2,N=E.filter((v)=>v.length>2&&Math.abs(G(v))>3).map((v)=>({l:v,a:G(v)})),F=N.reduce((v,f)=>Math.abs(f.a)>Math.abs(v.a)?f:v,N[0]),q=N.filter((v)=>v.a*F.a>0),R=N.filter((v)=>v.a*F.a<0),O=(v,f)=>{let y=!1;for(let m=0,s=f.length-1;m<f.length;s=m++)if(f[m][1]>v[1]!==f[s][1]>v[1]&&v[0]<(f[s][0]-f[m][0])*(v[1]-f[m][1])/(f[s][1]-f[m][1])+f[m][0])y=!y;return y};q.forEach((v)=>v.h=[]);for(let v of R){let f=q.filter((y)=>O(v.l[0],y.l)).sort((y,m)=>Math.abs(y.a)-Math.abs(m.a))[0];if(f)f.h.push(v.l)}let D=[],V=[],L=[],B=[],_=[],k=0.15,M=0.34,I=(v)=>(v[0]+0.5-Q/2)/Y6,A=(v)=>(Q/2-v[1]-0.5)/Y6,j=(v,f,y,m,s,h)=>{D.push(I(v),A(v),f),V.push(y,m,s),L.push(($+v[0]+0.5)/X6,(W+v[1]+0.5)/X6),B.push(h)};for(let v of q){let f=(i)=>i.map((G0)=>new J0(I(G0),A(G0))),y=f(v.l),m=v.h.map(f),s=[v.l,...v.h].flat(),h=D.length/3,e=F9.triangulateShape(y,m);s.forEach((i)=>j(i,k,0,0,1,0));let c=F9.area(y)>0;for(let[i,G0,U0]of e)c?_.push(h+i,h+G0,h+U0):_.push(h+i,h+U0,h+G0);for(let i of[v.l,...v.h]){let G0=D.length/3,U0=i.length;i.forEach((o,$0)=>{let R0=i[($0+U0-1)%U0],p0=i[($0+1)%U0],b0=p0[0]-R0[0],A0=p0[1]-R0[1],XJ=Math.hypot(b0,A0)||1,t0=F.a>0?1:-1;j(o,k,A0/XJ*t0,b0/XJ*t0,0.15,1),j(o,k-M,A0/XJ*t0,b0/XJ*t0,0,1)});for(let o=0;o<U0;o++){let $0=G0+o*2,R0=G0+(o+1)%U0*2;_.push($0,$0+1,R0,R0,$0+1,R0+1)}}}let S=new i0;return S.setAttribute("position",new q0(D,3)),S.setAttribute("normal",new q0(V,3)),S.setAttribute("aUv",new q0(L,2)),S.setAttribute("aSide",new q0(B,1)),S.setIndex(_),S.computeBoundingSphere(),S}function eR(J,Q){let Z=new Uint8Array(J.length),$=[[0,J.length-1]];Z[0]=Z[J.length-1]=1;while($.length){let[W,K]=$.pop(),[H,X]=J[W],[Y,U]=J[K],E=Math.hypot(Y-H,U-X)||0.000001,G=0,N=-1;for(let F=W+1;F<K;F++){let q=Math.abs((J[F][0]-H)*(U-X)-(J[F][1]-X)*(Y-H))/E;if(q>G)G=q,N=F}if(G>Q)Z[N]=1,$.push([W,N],[N,K])}return J.filter((W,K)=>Z[K])}var yK=[{id:"hero",c:[0.4,4.9,0],w:11.6,h:10.6,az:-9,el:-3.5,fov:34,l:[0.5,0.1,0.97,0.83],p:[0.04,0.27,0.96,0.625],look:"day"},{id:"collect",c:[-4.7,6.4,1],w:20.6,h:13.4,az:-13,el:1.5,fov:30,l:[0.405,0.08,0.99,0.93],p:[0.02,0.28,0.98,0.66],look:"day"},{id:"arrange",c:[26,7.2,6],w:11.6,h:13.6,az:12,el:5,fov:30,l:[0.06,0.115,0.56,0.95],p:[0.06,0.24,0.94,0.68],look:"warm"},{id:"check",c:[26,7.4,6],w:11,h:12.6,az:-8,el:2,fov:28,l:[0.05,0.1,0.57,0.97],p:[0.05,0.24,0.95,0.7],look:"night"},{id:"send",c:[49.6,7.2,-14.6],w:20.5,h:14.4,az:-22,el:3,fov:30,l:[0.41,0.06,1,0.95],p:[0.02,0.24,1,0.68],look:"dusk"},{id:"fusion",c:[52,8.2,-16],w:27,h:15.4,az:-20,el:1.5,fov:28,l:[0.1,0.25,0.9,0.835],p:[0.02,0.24,0.98,0.58],look:"cool"},{id:"more",c:[40,2.3,12.2],w:13.4,h:15.2,az:13,el:42,fov:26,l:[0.5,0.09,0.985,0.965],p:[0.03,0.17,0.97,0.66],look:"cool"},{id:"download",c:[40,1.2,14],w:18.7,h:18.7,az:0,el:89.2,fov:22,l:[0.42,0.02,0.985,0.985],p:[0.02,0.17,0.98,0.79],pk:0.8,look:"last"}],ZJ=(...J)=>J,z9={day:{sun:ZJ(0.7,0.42,0.58),col:ZJ(1.88,1.62,1.28),a:ZJ(0.1,0.27,0.275),b:ZJ(0.34,0.5,0.42),c:ZJ(0.98,0.84,0.62),g:ZJ(0.5,0.3,0.12),bo:ZJ(0.17,0.2,0.15),amb:1,fog:0.017,disc:0,shaft:0,shaftCol:ZJ(1,0.7,0.4),box:0.8,back:ZJ(0,0,0),lamp:0,lit:0.16,bloom:0.22,vig:0.2,gain:ZJ(1.13,1.12,1.1),lift:ZJ(-0.012,-0.011,-0.009),dark:0}};z9.warm={...z9.day,sun:ZJ(-0.62,0.46,0.6),col:ZJ(1.72,1.46,1.16),a:ZJ(0.3,0.25,0.19),b:ZJ(0.74,0.37,0.165),c:ZJ(1,0.63,0.34),g:ZJ(0.4,0.22,0.08),bo:ZJ(0.24,0.18,0.12),fog:0.014,lit:0.42};z9.night={...z9.day,sun:ZJ(0.3,0.7,-0.5),col:ZJ(0.05,0.07,0.09),a:ZJ(0.006,0.011,0.014),b:ZJ(0.012,0.022,0.026),c:ZJ(0.05,0.04,0.03),g:ZJ(0.02,0.02,0.02),bo:ZJ(0.02,0.014,0.008),amb:1,fog:0.02,box:0.05,back:ZJ(1.35,0.42,0.06),lamp:1,lit:0.66,bloom:0.55,vig:0.42,dark:1};z9.dusk={...z9.day,sun:ZJ(0.225,0.1,-0.97),col:ZJ(2.6,1.15,0.4),a:ZJ(0.045,0.1,0.12),b:ZJ(0.12,0.2,0.21),c:ZJ(0.5,0.3,0.17),g:ZJ(1.05,0.36,0.075),bo:ZJ(0.12,0.14,0.13),amb:1.9,fog:0.012,disc:1,shaft:0.32,shaftCol:ZJ(1,0.62,0.34),lit:0.42,bloom:0.3,vig:0.26};z9.cool={...z9.day,sun:ZJ(-0.55,0.62,0.55),col:ZJ(1.5,1.4,1.18),a:ZJ(0.22,0.42,0.4),b:ZJ(0.5,0.66,0.55),c:ZJ(0.94,0.92,0.76)};z9.last={...z9.day,sun:ZJ(-0.66,0.46,-0.52),col:ZJ(2.05,1.72,1.26),a:ZJ(0.3,0.42,0.37),b:ZJ(0.5,0.6,0.48),c:ZJ(0.95,0.86,0.66),amb:0.92};var aY=Math.PI/180,wZ=(J,Q,Z)=>J+(Q-J)*Z,JV=(J)=>J*J*J*(J*(J*6-15)+10);class rY{constructor(J){this.cam=J,this.o={az:0,el:0,vaz:0,vel:0},this.p={x:0,y:0},this.v=new C}resize(J,Q,Z){this.W=J,this.H=Q,this.tall=J/Q<=1;let $=J/Q;this.fit=yK.map((W,K)=>{let[H,X,Y,U]=this.tall?W.p:W.l,E=Z[K];if(this.tall||E.mid)X=Math.max(X,E.top+0.012),U=Math.max(X+0.3,Math.min(U,E.bottom+(E.mid?-0.01:0.02)));else if(E.right)Y=Math.min(Y,E.left-0.004);else H=Math.max(H,E.end+0.004);let G=W.fov*(this.tall?1.55:1),N=Math.tan(G*aY/2),F=this.tall&&W.pk||1,q=Math.max(W.h*F/(2*N*(U-X)),W.w*F/(2*N*$*(Y-H)));return{c:W.c,az:W.az,el:this.tall?Math.max(W.el,2.5):W.el,fov:G,dist:q,sx:H+Y-1,sy:1-X-U}})}pose(J,Q,Z){let $=(Q.az+Z.az)*aY,W=Math.min(89.4,Q.el+Z.el)*aY;J.position.set(Q.c[0]+Math.sin($)*Math.cos(W)*Q.dist,Math.max(Q.c[1]+Math.sin(W)*Q.dist,1.25),Q.c[2]+Math.cos($)*Math.cos(W)*Q.dist),J.up.set(0,1,0),J.fov=Q.fov,J.aspect=this.W/this.H,J.lookAt(...Q.c),J.updateProjectionMatrix(),J.projectionMatrix.elements[8]=-Q.sx,J.projectionMatrix.elements[9]=-Q.sy,J.projectionMatrixInverse.copy(J.projectionMatrix).invert(),J.updateMatrixWorld(),J.userData.shift=[Q.sx,Q.sy]}still(J,Q){this.pose(Q,this.fit[J],{az:0,el:0})}update(J,Q,Z){let $=yK.length-1,W=Math.min($-1,Math.max(0,Math.floor(J))),K=JV(Math.min(1,Math.max(0,J-W))),H=this.fit[W],X=this.fit[W+1],Y={};for(let D of["az","el","fov","sx","sy"])Y[D]=wZ(H[D],X[D],K);Y.dist=Math.exp(wZ(Math.log(H.dist),Math.log(X.dist),K)),Y.c=H.c.map((D,V)=>wZ(D,X.c[V],K));let U=Math.hypot(H.c[0]-X.c[0],H.c[2]-X.c[2]),E=Math.sin(K*Math.PI);Y.el+=E*Math.min(9,U*0.35),Y.dist*=1+E*Math.min(0.35,U*0.012);let G=this.o;if(!G.held)G.vaz+=(-G.az*5-G.vaz*4.2)*Q,G.vel+=(-G.el*5-G.vel*4.2)*Q,G.az+=G.vaz*Q,G.el+=G.vel*Q;let N=Z?0:1,F=J>$-0.5?0.25:1;this.pose(this.cam,Y,{az:G.az+this.p.x*2.6*N*F,el:G.el+this.p.y*-1.3*N*F}),this.now=Y;let q=z9[yK[W].look],R=z9[yK[W+1].look],O={};for(let D in q)O[D]=Array.isArray(q[D])?q[D].map((V,L)=>wZ(V,R[D][L],K)):wZ(q[D],R[D],K);return LJ.uSun.value.set(...O.sun).normalize(),LJ.uSunCol.value.set(...O.col),LJ.uSkyA.value.set(...O.a),LJ.uSkyB.value.set(...O.b),LJ.uSkyC.value.set(...O.c),LJ.uGlow.value.set(...O.g),LJ.uBounce.value.set(...O.bo),LJ.uAmb.value=O.amb,LJ.uFog.value=O.fog,LJ.uFogNear.value=Y.dist*0.92,LJ.uDisc.value=O.disc,LJ.uBox.value=O.box,LJ.uBack.value.set(...O.back),this.look=O,O}}var x8={hero:"按两下 ⇧ Shift 试试",got:["收到","又一条","还有一条","收齐了"],collect:"按两下 ⇧ Shift",touch:{hero:"点下面收一张",collect:"点一下收进来"},boop:["嘿","痒","再来","在呢"]};function VE(J,Q){let Z=[],$=60,W=0,K=0,H=0,X=1,Y=(U)=>{$=20,Q(X=Math.min(1,X*U))};return(U)=>{if(!J||U>250||--$>0)return;if(Z.push(U),Z.length<50)return;let E=Z.sort((G,N)=>G-N)[25];if(Z=[],W&&E>W*0.9)return J=!1,Y(1.25);if(W=0,E<21)return void(X<1&&++K>4&&H<2&&(H++,K=0,Y(1.25)));if(K=0,X<0.5)return void(J=!1);W=E,Y(0.8)}}var QV=(()=>{let Q=[],Z=[],$=[],W=[],K=[],H=[];for(let F=0;F<4;F++)for(let q=0;q<=6;q++){let R=(F+q/6)*Math.PI/2;Q.push([Math.cos(R),Math.sin(R),F===0||F===3?1:-1,F<2?1:-1])}let X=Q.length,Y=(F,q,R,O,D)=>(Q.forEach((V)=>(Z.push(V[0],V[1],q),$.push(V[2],V[3]),W.push(V[0]*O,V[1]*O,D),K.push(F,R))),Z.length/3-X),U=Y(0.05,1,0,0,1),E=Y(0.05,-1,0,0,-1);for(let F=1;F<X-1;F++)H.push(U,U+F,U+F+1,E,E+F+1,E+F);let G=[Y(0.05,1,0,0.35,1),Y(0,1,0.06,1,0.25),Y(0,-1,0.06,1,-0.25),Y(0.05,-1,0,0.35,-1)];for(let F=0;F<3;F++)for(let q=0;q<X;q++){let R=(q+1)%X;H.push(G[F]+q,G[F+1]+q,G[F]+R,G[F]+R,G[F+1]+q,G[F+1]+R)}let N=new i0;return N.setAttribute("position",new q0(Z,3)),N.setAttribute("normal",new q0(W,3)),N.setAttribute("aSign",new q0($,2)),N.setAttribute("aRing",new q0(K,2)),N.setIndex(H),N})(),LE=`
in vec2 aSign, aRing; uniform vec2 uHalf; uniform float uR, uT;
vec3 place(){ return vec3(aSign * (uHalf - uR) + position.xy * (uR - aRing.x), position.z * (uT * .5 - aRing.y)); }`,ZV=LE+`
centroid out vec3 vW, vN, vTx, vB; centroid out vec2 vP; centroid out float vF;
void main(){ vec3 p = place(); vP = p.xy; vF = step(.99, normal.z);
  mat3 r = mat3(modelMatrix); vN = normalize(r * normalize(normal)); vTx = normalize(r[0]); vB = normalize(r[1]);
  vec4 w = modelMatrix * vec4(p, 1.); vW = w.xyz; gl_Position = projectionMatrix * viewMatrix * w; }`,$V=`
centroid in vec3 vW, vN, vTx, vB; centroid in vec2 vP; centroid in float vF; out vec4 o;
uniform sampler2D uTex; uniform vec2 uHalf, uTexSize; uniform float uR, uEdge, uLit, uZoom, uDim;
float box(vec2 p, vec2 h, float r){ vec2 q = abs(p) - h + r; return length(max(q, 0.)) + min(max(q.x, q.y), 0.) - r; }
void main(){
  vec3 V = normalize(cameraPosition - vW), N = normalize(vN);
  Mat m; m.emit = vec3(0.); m.ao = 1.; m.sss = 0.; m.alb = INK; m.rough = .34; m.coat = .7;
  if (vF > .5) {
    float s = -box(vP, uHalf, uR) - uEdge, e = .01, w = min(fwidth(s) * .7 + 1e-4, uEdge * .45), k = smoothstep(-w, w, s); // 限住：轮廓边上的像素导数不准，会把纸色漏到黑边上
    vec2 d = vec2(box(vP + vec2(e, 0.), uHalf, uR) - box(vP - vec2(e, 0.), uHalf, uR), box(vP + vec2(0., e), uHalf, uR) - box(vP - vec2(0., e), uHalf, uR));
    d = -d / max(length(d), 1e-5);
    float q = clamp((s + uEdge * .5) / (uEdge * .5), -1., 1.);
    float cord = -q / sqrt(max(1.05 - q * q, .05)) * .6, pillow = .55 * exp(-max(s, 0.) / .07);
    N = normalize(N - (vTx * d.x + vB * d.y) * mix(cord, pillow, k));
    vec2 f = uHalf - uEdge, uv = vec2(vP.x + f.x, f.y - vP.y) / uZoom / uTexSize;
    vec3 t = texture(uTex, uv, -.7).rgb; t = mix(t, t * t, .42) * uDim; // 纸面压暗一点，字才够黑
    m.alb = mix(INK, t, k); m.sss = .25 * k; m.rough = mix(.32, .5, k); m.coat = mix(.75 * smoothstep(1., .5, abs(q)), .22, k);
    m.ao = mix(1., 1. - .28 * exp(-max(s, 0.) / .05), k); m.emit = t * uLit * k;
  } else { m.rough = .7; m.coat = 0.; if (dot(N, V) < 0.) N = -N; } // 侧边斜面不到一像素宽，有反光会断成一截截亮线
  float sh = shadowAt(vW, normalize(vN));
  o = vec4(fogged(lit(m, N, V, vW, sh), vW), 0.);
}`,WV=LE+"void main(){ gl_Position = projectionMatrix * viewMatrix * modelMatrix * vec4(place(), 1.); }",tY=new u0,bK=new C,SZ=new C;class K8{constructor(J,{w:Q,h:Z,t:$=0.3,r:W=0.45,edge:K=0.13,px:H=130,texW:X,texH:Y,zoom:U=1,draw:E,lit:G=0.05}){this.w=Q,this.h=Z,this.draw=E,this.tw=X||Q-K*2,this.th=Y||Z-K*2;let N=this.canvas=document.createElement("canvas");N.width=Math.round(this.tw*H),N.height=Math.round(this.th*H),this.g=N.getContext("2d"),this.k=H/100;let F=this.tex=new u6(N);F.colorSpace=SQ,F.anisotropy=8,F.flipY=!1,this.u={uTex:{value:F},uHalf:{value:new J0(Q/2,Z/2)},uTexSize:{value:new J0(this.tw,this.th)},uR:{value:W},uT:{value:$},uEdge:{value:K},uLit:{value:G},uZoom:{value:U},uDim:{value:0.86}};let q=this.mesh=new FJ(QV,O9({vertexShader:ZV,fragmentShader:$V,uniforms:this.u}));q.frustumCulled=!1,J.add(q,W8(WV,{uHalf:this.u.uHalf,uR:this.u.uR,uT:this.u.uT})),this.pos=q.position,this.rot=q.rotation}paint(J={}){let Q=this.g;Q.setTransform(this.k,0,0,this.k,0,0),Q.clearRect(0,0,this.tw*100,this.th*100);let Z=this.draw(Q,this.tw*100,this.th*100,J);return this.tex.needsUpdate=!0,this.state=J,Z}resize(J,Q){this.w=J,this.h=Q,this.u.uHalf.value.set(J/2,Q/2)}scale(J){this.mesh.scale.setScalar(Math.max(J,0.0001)),this.mesh.visible=J>0.004}hit(J,Q=0){if(!this.mesh.visible)return null;if(tY.copy(this.mesh.matrixWorld).invert(),bK.copy(J.origin).applyMatrix4(tY),SZ.copy(J.direction).transformDirection(tY),Math.abs(SZ.z)<0.00001)return null;let Z=(this.u.uT.value/2-bK.z)/SZ.z;if(Z<0)return null;let $=bK.x+SZ.x*Z,W=bK.y+SZ.y*Z;return Math.abs($)<=this.w/2+Q&&Math.abs(W)<=this.h/2+Q?{x:$,y:W}:null}}var x={ink:"#2f2a27",soft:"rgba(47,42,39,.62)",line:"rgba(47,42,39,.16)",paper:"#fff6ea",cream:"#fdebd9",sage:"#d4dec6",sage2:"#c3d0b3",orange:"#fd8c2c",ear:"#cd5e15",pick:"#ffd2a3",night:"#2f2a27"},Z0=(J,Q,Z,$,W=34,{w:K=500,c:H=x.ink,f:X='-apple-system,BlinkMacSystemFont,"PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif',a:Y="left"}={})=>{return J.font=`${K} ${W}px ${X}`,J.fillStyle=H,J.textAlign=Y,J.textBaseline="middle",J.fillText(Q,Z,$),J.measureText(Q).width},P0=(J,Q,Z,$,W,K,H,X,Y=5)=>{if(J.beginPath(),J.roundRect(Q,Z,$,W,K),H)J.fillStyle=H,J.fill();if(X)J.strokeStyle=X,J.lineWidth=Y,J.stroke()},hK=(J,Q,Z,$,W)=>Q&&Q.complete&&Q.naturalWidth&&J.drawImage(Q,Z,$,W,W),o6={chat:(J,Q,Z,$)=>{P0(J,Q,Z,$,$,$*0.26,x.sage,x.ink,$*0.08),P0(J,Q+$*0.22,Z+$*0.27,$*0.56,$*0.36,$*0.15,x.ink),J.beginPath(),J.moveTo(Q+$*0.34,Z+$*0.6),J.lineTo(Q+$*0.34,Z+$*0.8),J.lineTo(Q+$*0.54,Z+$*0.6),J.fill()},web:(J,Q,Z,$)=>{P0(J,Q,Z,$,$,$*0.26,x.cream,x.ink,$*0.08),J.lineWidth=$*0.07,J.beginPath(),J.arc(Q+$/2,Z+$/2,$*0.27,0,7),J.moveTo(Q+$*0.23,Z+$/2),J.lineTo(Q+$*0.77,Z+$/2),J.ellipse(Q+$/2,Z+$/2,$*0.12,$*0.27,0,0,7),J.stroke()},code:(J,Q,Z,$)=>{P0(J,Q,Z,$,$,$*0.26,x.orange,x.ink,$*0.08),J.lineWidth=$*0.09,J.lineCap=J.lineJoin="round",J.beginPath(),J.moveTo(Q+$*0.4,Z+$*0.32),J.lineTo(Q+$*0.24,Z+$*0.5),J.lineTo(Q+$*0.4,Z+$*0.68),J.moveTo(Q+$*0.6,Z+$*0.32),J.lineTo(Q+$*0.76,Z+$*0.5),J.lineTo(Q+$*0.6,Z+$*0.68),J.stroke()},term:(J,Q,Z,$)=>{P0(J,Q,Z,$,$,$*0.26,x.ink,x.ink,$*0.08),J.strokeStyle=x.cream,J.lineWidth=$*0.09,J.lineCap=J.lineJoin="round",J.beginPath(),J.moveTo(Q+$*0.26,Z+$*0.34),J.lineTo(Q+$*0.44,Z+$*0.5),J.lineTo(Q+$*0.26,Z+$*0.66),J.moveTo(Q+$*0.54,Z+$*0.68),J.lineTo(Q+$*0.76,Z+$*0.68),J.stroke()}};function jZ(J,Q,Z,$,W,K){J.fillStyle=K?"#3a3531":x.paper,J.fillRect(0,0,Q,Z),J.fillStyle=K?"#4a443f":x.sage,J.fillRect(0,0,Q,74),J.fillStyle=x.ink,J.fillRect(0,74,Q,6),[x.orange,x.cream,"#9fb48c"].forEach((Y,U)=>{J.beginPath(),J.arc(38+U*34,37,10.5,0,7),J.fillStyle=Y,J.fill(),J.lineWidth=4,J.strokeStyle=x.ink,J.stroke()}),J.font='600 31px -apple-system,BlinkMacSystemFont,"PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif';let H=J.measureText($).width,X=(Q-H)/2+22;if(typeof W==="string")o6[W](J,X-50,18,38);else hK(J,W,X-50,17,40);Z0(J,$,X,39,31,{w:600,c:K?x.cream:x.ink})}var eY=(J,Q,Z,$,W)=>P0(J,Q,Z,$,W,9,x.pick),_E=[[440,338,640,118],[430,330,720,170],[430,300,760,176],[430,310,790,210]],PE=[(J,Q,Z)=>{jZ(J,Q,Z,"群聊","chat");let $=(W,K,H)=>{J.beginPath(),J.arc(64,W,30,0,7),J.fillStyle=K,J.fill(),J.lineWidth=5,J.strokeStyle=x.ink,J.stroke(),Z0(J,H,64,W+2,26,{w:700,a:"center"})};$(150,x.sage,"林"),Z0(J,"小林",112,128,25,{c:x.soft}),P0(J,110,148,440,66,20,x.cream),Z0(J,"导出接口又挂了，谁看一下",132,182,33),$(290,x.orange,"哲"),Z0(J,"阿哲",112,264,25,{c:x.soft}),P0(J,110,284,650,118,20,x.cream),eY(J,126,296,616,94),Z0(J,"日志发到 ops@example.com，",132,321,33),Z0(J,"机器 10.2.3.18，先回滚再排查。",132,366,33),P0(J,30,Z-82,Q-60,58,20,null,x.line,4),Z0(J,"发消息",58,Z-52,30,{c:x.soft})},(J,Q,Z)=>{jZ(J,Q,Z,"网页","web"),Z0(J,"代码审查提示词",56,144,44,{w:700}),Z0(J,"收藏 218",56,200,26,{c:x.soft}),eY(J,44,236,Q-108,142),["先指出这段代码里会越界的地方，","再给出最小改动的修复，","不要重写整个函数。"].forEach(($,W)=>Z0(J,$,56,262+W*46,34)),P0(J,56,410,Q-190,15,8,x.line),P0(J,56,442,Q-300,15,8,x.line)},(J,Q,Z)=>{jZ(J,Q,Z,"编辑器","code"),eY(J,78,176,Q-110,148),[["// 按序号取卡片",x.soft],["func (q *Queue) pick(i int) Card {"],["    return q.cards[i]"],["}"],[""],["func (q *Queue) push(c Card) {"],["    q.cards = append(q.cards, c)"]].forEach(([W,K],H)=>{Z0(J,String(41+H),56,132+H*48+(H?20:8),27,{f:'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace',c:"rgba(47,42,39,.38)",a:"right"}),Z0(J,W,88,132+H*48+(H?20:8),31,{f:'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace',c:K||(H===1||H===5?x.ear:x.ink)})})},(J,Q,Z)=>{jZ(J,Q,Z,"终端","term",!0),P0(J,30,176,Q-60,178,9,"rgba(253,140,44,.36)");let $={f:'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace',c:x.cream};Z0(J,"$ cd queue",48,134,31,$),Z0(J,"$ API_KEY=sk-9f3a7c21e8 go run .",48,206,31,$),Z0(J,"panic: index out of range [3]",48,252,31,{f:'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace',c:"#ffb36e"}),Z0(J,"goroutine 1 [running]:",48,298,31,$),Z0(J,"main.pick(0x3)",48,338,31,$),Z0(J,"$",48,404,31,$),J.fillStyle=x.cream,J.fillRect(80,388,17,33)}];function BE(J,Q,Z,$,W,K,H,X='-apple-system,BlinkMacSystemFont,"PingFang SC","Hiragino Sans GB","Microsoft YaHei",sans-serif'){J.font=`400 ${$}px ${X}`;let Y=J.measureText(W).width;J.font=`700 ${$*0.86}px ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace`;let U=J.measureText(K).width+26,E=H*H*(3-2*H),G=Y+(U-Y)*E;if(H<0.5)J.globalAlpha=1-H*2,Z0(J,W,Q,Z,$,{f:X}),J.globalAlpha=1;if(H>0)J.save(),J.beginPath(),J.rect(Q-4,Z-$,(G+8)*Math.min(1,H*1.6),$*2),J.clip(),P0(J,Q+1,Z-$*0.68,G-2,$*1.34,10,x.orange,x.ink,4),Z0(J,K,Q+14,Z+1,$*0.86,{w:700,f:'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace'}),J.restore();else{J.strokeStyle=x.ear,J.lineWidth=4,J.beginPath();for(let N=0;N<=Y;N+=4)J.lineTo(Q+N,Z+$*0.66+Math.sin(N*0.42)*3);J.stroke()}return G}var AE=[{card:0,x:-0.9,y:0.43},{card:0,x:-2.1,y:-0.06},{card:3,x:-0.6,y:0.47}],IE=[["chat","群聊"],["web","网页"],["code","编辑器"],["term","终端截图"]],KV=[(J,Q)=>{let Z=112+Z0(J,"日志发到 ",112,54,34);Z+=BE(J,Z,54,34,"ops@example.com","[EMAIL_01]",Q.f0||0),Z0(J,"，",Z,54,34),Z=112+Z0(J,"机器 ",112,103,34),Z+=BE(J,Z,103,34,"10.2.3.18","[IP_ADDRESS_01]",Q.f1||0),Z0(J,"，先回滚再排查。",Z,103,34)},(J)=>{Z0(J,"先指出这段代码里会越界的地方，再给出最小",112,54,34),Z0(J,"改动的修复，不要重写整个函数。",112,103,34)},(J)=>{Z0(J,"func (q *Queue) pick(i int) Card {",112,42,29,{f:'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace',c:x.ear}),Z0(J,"    return q.cards[i]",112,79,29,{f:'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace'}),Z0(J,"}",112,116,29,{f:'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace'})},(J,Q,Z)=>{P0(J,112,18,Z-144,114,16,x.ink);let $={f:'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace',c:x.cream},W=134+Z0(J,"$ API_KEY=",134,50,28,$),K=Z0(J,"sk-9f3a7c21e8",W,50,28,$),H=Q.f2||0;if(H>0)P0(J,W-3,32,(K+6)*Math.min(1,H*1.2),36,6,x.orange);else{J.strokeStyle=x.orange,J.lineWidth=4,J.beginPath();for(let X=0;X<=K;X+=4)J.lineTo(W+X,69+Math.sin(X*0.42)*3);J.stroke()}Z0(J," go run .",W+K,50,28,$),Z0(J,"panic: index out of range [3]",134,99,28,{f:'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace',c:"#ffb36e"})}],kE=(J)=>(Q,Z,$,W)=>{Q.fillStyle=x.paper,Q.fillRect(0,0,Z,$),Q.beginPath(),Q.arc(58,56,29,0,7),Q.fillStyle=W.no===1&&J===1?x.orange:x.sage,Q.fill(),Q.lineWidth=5,Q.strokeStyle=x.ink,Q.stroke(),Z0(Q,String(W.no||J+1),58,58,34,{w:800,a:"center"}),KV[J](Q,W,Z),o6[IE[J][0]](Q,112,$-47,30),Z0(Q,IE[J][1],152,$-31,25,{c:x.soft}),Q.fillStyle="rgba(47,42,39,.3)";for(let K=0;K<6;K++)Q.beginPath(),Q.arc(Z-46+K%2*16,$-46+Math.floor(K/2)*14,4,0,7),Q.fill()};var CE=(J)=>(Q,Z,$)=>{Q.fillStyle=x.sage,Q.fillRect(0,0,Z,$),Z0(Q,"Toskr",48,62,40,{w:800}),hK(Q,J.claude,48,102,46),Z0(Q,"Claude",108,127,34,{w:700}),Q.beginPath(),Q.arc(250,127,9,0,7),Q.fillStyle="#5b8a4a",Q.fill(),Z0(Q,"可发送",270,127,30,{c:x.soft}),P0(Q,Z-420,88,376,74,24,x.sage2),P0(Q,Z-294,94,122,62,20,x.paper),["剪贴","笔记","任务"].forEach((W,K)=>Z0(Q,W,Z-357+K*124,126,31,{a:"center",w:K===1?700:400,c:K===1?x.ink:x.soft})),P0(Q,34,$-118,Z-68,92,28,x.paper),Z0(Q,"已选 4",70,$-71,33,{w:600}),P0(Q,Z-330,$-108,280,72,24,x.orange,x.ink,5),Z0(Q,"发送",Z-236,$-71,34,{w:700,a:"center"}),Z0(Q,"⌘ Enter",Z-128,$-71,27,{w:600,a:"center"})},HV=["先指出这段代码里会越界的地方，再给出最小改动的修复，不要","重写整个函数。","日志发到 [EMAIL_01]，机器 [IP_ADDRESS_01]，先回滚再排查。","func (q *Queue) pick(i int) Card { return q.cards[i] }"],XV=[["pick 没有检查 i。队列里只有 3 张，i 传了 3 就越界。"],["最小改动，在函数开头加一段："],["if i >= len(q.cards) {",1],["    return Card{}",1],["}",1]];function zE(J,Q,Z,$){HV.forEach((W,K)=>Z0(J,W,Q,Z+K*44+(K>1?14:0)+(K>2?14:0),K===3?27:31,K===3?{f:'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace'}:{})),P0(J,Q,Z+186,330,74,12,x.ink),Z0(J,"$ API_KEY=",Q+16,Z+209,18,{f:'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace',c:x.cream}),P0(J,Q+128,Z+199,128,19,4,x.orange),Z0(J,"panic: index out of range [3]",Q+16,Z+238,17,{f:'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace',c:"#ffb36e"})}var TE=(J)=>(Q,Z,$,W)=>{jZ(Q,Z,$,"Claude",J.claude);let K=W.t??-1,H=120,X=Z-240;if(K<0)hK(Q,J.claude,Z/2-44,$*0.3-44,88),Z0(Q,"今天要做什么？",Z/2,$*0.3+92,48,{w:600,a:"center"});let Y=K>1.5,U=K<0||Y?104:104+300*Math.min(1,K*5),E=$-60-U;if(P0(Q,H,E,X,U,34,"#fffdf8",K>=0&&!Y?x.orange:x.ink,K>=0&&!Y?9:6),K<0||Y){if(Z0(Q,"给 Claude 发消息",H+40,E+53,32,{c:x.soft}),K<0&&W.blink)Q.fillStyle=x.ink,Q.fillRect(H+34,E+32,4,42)}else if(K>0.12)zE(Q,H+40,E+50,X-80);P0(Q,Z-H-88,$-60-86,68,68,22,K>=0&&!Y?x.orange:x.sage,x.ink,5),Q.strokeStyle=x.ink,Q.lineWidth=7,Q.lineCap=Q.lineJoin="round",Q.beginPath();let G=Z-H-54,N=$-112;if(Q.moveTo(G,N+16),Q.lineTo(G,N-14),Q.moveTo(G-13,N-2),Q.lineTo(G,N-15),Q.lineTo(G+13,N-2),Q.stroke(),Y){let F=Math.min(1,(K-1.5)*4);Q.globalAlpha=F,P0(Q,H+130,120,X-130,304,30,x.sage),zE(Q,H+168,160,X),Q.globalAlpha=1;let q=Math.floor((K-2.2)*26),R=486;if(hK(Q,J.claude,H,462,52),q>0)P0(Q,H+70,R+92,X-190,q>44?150:0,14,x.cream);for(let[O,D]of XV){if(q<=0)break;if(Z0(Q,O.slice(0,q),H+78+(D?20:0),R,D?29:33,D?{f:'ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace'}:{}),q-=O.length,R+=D?42:54,!D&&O.includes("一段"))R+=10}}};var vJ=(J,Q,Z)=>new C(J,Q,Z),M9=(J,Q=0,Z=1)=>Math.min(Z,Math.max(Q,J)),IJ=(J,Q,Z)=>{let $=M9((Z-J)/(Q-J));return $*$*(3-2*$)},YV=(J)=>1+2.2*(J-1)**3+1.2*(J-1)**2,S9=vJ(26,7.3,6),l9=vJ(52,8.4,-16),wE=8.8,SE=5.6,jE=9.7,UV=2.2,vE=[[vJ(-15,-6,3),0.7],[vJ(-10.1,5,4.4),1],[vJ(-9.4,8.3,0.4),0.94],[vJ(-9.9,11,-3),0.88],[vJ(-9.6,13.2,-6.5),0.8],[vJ(-9.6,15,-9.5),0.7]];class JU{constructor(J,Q){this.app=J;let{sun:Z,scene:$}=J;this.wins=PE.map((W)=>new K8(Z,{w:wE,h:SE,t:0.42,r:0.55,edge:0.15,draw:W})),this.cards=[0,1,2,3].map((W)=>new K8(Z,{w:jE,h:UV,t:0.3,r:0.42,edge:0.13,draw:kE(W),px:140})),this.board=new K8(Z,{w:10.9,h:13.2,t:0.6,r:0.8,edge:0.2,draw:CE(Q),px:100}),this.ai=new K8(Z,{w:16,h:11.2,t:0.5,r:0.7,edge:0.18,draw:TE(Q),px:105});for(let W of[...this.wins,...this.cards,this.board,this.ai])$.add(W.mesh);this.wins.forEach((W)=>W.paint()),this.board.paint(),this.ai.paint({t:-1}),this.k=[0,0,0,0],this.manual=0,this.turn=0,this.order=[0,1,2,3],this.touched=!1,this.spr=[0,1,2,3].map(()=>({p:vJ(0,0,0),v:vJ(0,0,0),r:0,rv:0})),this.flip=[0,0,0],this.found=[!1,!1,!1],this.fly=0,this.sent=!1,this.arrive=-1,this.drag=null,this.lamp=vJ(26,9,7),this.cards.forEach((W,K)=>W.paint({no:K+1})),this.a=vJ(0,0,0),this.b=vJ(0,0,0),this.q=new jJ}get got(){return this.k.filter((J)=>J>0.5).length}collect(){let J=this.goal||0;return this.manual=Math.min(4,J+1),J<4}sort(){this.touched=!0,this.order=[1,...this.order.filter((J)=>J!==1)]}slot(J,Q){let Z=this.board.mesh;return Q.set(0,3.63-J*2.36,0.5).applyQuaternion(Z.quaternion).add(Z.position)}down(J){if(this.app.S<1.6||this.app.S>3.4)return!1;for(let Q of this.order){let Z=this.cards[Q].hit(J);if(Z)return this.drag={i:Q,dx:Z.x,dy:Z.y},this.touched=!0,!0}return!1}move(J){if(!this.drag)return;let Q=this.board,Z=vJ(0,0,1).applyQuaternion(Q.mesh.quaternion),$=Q.pos.clone().addScaledVector(Z,1.5).sub(J.origin).dot(Z)/J.direction.dot(Z),W=J.origin.clone().addScaledVector(J.direction,$);this.drag.at=W.sub(vJ(this.drag.dx,this.drag.dy,0).applyQuaternion(Q.mesh.quaternion));let K=this.drag.at.y-Q.pos.y,H=M9(Math.round((3.63-K)/2.36),0,3),X=this.order.filter((Y)=>Y!==this.drag.i);X.splice(H,0,this.drag.i),this.order=X}up(){this.drag=null}over(J){return this.app.S>1.6&&this.app.S<3.4&&this.cards.some((Q)=>Q.hit(J))}update(J,Q,Z,$,W){let{app:K,a:H,b:X}=this,Y=K.t,U=K.hand,E=J>0.2&&J<1.9;if(J<0.35)this.manual=0;this.goal=J>1.3?4:J<0.6?0:Math.max(this.manual,Math.floor(M9(Q[1]*1.12)*4.6)),this.goal=Math.min(4,this.goal);let G=this.got;for(let A=0;A<4;A++){let j=A<this.goal?1:0,S=A===0||this.k[A-1]>0.62;if(j&&S)this.k[A]=Math.min(1,this.k[A]+Z/0.95);if(!j)this.k[A]=Math.max(0,this.k[A]-Z/0.5)}if(this.got>G)K.onGot(this.got);if(this.got!==G)K.onCount(this.got);this.turn+=(Math.min(this.got,4)-this.turn)*(1-Math.exp(-Z*5.5));let N=IJ(0.3,0.86,J),F=IJ(1.15,1.6,J);this.wins.forEach((A,j)=>{let S=M9(j-this.turn,-1,4),v=Math.floor(S)+1,f=S-Math.floor(S),y=vE[v],m=vE[Math.min(5,v+1)];if(A.mesh.visible=E&&S>-0.98,!A.mesh.visible)return;A.pos.lerpVectors(y[0],m[0],f),A.pos.y+=Math.sin(Y*0.8+j*1.7)*0.07+(1-N)*(16+j*5)-F*0,A.pos.x-=F*(14+j*3),A.rot.set(-0.03,-0.2+Math.sin(Y*0.6+j)*0.012,0),A.mesh.scale.setScalar(y[1]+(m[1]-y[1])*f),A.mesh.updateMatrixWorld()});let q=IJ(1.28,1.86,J),R=IJ(3.25,3.72,J);if(this.board.mesh.visible=J>1.25&&J<3.75,this.board.pos.set(S9.x,S9.y+(1-q)*22+R*26,S9.z),this.board.rot.set(0,0.05,(1-q)*0.25),this.board.mesh.updateMatrixWorld(),J<1.5)this.touched=!1,this.order=[0,1,2,3];if(!this.touched&&(J>2.2||Q[2]>0.5))this.order=[1,0,2,3];if(!this.touched&&J<2.1&&Q[2]<0.42)this.order=[0,1,2,3];let O=IJ(2.55,2.9,J)*(1-IJ(3.3,3.6,J));if(J<2.6)this.found=[!1,!1,!1];let D=this.board.pos.z+0.7;if($.on&&$.moved>Y-2.5&&Math.abs(W.direction.z)>0.001){let A=(D-W.origin.z)/W.direction.z;if(A>0)H.copy(W.direction).multiplyScalar(A).add(W.origin);H.x=M9(H.x,S9.x-9,S9.x+9)}else H.set(S9.x+Math.sin(Y*0.7)*3.4,S9.y+4.2-M9(Q[3]*1.15)*9.5+Math.sin(Y*1.3)*0.4,D);this.lamp.lerp(H,1-Math.exp(-Z*8)),LJ.uLampAt.value.copy(this.lamp),LJ.uLampPos.value.set(S9.x-1+(this.lamp.x-S9.x)*0.3,S9.y+6,S9.z+15);let V=O*3.4;LJ.uLampCol.value.set(V*1,V*0.86,V*0.66);let L=0;if(AE.forEach((A,j)=>{let S=this.cards[A.card].mesh;if(H.set(A.x,A.y,0.2).applyMatrix4(S.matrixWorld),J>2.72&&(H.distanceTo(this.lamp)<1.7||Q[3]>0.3+j*0.16||J>3.2))this.found[j]=!0;if(this.flip[j]=M9(this.flip[j]+(this.found[j]?Z/0.55:-Z/0.3)),this.flip[j]>0.5)L++}),L!==this.hid)K.onHid(this.hid=L);if(J<3.55)this.sent=!1;let B=J>3.75&&(this.sent||Q[4]>0.42||J>4.3);if(this.fly=M9(this.fly+(B?Z/1.2:-Z/0.6)),B&&!this.went)K.onSend();if(this.went=B,this.fly>=1)this.arrive=this.arrive<0?0:this.arrive+Z;else this.arrive=-1;let _=IJ(3.3,3.88,J),k=IJ(4.25,4.8,J);if(this.ai.mesh.visible=J>3.28&&J<4.87,this.ai.mesh.visible){let A=this.arrive>=0?Math.exp(-this.arrive*5)*Math.sin(this.arrive*22):0;this.ai.pos.set(l9.x,l9.y-0.4+(1-_)*24,l9.z-A*1.1),this.ai.rot.set(A*-0.05,-0.36,0);let j=Math.floor(Y*1.9)%2,S=this.arrive<0?"i"+j:this.arrive<7.5?Math.floor(this.arrive*24):"z";if(S!==this.aiKey)this.ai.paint({t:this.arrive,blink:j}),this.aiKey=S;if(this.ai.u.uLit.value=0.05+0.3*IJ(3.5,4,J)*(1-k),K.fusion)K.fusion.adopt(this.ai,k)}let M=IJ(3.32,3.86,J),I=K.pack;this.order.forEach((A,j)=>this.cards[A].slotNo=j),this.cards.forEach((A,j)=>{let S=this.spr[j],v=A.slotNo,f=`${v}|${this.flip.map((h)=>h.toFixed(2))}`;if(J>1.2&&J<4.6&&A.key!==f)A.paint({no:v+1,f0:this.flip[0],f1:this.flip[1],f2:this.flip[2]}),A.key=f;if(J<1.3){let h=this.k[j],e=this.wins[j].mesh;if(A.mesh.visible=h>0.001&&h<0.995&&E,!A.mesh.visible)return;let[c,i,G0,U0]=_E[j];if(H.set((c-wE*100/2+15)/100,(SE*100/2-15-i)/100,0.3).applyMatrix4(e.matrixWorld),h<0.45||!A.from)A.from=H.clone(),A.s0=G0/100/jE*e.scale.x;let o=IJ(0,0.26,h),$0=M9((h-0.26)/0.74),R0=$0*$0*(3-2*$0);X.copy(A.from).add(vJ(-0.3*o,0.7*o,2.2*o));let p0=vJ((X.x+U.x)/2-0.6,Math.max(X.y,U.y)+3.4,5.6),b0=X.clone().lerp(p0,R0).lerp(p0.clone().lerp(U,R0),R0);A.pos.copy(b0),A.rot.set(-0.03+$0*0.5,-0.2-R0*0.35,Math.sin($0*Math.PI)*0.55),A.scale(A.s0*(1+o*0.22)*(1-R0*0.86)*(1-IJ(0.9,1,h))),S.live=!1;return}let y=IJ(1.34+j*0.055,1.76+j*0.055,J),m=this.drag&&this.drag.i===j;if(this.slot(v,H),m&&this.drag.at)H.copy(this.drag.at);if(!S.live)S.p.copy(H),S.v.set(0,0,0),S.live=!0;if(X.copy(H).sub(S.p).multiplyScalar(m?420:150).addScaledVector(S.v,m?-34:-15),S.v.addScaledVector(X,Math.min(Z,0.016666666666666666)),S.p.addScaledVector(S.v,Math.min(Z,0.016666666666666666)),J<2||J>3.25)S.p.copy(H),S.v.set(0,0,0);A.pos.copy(S.p),A.rot.set(M9(-S.v.y*0.012,-0.25,0.25),0.05+M9(S.v.x*0.012,-0.25,0.25),M9(-S.v.x*0.006,-0.1,0.1));let s=1;if(y<1){let h=vJ((U.x+H.x)/2,17+j*1.2,9),e=vJ(0,0,0).copy(U).lerp(h,y).lerp(h.clone().lerp(H,y),y);A.pos.copy(e),A.rot.set(Math.sin(y*Math.PI)*-0.5,0.05+(1-y)*2.6,Math.sin(y*Math.PI)*0.5),s=0.12+0.88*YV(IJ(0,0.8,y))}if(M>0){let h=this.fly,e=Math.sin(M9(M)*Math.PI);if(X.copy(I).add(vJ(v*0.1,-v*0.13+Math.sin(Y*1.4)*0.12,-v*0.36)),s=1-M*0.46,A.pos.lerpVectors(H,X,M),A.pos.y+=e*3,A.rot.set(-0.1*M,0.05+-0.47*M,e*0.3+0.05*M),h>0){let c=M9(h*1.28-v*0.07),i=c<0.22?-IJ(0,0.22,c)*(1-IJ(0.16,0.22,c)):0,G0=M9((c-0.2)/0.8),U0=G0*G0*(2.2-1.2*G0),o=vJ(0,-3.6,0.6).applyMatrix4(this.ai.mesh.matrixWorld),$0=X.clone().lerp(o,0.45).add(vJ(0,5.5,5)),R0=X.clone().lerp($0,U0).lerp($0.clone().lerp(o,U0),U0);A.pos.copy(R0).add(vJ(-1.6*-i,0.4*i,2.4*-i)),A.rot.x+=-G0*0.5,A.rot.z+=Math.sin(G0*Math.PI)*0.35,s=(1-M*0.46)*(1-IJ(0.86,1,c))}}A.scale(s*(J>4.7?0:1)),A.mesh.updateMatrixWorld()})}}var xK='ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace',fE=27,yE=15.4,vZ=-11.45,QU=10.95,o7=-6.9,U6=5.6,G6=0.5,$U=8,bE=12.8,pK=["Claude","ChatGPT","终端","Cursor","DeepSeek","Gemini","笔记","网页"],ZU=["claude","chatgpt",null,"cursor","deepseek","gemini",null,null],GV=[null,null,"term","code",null,null,"note","web"];o6.note=(J,Q,Z,$)=>{P0(J,Q,Z,$,$,$*0.26,x.orange,x.ink,$*0.08),J.fillStyle=x.ink,[0.3,0.47,0.64].forEach((W,K)=>J.fillRect(Q+$*0.26,Z+$*W,$*(K===2?0.28:0.48),$*0.08))};var NV=[null,["运行中",x.sage],["已完成","#b9d3a2"],["需要你处理",x.orange]],hE=(J,Q,Z,$,W,K)=>ZU[Q]&&Z[ZU[Q]].naturalWidth?J.drawImage(Z[ZU[Q]],$,W,K,K):o6[GV[Q]](J,$,W,K),L8=(J,Q,Z,$=x.line,W=40)=>P0(J,W,Q,Z,15,8,$),d9=(J,Q,Z,$)=>Z0(J,Q,40,Z,33,$),EV=[(J)=>{d9(J,"pick 没有检查 i，传 3 就越界。",150),d9(J,"在函数开头加一段：",202),P0(J,40,236,440,156,16,x.cream),["if i >= len(q.cards) {","    return Card{}","}"].forEach((Q,Z)=>Z0(J,Q,62,272+Z*42,29,{f:xK})),d9(J,"改完跑一遍测试就能合并。",440),[500,532,564].forEach((Q,Z)=>L8(J,Q,[430,390,260][Z])),P0(J,40,640,440,130,18,x.sage),Z0(J,"改动 1 个文件",64,682,31,{w:700}),Z0(J,"queue.go  +3",64,728,28,{f:xK}),[820,852,884,960,992].forEach((Q,Z)=>L8(J,Q,[420,440,300,410,350][Z]))},(J,Q)=>{d9(J,"给 pick 补三条单元测试",150,{w:600}),["空队列","正好等于长度","负数序号"].forEach((Z,$)=>{let W=$<Q.n%4;J.beginPath(),J.arc(58,214+$*58,16,0,7),J.fillStyle=W?"#b9d3a2":x.paper,J.fill(),J.lineWidth=4,J.strokeStyle=x.ink,J.stroke(),Z0(J,Z,92,216+$*58,32,{c:W?x.ink:x.soft})}),[420,452,484,516].forEach((Z,$)=>L8(J,Z,[440,400,420,240][$])),P0(J,40,580,440,190,16,x.cream),[612,646,680,714].forEach((Z,$)=>L8(J,Z,[330,260,380,180][$],x.line,64)),[830,862,930,962].forEach((Z,$)=>L8(J,Z,[430,280,400,330][$]))},(J,Q)=>{J.fillStyle=x.ink,J.fillRect(0,80,$U*100,bE*100),["$ go test ./...","ok   queue/pick","ok   queue/push","ok   queue/merge","ok   scan/email","ok   scan/ip","ok   scan/key","ok   send/paste","ok   send/target","ok   store/seal","ok   store/open","ok   ui/panel","ok   ui/card"].slice(0,4+Q.n%10).forEach(($,W)=>Z0(J,$,40,138+W*48,30,{f:xK,c:W?"#c9d8b6":x.cream}))},(J)=>{d9(J,"要改 queue.go",150,{w:600}),P0(J,40,190,450,178,20,x.cream,x.ink,5),Z0(J,"允许修改这个文件？",66,236,33,{w:600}),P0(J,66,280,180,62,18,x.orange,x.ink,5),Z0(J,"允许",156,312,31,{w:700,a:"center"}),Z0(J,"先不",304,312,31,{a:"center",c:x.soft}),["func (q *Queue) pick(","    if i >= len(q.cards) {","        return Card{}","    }","    return q.cards[i]","}"].forEach((Q,Z)=>{if(Z>0&&Z<4)P0(J,34,404+Z*46,470,44,6,"#dbe8cd");Z0(J,Q,44,427+Z*46,28,{f:xK})}),[740,772,804,870,902].forEach((Q,Z)=>L8(J,Q,[430,300,380,420,220][Z]))},(J)=>{d9(J,"把报错整理成一句话",150,{w:600}),d9(J,"导出时队列只剩 3 张，",212),d9(J,"代码却去取第 4 张。",262),[330,362,394,470,502,534,610,642].forEach((Q,Z)=>L8(J,Q,[440,410,260,430,390,420,300,180][Z]))},(J)=>{d9(J,"翻译这段更新说明",150,{w:600}),P0(J,40,190,450,130,16,x.cream),Z0(J,"Fixed a crash when",62,230,30),Z0(J,"exporting the queue.",62,276,30),d9(J,"修好了导出队列时的崩溃。",372),[440,472,504,580,612].forEach((Q,Z)=>L8(J,Q,[430,380,300,410,240][Z]))},(J)=>{d9(J,"发布前检查",150,{w:700}),["跑全量测试","更新说明写好","两种芯片都装一遍","回滚步骤"].forEach((Q,Z)=>{P0(J,40,194+Z*60,34,34,9,Z<2?x.orange:x.paper,x.ink,4),Z0(J,Q,92,212+Z*60,32)}),[470,502,534].forEach((Q,Z)=>L8(J,Q,[420,350,280][Z]))},(J)=>{d9(J,"Go 切片越界的几种写法",150,{w:700}),P0(J,40,190,450,170,16,x.sage),J.beginPath(),J.arc(404,246,24,0,7),J.fillStyle=x.orange,J.fill(),J.beginPath(),J.moveTo(40,344),J.bezierCurveTo(150,236,230,306,300,290),J.bezierCurveTo(380,270,430,300,490,330),J.lineTo(490,346),J.lineTo(480,360),J.lineTo(50,360),J.fillStyle="#9fb48c",J.fill(),[396,428,460,530,562,594,660].forEach((Q,Z)=>L8(J,Q,[440,430,300,420,440,260,380][Z]))}],FV=(J,Q)=>(Z,$,W,K)=>{Z.fillStyle=x.paper,Z.fillRect(0,0,$,W),Z.fillStyle=x.sage,Z.fillRect(0,0,$,78),Z.fillStyle=x.ink,Z.fillRect(0,78,$,5),hE(Z,J,Q,26,17,44);let H=84+Z0(Z,pK[J],84,40,33,{w:700}),X=NV[K.st];if(X){Z.font="600 26px sans-serif";let Y=X[0].length*27+30;P0(Z,H+20,17,Y,45,15,X[1]===x.sage?x.paper:X[1],x.ink,4),Z0(Z,X[0],H+20+Y/2,40,26,{w:600,a:"center"})}EV[J](Z,K)},qV=(J)=>(Q,Z,$,W)=>{Q.fillStyle=x.sage2,Q.fillRect(0,0,Z,$),P0(Q,158,34,Z-158-206,$-68,44,"#e6ecdb",x.ink,6);let K=(158+Z-206)/2;Z0(Q,["窗口总览","横排","焦点模式"][W.mode],K,92,46,{w:700,a:"center"}),pK.forEach((H,X)=>{let Y=58+X*112;if(W.on===X)P0(Q,28,Y-14,104,104,30,x.paper);hE(Q,X,J,44,Y+2,72);let U=W.st[X],E=116,G=Y+6;if(!U)return;if(Q.beginPath(),Q.arc(E,G,20,0,7),Q.fillStyle=U===3?x.orange:U===2?"#b9d3a2":x.paper,Q.fill(),Q.lineWidth=5,Q.strokeStyle=x.ink,Q.stroke(),U===3)Z0(Q,"!",E,G+1,30,{w:800,a:"center"});if(U===2)Q.lineCap=Q.lineJoin="round",Q.beginPath(),Q.moveTo(E-8,G),Q.lineTo(E-2,G+7),Q.lineTo(E+9,G-7),Q.stroke();if(U===1){let N=W.n*0.9;Q.beginPath(),Q.arc(E,G,9,N,N+4.2),Q.stroke()}}),["剪贴","笔记","任务","收件","融合"].forEach((H,X)=>{let Y=90+X*150;P0(Q,Z-136,Y-34,64,56,16,X===4?x.orange:x.paper,x.ink,5),DV(Q,X,Z-104,Y-6),Z0(Q,H,Z-104,Y+50,29,{a:"center",w:600})})};function DV(J,Q,Z,$){if(J.save(),J.translate(Z,$),J.fillStyle=J.strokeStyle=x.ink,J.lineWidth=5,J.lineCap=J.lineJoin="round",J.beginPath(),Q===0)J.roundRect(-13,-13,26,29,4),J.fillRect(-8,-19,16,9);if(Q===1)J.moveTo(-17,-12),J.lineTo(17,-12),J.moveTo(-17,1),J.lineTo(17,1),J.moveTo(-17,14),J.lineTo(4,14);if(Q===2)J.moveTo(-15,1),J.lineTo(-4,11),J.lineTo(16,-12);if(Q===3)J.moveTo(-18,2),J.lineTo(-18,15),J.lineTo(18,15),J.lineTo(18,2),J.moveTo(0,-17),J.lineTo(0,4),J.moveTo(-8,-4),J.lineTo(0,4),J.lineTo(8,-4);if(Q===4)J.arc(-8,0,12,0,7),J.moveTo(20,0),J.arc(8,0,12,0,7);J.stroke(),J.restore()}class WU{constructor(J,Q){this.app=J;let{sun:Z,scene:$}=J;this.group=new gJ,this.group.position.copy(l9),this.group.rotation.y=-0.35,$.add(this.group),this.frame=new K8(Z,{w:fE,h:yE,t:0.7,r:1.1,edge:0.24,px:70,draw:qV(Q)}),this.wins=pK.map((W,K)=>new K8(Z,{w:5,h:5,t:0.26,r:0.36,edge:0.11,texW:$U,texH:bE,px:100,draw:FV(K,Q)})),this.group.add(this.frame.mesh,...this.wins.map((W)=>W.mesh)),this.st=[2,1,1,3,0,2,0,0],this.main=0,this.mode=0,this.manual=!1,this.n=0,this.cur=this.wins.map(()=>({x:0,y:0,z:1,w:5,h:5,k:0,zoom:1,up:0})),this.home=new C}goal(J){let Q=this.mode,Z=[this.main,...pK.keys()].filter((U,E,G)=>G.indexOf(U)===E),$=Z.indexOf(J),W=(QU-vZ-G6*3)/4;if(Q===0){let U=(U6-o7-G6)/2,E=J%4,G=J>>2;return{x:vZ+W/2+E*(W+G6),y:U6-U/2-G*(U+G6),w:W,h:U,k:1,zoom:1.12}}let K={x:-fE/2+0.8,y:yE/2-1.2-J*1.12,w:W,h:5,k:0,zoom:1};if(Q===1)return $<4?{x:vZ+W/2+$*(W+G6),y:(o7+U6)/2,w:W,h:U6-o7,k:1,zoom:1}:K;let H=5.7,X=QU-vZ-H-G6,Y=(U6-o7-G6*3)/4;if($===0)return{x:vZ+X/2,y:(o7+U6)/2,w:X,h:U6-o7,k:1,zoom:X/$U};return $<5?{x:QU-H/2,y:U6-Y/2-($-1)*(Y+G6),w:H,h:Y,k:1,zoom:H/6.6}:K}set(J,Q){if(Q)this.manual=!0;if(J===this.mode)return;this.mode=J,this.app.onMode(J),this.dirty=!0}pick(J){if(this.app.S<4.7||this.app.S>5.4)return-1;let Q=-1,Z=-9;return this.wins.forEach(($,W)=>{if(this.cur[W].k>0.5&&$.hit(J)&&this.cur[W].z>Z)Q=W,Z=this.cur[W].z}),Q}click(J){let Q=this.pick(J);if(Q<0)return!1;if(this.main=Q,this.st[Q]===3)this.st[Q]=1;return this.manual=!0,this.mode===2?this.dirty=!0:this.set(2,!0),!0}adopt(J,Q){if(Q<=0)return;let Z=this.goal(0);this.group.updateMatrixWorld(),this.home.set(Z.x,Z.y,0.9).applyMatrix4(this.at||this.group.matrixWorld),J.pos.lerp(this.home,Q),J.mesh.scale.setScalar(1+(Z.w/J.w-1)*Q)}update(J,Q,Z,$,W){let K=J>4.25&&J<5.99,H=IJ(4.32,4.88,J),X=IJ(5.2,5.75,J),Y=this.app.t;if(this.group.visible=K,!K){this.manual=!1,this.main=0;return}if(!this.manual)this.set(J<4.9?0:Q<0.36?0:Q<0.7?1:2);this.at=this.at||new u0().makeRotationY(-0.35).setPosition(l9),this.group.position.set(l9.x,l9.y+(1-H)*26+X*30,l9.z);let U=Math.floor(Y*1.6);if(U!==this.n){if(this.n=U,U%9===0)this.st[1]=this.st[1]===1?2:1;if(U%13===0)this.st[2]=this.st[2]===1?2:1;this.dirty=!0,this.wins[1].paint({st:this.st[1],n:this.st[1]===1?U:3}),this.wins[2].paint({st:this.st[2],n:this.st[2]===1?U:9})}if(this.dirty)this.dirty=!1,this.frame.paint({mode:this.mode,st:this.st,n:U,on:this.mode?this.main:-1}),this.wins.forEach((G,N)=>(!G.state||G.state.st!==this.st[N])&&G.paint({st:this.st[N],n:U}));let E=W?this.pick($):-1;this.hot=E,this.wins.forEach((G,N)=>{let F=this.cur[N],q=this.goal(N),R=1-Math.exp(-Z*(6.5-N*0.25));for(let V of["x","y","w","h","zoom"])F[V]+=(q[V]-F[V])*R;let O=N===0?IJ(4.76,4.86,J):IJ(4.5+N*0.045,4.78+N*0.03,J);F.k+=(q.k-F.k)*R,F.up+=((E===N?0.55:0)-F.up)*(1-Math.exp(-Z*12)),F.z=0.52+F.up+(F.k<0.9?-0.2:0)+Math.sin(Y*1.1+N)*0.03,G.resize(F.w,F.h),G.u.uZoom.value=F.zoom;let D=N===0?0:1-O;G.pos.set(F.x+D*(N%4-1.5)*9,F.y+D*7,F.z+D*12),G.rot.set(D*1.2,D*(N%2?1.4:-1.4),0),G.scale(F.k*(N===0?O:0.3+0.7*O)*(O>0?1:0)),G.mesh.updateMatrixWorld()})}}var N6='ui-monospace,"SF Mono",Menlo,Consolas,"PingFang SC",monospace',E6=(J,Q,Z,$=x.paper)=>(J.fillStyle=$,J.fillRect(0,0,Q,Z)),a7=(J,Q,Z,$,W=x.line)=>P0(J,Q,Z,$,15,8,W),xE=(J,Q,Z,$,W=x.sage,K=28)=>{J.font=`600 ${K}px sans-serif`;let H=[...Q].reduce((X,Y)=>X+K*(Y.charCodeAt(0)>255?1.02:0.58),0)+34;return P0(J,Z,$-K*0.82,H,K*1.64,K*0.6,W,x.ink,4),Z0(J,Q,Z+H/2,$+1,K,{w:600,a:"center"}),H},u9=(J,Q,Z,$,W)=>{if(J.lineWidth=Q,J.strokeStyle=Z,J.lineCap=J.lineJoin="round",J.beginPath(),$.forEach(([K,H],X)=>X?J.lineTo(K,H):J.moveTo(K,H)),W)J.closePath();J.stroke()},pE=(J,Q,Z,$)=>{if(P0(J,Q,Z-20,40,40,11,$?x.orange:"#fff",x.ink,5),$)u9(J,6,x.ink,[[Q+10,Z+1],[Q+17,Z+9],[Q+30,Z-9]])},gE=(J,Q,Z)=>{J.lineWidth=6,J.strokeStyle=x.ink,J.beginPath(),J.arc(Q,Z,13,0,7),J.stroke(),u9(J,6,x.ink,[[Q+10,Z+10],[Q+20,Z+20]])},OV=(J,Q,Z,$,W=x.orange)=>{J.lineWidth=$*0.13,J.strokeStyle=x.ink,J.lineCap="round",J.beginPath(),J.arc(Q,Z-$*0.12,$*0.27,Math.PI,0),J.lineTo(Q+$*0.27,Z+$*0.1),J.moveTo(Q-$*0.27,Z-$*0.12),J.lineTo(Q-$*0.27,Z+$*0.1),J.stroke(),P0(J,Q-$*0.44,Z,$*0.88,$*0.62,$*0.17,W,x.ink,$*0.1),J.fillStyle=x.ink,J.beginPath(),J.arc(Q,Z+$*0.29,$*0.09,0,7),J.fill()},mE=[(J,Q,Z)=>{E6(J,Q,Z),P0(J,34,30,Q-68,80,24,"#fff",x.ink,5),gE(J,74,66),Z0(J,"range",112,71,36,{w:600}),J.fillStyle=x.orange,J.fillRect(212,50,5,42),Z0(J,"1 条",Q-66,71,30,{a:"right",c:x.soft}),P0(J,34,134,Q-68,178,22,x.cream),P0(J,54,154,470,138,14,x.ink),Z0(J,"$ go run .",76,188,28,{f:N6,c:x.cream}),P0(J,292,214,98,40,7,x.orange),Z0(J,"panic: index",76,234,28,{f:N6,c:"#ffb36e"}),Z0(J,"range",300,235,28,{f:N6,w:700}),Z0(J,"[3]",402,234,28,{f:N6,c:"#ffb36e"}),Z0(J,"截图里的字",552,198,32,{w:700}),Z0(J,"昨天 18:20",552,246,28,{c:x.soft}),P0(J,34,330,Q-68,174,22,x.cream),Z0(J,"sk-9f3a7c21e8",66,384,36,{f:N6}),Z0(J,"含密钥，到时间自动删掉",66,446,30,{c:x.soft}),xE(J,"10 分钟后删除",Q-306,384,x.orange)},(J,Q,Z)=>{E6(J,Q,Z,"#8f9c84"),J.fillStyle="#7e8c74",J.beginPath(),J.moveTo(0,330),J.bezierCurveTo(220,210,420,380,Q,240),J.lineTo(Q,Z),J.lineTo(0,Z),J.fill(),P0(J,96,44,Q-192,340,6,x.paper),P0(J,96,44,Q-192,340,6,null,x.orange,7),Z0(J,"导出失败",140,104,42,{w:700}),Z0(J,"联系",140,176,32);for(let $=0;$<9;$++)for(let W=0;W<2;W++)P0(J,214+$*24,156+W*22,24,22,0,["#fd8c2c","#f7a65e","#e67a1f"][($*2+W*5)%3]);a7(J,140,232,420),a7(J,140,266,340),P0(J,140,306,190,52,16,x.sage,x.ink,4),Z0(J,"重试",235,333,29,{a:"center",w:600}),u9(J,9,x.ear,[[560,330],[470,336],[360,333]]),u9(J,9,x.ear,[[388,312],[358,333],[390,352]]),Z0(J,"点了没反应",574,326,30,{w:700,c:x.ear});for(let[$,W]of[[96,44],[Q-96,44],[96,384],[Q-96,384]])J.beginPath(),J.arc($,W,14,0,7),J.fillStyle="#fff",J.fill(),J.lineWidth=6,J.strokeStyle=x.orange,J.stroke();P0(J,96,412,Q-192,88,26,x.paper,x.ink,5),["长图","标注","钉住","识字","打码"].forEach(($,W)=>{let K=164+W*130;if(W===4)P0(J,K-54,424,108,64,18,x.orange);Z0(J,$,K,457,32,{a:"center",w:600})})},(J,Q,Z)=>{E6(J,Q,Z),Z0(J,"今天",44,66,46,{w:800}),Z0(J,"3 件，做完 1 件",154,70,30,{c:x.soft}),[["跑全量测试",1],["写更新说明",0,"16:00"],["回复设计评审",0,"5 分钟后提醒"]].forEach(([$,W,K],H)=>{let X=154+H*94;if(P0(J,34,X-40,Q-68,80,20,x.cream),pE(J,60,X,W),Z0(J,$,122,X+1,36,{w:600,c:W?x.soft:x.ink}),W)u9(J,4,x.soft,[[122,X+2],[302,X+2]]);if(K)xE(J,K,Q-(H===2?292:170),X,H===2?x.orange:x.sage)}),P0(J,34,414,Q-68,90,24,x.sage),u9(J,7,x.ink,[[76,446],[122,446]]),u9(J,7,x.ink,[[110,434],[124,446],[110,458]]),u9(J,7,x.ink,[[122,474],[76,474]]),u9(J,7,x.ink,[[88,462],[74,474],[88,486]]),Z0(J,"和「提醒事项」双向同步",156,460,34,{w:600})},(J,Q,Z,$)=>{if(E6(J,Q,Z,x.sage),Z0(J,"用模板发送",40,60,40,{w:800}),$.cursor.naturalWidth)J.drawImage($.cursor,Q-296,36,46,46);Z0(J,"Cursor 常用",Q-238,60,30,{w:600}),["代码审查","翻译成英文","总结成三点"].forEach((W,K)=>{let H=142+K*88;P0(J,34,H-36,292,74,20,K?"rgba(255,246,234,.55)":x.orange,K?null:x.ink,5),Z0(J,W,62,H+1,34,{w:K?500:700})}),P0(J,352,106,Q-386,398,24,x.paper,x.ink,5),Z0(J,"先指出会越界的地方，",384,154,34),Z0(J,"再给出最小改动的修复。",384,202,34),[[246,"code","func (q *Queue) pick("],[332,"term","panic: index out of"]].forEach(([W,K,H])=>{P0(J,384,W,Q-450,72,16,x.cream,x.ink,4),o6[K](J,402,W+18,36),Z0(J,H,452,W+37,26,{f:N6})}),a7(J,384,432,300),a7(J,384,462,210),P0(J,34,420,292,84,22,x.paper,x.ink,5),Z0(J,"发送",180,463,35,{w:700,a:"center"})},(J,Q,Z)=>{E6(J,Q,Z,x.sage2),P0(J,34,32,Q-68,94,28,"#fff",x.ink,6),gE(J,80,76),Z0(J,"合并",124,81,42,{w:600}),J.fillStyle=x.orange,J.fillRect(218,56,6,50),Z0(J,"⌘ K",Q-68,81,34,{a:"right",w:600,c:x.soft}),P0(J,34,148,Q-68,356,28,x.paper,x.ink,5),[["动作","合并选中的卡片","⌘ M"],["卡片","合并前先跑一遍回归",""],["任务","合并账单页的改动","周五"]].forEach(([$,W,K],H)=>{let X=210+H*114;if(!H)P0(J,50,X-46,Q-100,92,20,x.orange);Z0(J,$,80,X+1,29,{c:H?x.soft:x.ink,w:600}),Z0(J,W,168,X+1,37,{w:H?500:700}),Z0(J,K,Q-80,X+1,31,{a:"right",w:600,c:H?x.soft:x.ink})})},(J,Q,Z)=>{E6(J,Q,Z,x.sage),Z0(J,"粘贴为…",42,62,42,{w:800}),Z0(J,"⌥ Enter",Q-44,62,32,{a:"right",w:600,c:x.soft}),P0(J,34,108,300,396,24,x.paper,x.ink,5),["代码块","引用 + 出处","纯文本","合成一行"].forEach(($,W)=>{let K=160+W*94;if(!W)P0(J,48,K-40,272,80,18,x.orange);Z0(J,$,74,K+1,35,{w:W?500:700})}),P0(J,358,108,Q-392,396,24,x.ink),["```go","if i >= len(q.cards) {","    return Card{}","}","return q.cards[i]","```"].forEach(($,W)=>Z0(J,$,386,160+W*58,29,{f:N6,c:W%5?x.cream:"#ffb36e"}))},(J,Q,Z)=>{E6(J,Q,Z,x.sage2),P0(J,34,34,530,330,22,x.paper,x.ink,5),J.fillStyle=x.sage,J.fillRect(37,37,524,52),Z0(J,"发布流水线",66,64,29,{w:600}),["拉取代码","跑测试"].forEach((W,K)=>{pE(J,66,132+K*56,1),Z0(J,W,124,133+K*56,32)}),a7(J,330,124,180),a7(J,330,180,130);let $=(W,K,H,X)=>u9(J,10,x.orange,[[W,K+26*X],[W,K],[W+26*H,K]]);P0(J,58,232,482,108,12,"rgba(253,140,44,.2)"),$(54,228,1,1),$(544,228,-1,1),$(54,344,1,-1),$(544,344,-1,-1),Z0(J,"已部署到线上",88,270,38,{w:700}),P0(J,88,302,420,20,10,x.orange,x.ink,4),P0(J,34,392,530,112,24,x.paper,x.ink,5),Z0(J,"出现「已部署」时",66,428,32),Z0(J,"提醒我，并推送到手机",66,472,32,{w:700}),P0(J,610,60,200,420,38,x.ink),P0(J,624,74,172,392,27,x.cream),P0(J,672,86,76,18,9,x.ink),Z0(J,"14:32",710,158,44,{w:700,a:"center"}),P0(J,634,210,152,122,20,"#fff",x.ink,4),Z0(J,"Toskr",650,240,24,{w:700,c:x.ear}),Z0(J,"已部署",650,274,30,{w:700}),Z0(J,"到线上",650,308,30,{w:700})},(J,Q,Z)=>{E6(J,Q,Z),P0(J,34,40,318,266,24,x.cream,x.ink,5),Z0(J,"你看到的",62,84,28,{c:x.soft}),["日志发到 ops@…","先回滚再排查","周五前合进主干"].forEach(($,W)=>Z0(J,$,62,142+W*54,33)),u9(J,11,x.ink,[[380,173],[446,173]]),u9(J,11,x.ink,[[424,150],[448,173],[424,196]]),P0(J,478,40,Q-512,266,24,x.ink),Z0(J,"硬盘上的",506,84,28,{c:"rgba(253,235,217,.7)"}),["9f 3a 7c 21 e8 04","b1 5d 0e 92 6a c7","48 fb 13 d0 85 2e"].forEach(($,W)=>Z0(J,$,506,142+W*54,29,{f:N6,c:"#ffb36e"})),P0(J,34,334,Q-68,170,28,x.sage),OV(J,118,402,92),Z0(J,"AES-256-GCM 加密",200,392,38,{w:700}),Z0(J,"密钥只放在这台 Mac 的登录钥匙串里",200,448,32)}];var fJ=[40,14],r7=4,HU=[[-1,-1],[0,-1],[1,-1],[1,0],[1,1],[0,1],[-1,1],[-1,0]],MV=[1,2,1,0,1,2,1,0],lE=["clip","crop","task","tmpl","⌘","paste","eye","lock"],dE=()=>HU.map(([J,Q],Z)=>({id:"f"+Z,x:fJ[0]+J*r7,z:fJ[1]+Q*r7,w:3.86,d:3.86,color:MV[Z],big:1.1,fixed:!0})),KU=new C,RV=new jJ,VV=new q9,LV=new jJ().setFromEuler(new q9(-Math.PI/2,0,0));class XU{constructor(J,Q,Z){this.app=J;let $=this.icon=new gJ;this.copy=Q.group.clone(!0),this.copy.position.y=-4.6;let W=new gJ;W.rotation.x=-Math.PI/2,W.add(this.copy),$.add(W),$.position.set(fJ[0],0,fJ[1]),J.scene.add($),this.src=[],this.dst=[],Q.group.traverse((K)=>this.src.push(K)),this.copy.traverse((K)=>this.dst.push(K)),this.dst.forEach((K,H)=>{let X=J.sun.casters.find(([Y])=>Y===this.src[H]);if(X)J.sun.add(K,X[1])}),this.y=0,this.v=0,this.show=[0,1].map(()=>({s:new K8(J.sun,{w:8.8,h:5.7,t:0.36,r:0.6,edge:0.16,px:130,draw:(K,H,X,Y)=>mE[Y.i](K,H,X,Z)}),i:-1,k:0,v:0,to:0})),this.show.forEach((K)=>J.scene.add(K.s.mesh)),this.sel=-1,this.q=new jJ,this.at=new C}aim(J,Q){this.q.copy(J.quaternion),this.at.set(fJ[0]-6*Math.sin(Q),4.7,fJ[1]-6*Math.cos(Q))}pick(J){if(J===this.sel)return;this.sel=J;let Q=this.show.find(($)=>$.to),Z=this.show.find(($)=>$!==Q);if(Q)Q.to=0;if(J<0)return;Z.i=J,Z.to=1,Z.k=Z.v=0,Z.s.paint({i:J})}over(J){if(this.app.S<5.6||this.app.S>6.5)return-1;let Q=Math.round((J.x-fJ[0])/r7),Z=Math.round((J.z-fJ[1])/r7);return HU.findIndex(([$,W])=>$===Q&&W===Z)}overIcon(J){return this.app.S>6.6&&Math.abs(J.x-fJ[0])<2.9&&Math.abs(J.z-fJ[1])<2.9}boop(){this.v-=9}update(J,Q){let Z=J>4.3,$=IJ(6.25,6.95,J);if(this.icon.visible=Z,J<5.7||J>6.35)this.pick(-1);for(let K of this.show){let H=Math.min(Q,0.025);if(K.v+=((K.to-K.k)*(K.to?120:190)-K.v*(K.to?15:24))*H,K.k=Math.max(0,K.k+K.v*H),K.s.scale(Z?0.1+0.9*K.k-(K.to||K.k>0.05?0:0.1):0),!K.s.mesh.visible)continue;let[X,Y]=HU[K.i],U=Math.min(1,K.k),E=this.app.t;KU.set(fJ[0]+X*r7,0.7,fJ[1]+Y*r7).lerp(this.at,K.k),KU.y+=Math.sin(U*Math.PI)*1.6+Math.sin(E*1.2)*0.09,K.s.pos.copy(KU),K.s.mesh.quaternion.copy(LV).slerp(this.q,IJ(0,1,U)).multiply(RV.setFromEuler(VV.set(this.app.dir.p.y*0.1,this.app.dir.p.x*-0.14,0))),K.s.mesh.updateMatrixWorld()}if(!Z)return;this.src.forEach((K,H)=>{let X=this.dst[H];X.position.copy(K.position),X.quaternion.copy(K.quaternion),X.scale.copy(K.scale)}),this.copy.position.set(0,-4.6,0),Q=Math.min(Q,0.025),this.v+=(-this.y*160-this.v*9)*Q,this.y+=this.v*Q;let W=0.415+$*0.16+this.y*0.02;this.icon.scale.setScalar(W),this.icon.position.y=0.32+$*1.5+this.y*0.5+Math.sin(this.app.t*1.3)*0.12*$}}var p8=new URLSearchParams(location.search),j9=(J)=>document.querySelector(J),F6=(J)=>[...document.querySelectorAll(J)],t7=document.documentElement;if(p8.has("debug")){window.__log=[],addEventListener("error",(Q)=>window.__log.push(String(Q.message))),addEventListener("unhandledrejection",(Q)=>window.__log.push(String(Q.reason&&Q.reason.stack||Q.reason)));let J=console.error;console.error=(...Q)=>(window.__log.push(Q.map(String).join(" ").slice(0,1500)),J(...Q))}var YU=matchMedia("(prefers-reduced-motion: reduce)"),cE=matchMedia("(max-height:320px),(max-width:560px) and (max-height:520px)"),D0={calm:YU.matches,S:0,goal:0,W:innerWidth,H:innerHeight,t:0};async function BV(){let J=j9("#gl"),Q=matchMedia("(hover: none)").matches,Z=j9(".foot"),$=new SK({canvas:J,antialias:!1,alpha:!1,powerPreference:"high-performance",stencil:!1});$.outputColorSpace=C7,$.toneMapping=k9,$.info.autoReset=!1;let W=new Z6,K=new pJ(30,1,0.5,420);W.add(K);let H=new gY(2048),X=new cY(4),Y=new URL(import.meta.url).search,[U,E]=await Promise.all([fetch("assets/mark.bin"+Y).then((b)=>b.arrayBuffer()),new qZ().loadAsync("assets/mark.webp"+Y),document.fonts.load("900 40px Rounded","攒 A")]),G={};await Promise.all(["claude","chatgpt","deepseek","cursor","gemini"].map((b)=>new Promise((Y0)=>{let T=G[b]=new Image;T.onload=T.onerror=Y0,T.src=`assets/i/${b}.webp${Y}`})));let N=new dY(U,E,H);W.add(N.group);let F=new lY({font:"Rounded",holes:[[-4.75,-1.5,4.75,1.5],[-8,10,-3,13],[37.9,-9.6,47.1,-6.6],[fJ[0]-6,fJ[1]-6,fJ[0]+6,fJ[1]+6]],special:[{id:"shift",x:-5.5,z:11.5,w:5,d:3,color:2,big:0.8},{id:"cmd",x:39.9,z:-8.1,w:4,d:3,color:1,big:0.8},{id:"ret",x:44.5,z:-8.1,w:5,d:3,color:2,big:0.8},...dE()],area:[-64,-84,120,44]});W.add(F.group);for(let b of F.chunks)H.add(b.mesh,F.depth);let q=new nY(+(p8.get("fw")||80),+(p8.get("fh")||56),H);W.add(q.mesh),K.add(q.near);let R=new FJ(new W6(300,32,16),O9({side:eJ,depthWrite:!1,vertexShader:"out vec3 vD; void main(){ vD = position; gl_Position = projectionMatrix * viewMatrix * vec4(position + cameraPosition, 1.); }",fragmentShader:"in vec3 vD; out vec4 o; void main(){ vec3 d = normalize(vD); vec3 c = skyCol(d, 0.); float s = dot(d, uSun); c = mix(c, uGlow * 1.6 + .5, uDisc * smoothstep(.9952, .9956, s)); o = vec4(c, 1.); }"}));R.renderOrder=-1,R.frustumCulled=!1,W.add(R),Object.assign(D0,{scene:W,sun:H,keys:F,dir:new rY(K)});let O=D0.story=new JU(D0,G);D0.fusion=new WU(D0,G);let D=D0.pad=new XU(D0,N,G),V=D0.dir,L=new pJ,B=new oY("Rounded",H),_=F6(".ch"),k=_.map((b,Y0)=>B.title(b.querySelector("[data-t]"),{dist:[15,15,13,13,16,22,18,20][Y0]}));k.forEach((b)=>W.add(b.group));let M=Object.fromEntries(F.special.map((b)=>[b.id,b])),I=[B.stamp("⇧",M.shift,2.7,F.rip),B.stamp("⌘",M.cmd,2.5,F.rip),B.stamp("⏎",M.ret,2.6,F.rip),...lE.map((b,Y0)=>B.stamp(b,M["f"+Y0],2.5,F.rip))];I.forEach((b)=>W.add(b)),N.meshes.held.geometry.computeBoundingBox();let A=N.meshes.held.geometry.boundingBox.getCenter(new C);D0.hand=new C(-3.7,4.9,1.9);let j=(b,Y0=0.13)=>{b.hold=0.42,b.chunk.list.held=!0,setTimeout(()=>b.hold=0,Y0*1000),setTimeout(()=>b.chunk.list.held=!1,Y0*1000+900)},S=(b,Y0=0.55)=>F.ripple(b.x,b.z,Y0,D0.t),v=(b)=>j9(b).scrollIntoView({behavior:D0.calm?"auto":"smooth"});Object.assign(D0,{onGot(b){c0(x8.got[b-1],b===4?4:1.3),N.boop(),N.wave=1},onCount(b){j9("#got").textContent=b===4?"4 条都收齐了，往下滚":`已收 ${b} 条，共 4 条`},onHid(b){j9("#hid").textContent=b===0?"移动鼠标，照一照卡片":b<3?`换掉了 ${b} 处`:"3 处都换掉了，原卡片没动"},onMode(b){F6("[data-mode]").forEach((Y0)=>Y0.setAttribute("aria-pressed",String(+Y0.dataset.mode===b)))},onSend(){j(M.cmd,0.22),j(M.ret,0.16),S(M.ret,0.8)}});let f=D0.calm,y=3,m=0,s=0,h=(b)=>y=Math.max(y,b),e=j9("#still"),c=(b)=>{f=b,e.textContent=b?"播放动画":"暂停动画",y=0.3};e.addEventListener("click",()=>c(!f)),c(f),YU.addEventListener("change",()=>{D0.calm=YU.matches,c(D0.calm)});let i={collect(){if(h(3),j(M.shift),S(M.shift,0.6),D0.S<0.5)N.boop(),c0(x8.got[0],1.6),setTimeout(()=>v("#collect"),620);else if(!O.collect())N.boop()},sort:()=>(h(2),O.sort()),send(){h(9),O.sent=!0}};F6("[data-mode]").forEach((b)=>b.addEventListener("click",()=>(h(2.5),D0.fusion.set(+b.dataset.mode,!0))));let G0=F6("[data-f]"),U0=-1,o=-9,$0=(b,Y0)=>{if(b===U0&&!Y0)return;if(U0=b,G0.forEach((T,u)=>T.classList.toggle("on",u===b)),h(1.6),D.pick(b),b>=0)j(M["f"+b],0.16),S(M["f"+b],0.4)};G0.forEach((b,Y0)=>{b.addEventListener("pointerenter",(T)=>{if(T.pointerType==="mouse")o=D0.t,$0(Y0)}),b.addEventListener("focus",()=>{if(b.matches(":focus-visible"))o=D0.t+9,$0(Y0)}),b.addEventListener("click",()=>{o=D0.t+6,$0(Y0,!0)})}),F6("[data-do]").forEach((b)=>b.addEventListener("click",()=>i[b.dataset.do]()));let R0=j9("#say"),p0=R0.firstElementChild,b0=0,A0="",XJ='<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3 3.5 12H8v8h8v-8h4.5z"/></svg>',t0=(b)=>b!==A0&&(p0.innerHTML=(A0=b).replace("⇧",XJ)),c0=(b,Y0=1.6)=>(t0(b),b0=D0.t+Y0);N.meshes.bubble.geometry.computeBoundingBox();let UJ=N.meshes.bubble.geometry.boundingBox.getCenter(new C);UJ.y+=0.22;let K0=(b,Y0,T,u)=>{return new C(Y0*2-1,1-T*2,0.5).unproject(b).sub(b.position).normalize().multiplyScalar(u).add(b.position)},N0=1,M0=[],T0=1,v0=1e9;function d0(){let b=D0.W=innerWidth,Y0=D0.H=innerHeight;N0=p8.has("dpr")?+p8.get("dpr"):Math.min(Math.min(devicePixelRatio,2)*T0,Math.sqrt(6200000/(b*Y0))),h(0.5),$.setPixelRatio(N0),$.setSize(b,Y0,!1),X.resize(Math.round(b*N0),Math.round(Y0*N0)),V.resize(b,Y0,_.map((T)=>{let u=T.querySelector("[data-t]"),a=T.querySelector(".card"),H0=(L0)=>T.classList.contains(L0);return{mid:H0("mid"),right:H0("right"),top:(u.offsetTop+u.offsetHeight)/Y0,bottom:a.offsetTop/Y0,left:Math.min(u.offsetLeft,a.offsetLeft)/b,end:Math.max(u.offsetLeft+u.offsetWidth,a.offsetLeft+a.offsetWidth)/b}})),M0=_.map((T)=>[T.offsetTop,T.offsetHeight]),v0=Z.offsetTop,k.forEach((T,u)=>{if(V.still(u,L),B.layout(T,L,b,Y0),u===6)D.aim(L,13*Math.PI/180);if(u===4)D0.pack=K0(L,V.tall?0.5:0.545,V.tall?0.61:0.72,V.tall?19:23);T.rect=T.el.getBoundingClientRect();let a=T.el.closest(".pin").getBoundingClientRect(),H0=T.el.parentElement.querySelector(".card").getBoundingClientRect();T.box=[T.rect.left,T.rect.top-a.top,T.rect.right,T.rect.bottom-a.top],T.card=[H0.left,H0.top-a.top,H0.right,H0.bottom-a.top]})}d0(),addEventListener("resize",d0);let y0=new C,o0=new RZ,$J=new A9(new C(0,1,0),-0.6),OJ=new J0,p=new C,hJ=new C,w0={x:0,y:0,px:-1e4,py:-1e4,on:!1};addEventListener("pointermove",(b)=>{if(D0.S>1.5&&D0.S<3.5)h(0.7);w0.px=b.clientX,w0.py=b.clientY,w0.x=b.clientX/D0.W*2-1,w0.y=1-b.clientY/D0.H*2,w0.on=b.pointerType==="mouse"||w0.down,w0.moved=D0.t});let PJ=(b)=>(o0.setFromCamera(y0.set(b.clientX/D0.W*2-1,1-b.clientY/D0.H*2,0),K),o0.ray);J.addEventListener("touchstart",(b)=>{let Y0=b.touches[0];if(Y0&&O.over(PJ(Y0)))b.preventDefault()},{passive:!1}),J.addEventListener("pointerdown",(b)=>{if(b.button)return;w0.down={x:b.clientX,y:b.clientY,at:D0.t};let Y0=O.down(PJ(b));if(!Y0&&b.pointerType==="mouse")V.o.held=!0;if(b.pointerType==="mouse"||Y0)J.setPointerCapture(b.pointerId)}),J.addEventListener("pointermove",(b)=>{if(!w0.down)return;if(O.drag)return O.move(PJ(b));if(!V.o.held)return;V.o.vaz=-b.movementX*4,V.o.vel=b.movementY*3,V.o.az=l6.clamp(V.o.az-b.movementX*0.16,-75,75),V.o.el=l6.clamp(V.o.el+b.movementY*0.1,-8,46)});let V0=()=>(h(5),D.boop(),F.ripple(fJ[0],fJ[1],1.1,D0.t),q.sim.uniforms.uPop.value=D0.t);F6("[data-arch]").forEach((b)=>b.addEventListener("click",(Y0)=>Y0.isTrusted&&V0()));let RJ=(b)=>{h(4);let Y0=PJ(b);if(D0.fusion.click(Y0))return;let T=Y0.intersectPlane($J,new C);if(T&&D.overIcon(T))return V0(),setTimeout(()=>j9("[data-arch].hot").click(),420);let u=T?D.over(T):-1;if(u>=0)return o=D0.t+6,$0(u,!0);if((D0.S<1.6?o0.intersectObjects([N.meshes.body,N.meshes.arm,N.meshes.tail,N.meshes.bubble,N.meshes.held],!1):[]).length)return N.boop(),c0(x8.boop[Math.random()*x8.boop.length|0],1.1);if(!T||T.distanceTo(K.position)>90)return;let H0=(L0,z0=0)=>Math.abs(T.x-L0.x)<L0.w/2+z0&&Math.abs(T.z-L0.z)<L0.d/2+z0;if(H0(M.shift))return i.collect();if(H0(M.ret)||H0(M.cmd))return i.send();F.ripple(T.x,T.z,0.5,D0.t),q.sim.uniforms.uBurst.value.set(T.x,T.y+2,T.z,D0.t)},s0=(b)=>{if(w0.down&&b.type==="pointerup"&&Math.hypot(b.clientX-w0.down.x,b.clientY-w0.down.y)<6&&D0.t-w0.down.at<0.5)RJ(b);w0.down=null,V.o.held=!1,O.up()},r0=(b)=>{if(b.pointerType!=="mouse")Object.assign(w0,{x:0,y:0,px:-1e4,py:-1e4,on:!1})};addEventListener("pointerup",r0),addEventListener("pointercancel",r0),J.addEventListener("pointerup",s0),J.addEventListener("pointercancel",s0);let TJ=-9;addEventListener("keydown",(b)=>{if(b.repeat)return;if(b.key==="Shift")if(D0.t-TJ<0.42)i.collect(),TJ=-9;else TJ=D0.t,D0.S<1.5&&j(M.shift,0.08);else TJ=-9;if(b.key==="Enter"&&(b.metaKey||b.ctrlKey))D0.S>3.4?i.send():v("#send")});let w=_.map(()=>0),z=new C,l=new C;function X0(){let b=scrollY,Y0=D0.H,T=0;return M0.forEach(([u,a],H0)=>{if(w[H0]=Math.min(1,Math.max(0,(b-u)/Math.max(1,a-Y0))),b>=u+a-Y0)T=H0+Math.min(1,(b-u-a+Y0)/Y0);else if(b>=u)T=H0}),Math.min(T,_.length-1)}let W0=VE(!p8.has("dpr"),(b)=>{T0=b,d0()}),F0=performance.now(),E0;function t(b){let Y0=b-F0,T=Math.min(Y0/1000,0.05);if(F0=b,(D0.end=scrollY>v0)||D0.hold&&++D0.hold%5)return;if(D0.goal=X0(),Math.abs(D0.goal-D0.S)>0.001||w0.down)h(1.2);if(y-=T,f&&y<=0)return;W0(Y0),$.info.reset(),D0.t+=T;let u=LJ.uTime.value=D0.t;if(D0.calm){let R9=Math.round(D0.goal);if(R9!==s){if(m=Math.min(1,m+T*7),m>=1)s=D0.S=R9}else if(m>0)m=Math.max(0,m-T*5);if(J.style.opacity=1-m,m>0)h(1)}else if(D0.S+=(D0.goal-D0.S)*(1-Math.exp(-T*7)),Math.abs(D0.goal-D0.S)<0.0001)D0.S=D0.goal;let a=D0.S,H0=Math.round(a);_.forEach((R9,d8)=>R9.classList.toggle("on",Math.abs(a-d8)<0.3)),V.p.x+=(w0.x-V.p.x)*(1-Math.exp(-T*4)),V.p.y+=(w0.y-V.p.y)*(1-Math.exp(-T*4)),E0=V.update(a,T,D0.calm),t7.classList.toggle("dark",E0.dark>0.5),o0.setFromCamera(y0.set(w0.x,w0.y,0),K);let L0=w0.on&&o0.ray.intersectPlane($J,p)&&p.distanceTo(K.position)<60?{x:p.x,z:p.z,force:1}:null;F.update(T,K.position,L0,46*Math.max(0.5,T0));let z0=y0.set(0,5.4,2).project(K);N.update(u,T,{x:l6.clamp((w0.x-z0.x)*1.1,-1,1),y:l6.clamp((w0.y-z0.y)*1.1,-1,1)},D0.calm),I.forEach((R9,d8)=>{R9.visible=d8<3?a<5.4:a>4.4,R9.material.uniforms.uPress.value=F.pressOf(R9.key)});let f0=N.meshes.bubble,O0=f0.localToWorld(y0.copy(UJ)).project(K),WJ=D0.H/2*K.projectionMatrix.elements[5]/K.position.distanceTo(f0.getWorldPosition(hJ)),g0=a<1.45&&O0.z<1;if(R0.style.visibility=g0?"visible":"hidden",g0){if(D0.t>b0)t0(a<0.5?(Q?x8.touch:x8).hero:(Q?x8.touch:x8).collect);R0.style.transform=`translate(${(O0.x+1)/2*D0.W}px,${(1-O0.y)/2*D0.H}px) translate(-50%,-50%) scale(${WJ*0.55/20})`}k.forEach((R9,d8)=>{B.update(R9,T,w0.px,w0.py,w0.on&&H0===d8,!p8.has("plain")&&Math.abs(a-d8)<0.3,D0.calm)}),D0.hand.copy(N.meshes.held.localToWorld(y0.copy(A))),O.update(a,w,T,w0,o0.ray),J.style.cursor=O.drag?"grabbing":w0.on&&O.over(o0.ray)?"grab":"",D0.fusion.update(a,w[5],T,o0.ray,w0.on),D.update(a,T);let _0=L0&&o0.ray.intersectPlane($J,p)?p:null,KJ=_0?D.over(_0):-1;if(KJ>=0&&w0.moved>u-0.1)o=u,$0(KJ);if(a>5.8&&a<6.3&&u-o>3)$0(Math.min(7,Math.floor(w[6]*8.6)));if(a<5.5||a>6.6)U0=-1;if(O.drag)J.style.cursor="grabbing";else if(D0.fusion.hot>=0||KJ>=0||_0&&D.overIcon(_0))J.style.cursor="pointer";q.near.visible=a<0.7&&!D0.calm;let QJ=q.sim.uniforms;QJ.uHand.value.copy(D0.hand),QJ.uCalm.value=D0.calm?0:1;let G9=[0,0,2,2,3,4,6,5],q6=Math.min(6,Math.floor(a));QJ.uA.value=G9[q6],QJ.uB.value=G9[q6+1],QJ.uMix.value=IJ(0.1,0.9,a-q6),QJ.uVP.value.multiplyMatrices(K.projectionMatrix,K.matrixWorldInverse),QJ.uCamR.value.setFromMatrixColumn(K.matrixWorld,0),QJ.uCamU.value.setFromMatrixColumn(K.matrixWorld,1),QJ.uP.value[0].set(0,4.6,0),QJ.uP.value[1].copy(S9),QJ.uP.value[2].copy(l9),QJ.uP.value[3].copy(l9),QJ.uPack.value.copy(D0.pack),QJ.uFly.value=O.fly,F.uniforms.uFocus.value.set(fJ[0],fJ[1],6),F.uniforms.uFocusK.value=IJ(5.35,5.95,a),z.copy(o0.ray.direction).sub(l).multiplyScalar(0.35/Math.max(T,0.001)).clampLength(0,1.5),l.copy(o0.ray.direction),QJ.uRayV.value.lerp(z,0.25),QJ.uRayO.value.copy(K.position),QJ.uRayD.value.copy(l),QJ.uWind.value+=((w0.on&&w0.moved>u-0.25?1:0)-QJ.uWind.value)*(1-Math.exp(-T*6)),q.uniforms.uFlyK.value=a>3.5&&a<4.6?1:0,QJ.uP.value[4].set(fJ[0],0,fJ[1]);let fZ=IJ(0.45,0.9,a),D6=y0.set(-4.4-fZ*11,0.4,1.6).project(K).clone(),O6=y0.set(5.2,9.2+fZ*4.5,1.6).project(K);QJ.uFront.value.set((D6.x+O6.x)/2,(D6.y+O6.y)/2,Math.abs(O6.x-D6.x)/2,Math.abs(O6.y-D6.y)/2),QJ.uFrontW.value=Math.max(0,K.position.distanceTo(y0.set(0,4.6,0))-0.5);let H8=k[H0],g8=26,M6=H8.box,a6=H8.card,R6=Math.min(M6[0],a6[0])-g8,e7=Math.max(M6[2],a6[2])+g8,JQ=M6[1]-g8*0.6,m8=Math.max(M6[3],a6[3])+g8;QJ.uClear.value.set((R6+e7)/D0.W-1,1-(JQ+m8)/D0.H,(e7-R6)/D0.W,(m8-JQ)/D0.H),QJ.uClearK.value=1-Math.min(1,Math.abs(a-H0)*3.4),q.step($,T);let QQ=V.now;k.forEach((R9)=>R9.mat.uniforms.uLit.value=E0.lit),F.shadowPass(!0),H.render($,W,y0.set(QQ.c[0],3,QQ.c[2]),Math.min(34,12+QQ.dist*0.5)),F.shadowPass(!1),$.setRenderTarget(X.main),$.clear(),$.render(W,K);let X8=X.final.uniforms;X8.time.value=u,X8.bloom.value=E0.bloom,X8.vig.value=E0.vig,X8.gain.value.set(...E0.gain),X8.lift.value.set(...E0.lift);let l8=y0.copy(K.position).addScaledVector(LJ.uSun.value,200).project(K);X8.shaft.value=l8.z<1?E0.shaft*Math.max(0,1-Math.max(Math.abs(l8.x),Math.abs(l8.y))*0.55):0,X8.sunc.value.set(...E0.shaftCol),X.render($,OJ.set(l8.x*0.5+0.5,l8.y*0.5+0.5)),D0.frames=(D0.frames||0)+1}if(Object.assign(D0,{frame:t,LOOKS:z9,probe:L,boom:V0,place:K0,press:j,light:$0,act:i,K:M,THREE:I9,U:LJ,cam:K,scene:W,mark:N,keys:F,flock:q,post:X,sun:H,renderer:$,dir:V,letters:B,titles:k,size:d0}),p8.has("debug"))window.__t=D0;k[0].items.forEach((b)=>Object.assign(b,{k:1,kick:!0})),await $.compileAsync(W,K),t(F0=performance.now()),t7.classList.add("gl"),t7.classList.remove("wait"),$.setAnimationLoop((b)=>b-F0>9.5&&t(b));let Q0=()=>{$.setAnimationLoop(null),GU(),(D0.end?Z:_[Math.round(D0.S)]).scrollIntoView({behavior:"instant"})};J.addEventListener("webglcontextlost",(b)=>{b.preventDefault(),Q0()},{once:!0}),J.addEventListener("webglcontextrestored",()=>performance.now()>20000&&location.reload()),cE.addEventListener("change",Q0,{once:!0}),window.__ready=!0}F6(".ch").forEach((J)=>J.addEventListener("focusin",()=>!J.classList.contains("on")&&t7.classList.contains("gl")&&J.scrollIntoView({behavior:D0.calm?"auto":"smooth"})));new IntersectionObserver(([J])=>j9(".top").classList.toggle("away",J.isIntersecting),{rootMargin:"0px 0px -88% 0px"}).observe(j9(".foot"));var UU=F6("[data-arch]"),uE=!1;async function IV(){if(uE)return;uE=!0;try{let J=await(await fetch("https://api.github.com/repos/kristalderoyysi54/toskr/releases/latest",{signal:AbortSignal.timeout(6000)})).json(),Q=0;if(UU.forEach((Z)=>{let $=J.assets.find((W)=>W.name.endsWith(`-${Z.dataset.arch}.dmg`));if($)Z.href=$.browser_download_url,Q++}),Q===UU.length)j9("#ver").textContent=J.tag_name}catch{}}new IntersectionObserver((J)=>J.some((Q)=>Q.isIntersecting)&&IV()).observe(j9("#download .card"));var gK=navigator.userAgentData;if(gK&&gK.getHighEntropyValues)gK.getHighEntropyValues(["architecture"]).then((J)=>J.architecture==="x86"&&gK.platform==="macOS"&&UU.forEach((Q)=>Q.classList.toggle("hot",Q.dataset.arch==="amd64"))).catch(()=>{});function GU(){t7.classList.remove("gl","wait","dark"),t7.classList.add("flat"),j9("#still").hidden=!0}if(p8.has("flat")||cE.matches)GU();else BV().catch((J)=>(console.error(J),GU()));
